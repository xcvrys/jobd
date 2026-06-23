package scheduler

import (
	"context"
	cryptorand "crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"sync"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/xcvrys/jobd/backend/internal/ai"
	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/db"
	"github.com/xcvrys/jobd/backend/internal/logger"
	"github.com/xcvrys/jobd/backend/internal/messages"
	"github.com/xcvrys/jobd/backend/internal/scraper"
	"github.com/xcvrys/jobd/backend/internal/sse"
)

type Scheduler struct {
	store    *config.Store
	broker   *sse.Broker
	log      *logger.Logger
	db       *db.Queries
	aiWorker *ai.Worker

	mu         sync.Mutex
	cr         *cron.Cron
	cancel     context.CancelFunc
	nextJitter time.Duration // pre-rolled jitter for the next scheduled run

	manual chan struct{}
	stopCh chan struct{}
	wg     sync.WaitGroup
}

type jobWriter struct {
	q        *db.Queries
	scrapeID int64
	found    int64
	new      int64
}

func (w *jobWriter) SaveJob(ctx context.Context, job scraper.ScrapedJob) (bool, error) {
	if w.q == nil {
		return false, nil
	}
	result, err := w.q.InsertJob(ctx, db.InsertJobParams{
		Hash:        job.Hash,
		ScrapeID:    w.scrapeID,
		Title:       job.Title,
		Company:     job.Company,
		Url:         job.URL,
		Source:      job.Source,
		Description: job.Description,
		AiScore:     0,
		AiSummary:   "",
	})
	if err != nil {
		return false, err
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return false, err
	}
	w.found++
	isNew := affected == 1
	if isNew {
		w.new++
		_ = w.q.EnqueueJob(ctx, job.Hash)
	}
	return isNew, nil
}

func New(store *config.Store, broker *sse.Broker, lgr *logger.Logger, queries *db.Queries, aiWorker *ai.Worker) *Scheduler {
	return &Scheduler{
		store:    store,
		broker:   broker,
		log:      lgr,
		db:       queries,
		aiWorker: aiWorker,
		manual:   make(chan struct{}, 1),
		stopCh:   make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	s.mu.Lock()
	s.cr = s.buildCron()
	s.cr.Start()
	s.mu.Unlock()
	s.wg.Add(1)
	go s.manualLoop()
}

func (s *Scheduler) Stop() {
	close(s.stopCh)
	s.mu.Lock()
	if s.cr != nil {
		s.cr.Stop()
	}
	s.mu.Unlock()
	s.wg.Wait()
}

// TriggerManual signals a manual scan. Dropped silently if a run is already in progress.
func (s *Scheduler) TriggerManual() {
	select {
	case s.manual <- struct{}{}:
	default:
	}
}

// SetDB safely updates the database connection (e.g. after setup is complete).
func (s *Scheduler) SetDB(q *db.Queries) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.db = q
}

// NextFireTime returns the earliest next scheduled fire time including pre-rolled jitter.
// Returns zero time if the scheduler has no entries or has not been started.
func (s *Scheduler) NextFireTime() time.Time {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.cr == nil {
		return time.Time{}
	}
	var earliest time.Time
	for _, e := range s.cr.Entries() {
		if earliest.IsZero() || e.Next.Before(earliest) {
			earliest = e.Next
		}
	}
	if !earliest.IsZero() {
		earliest = earliest.Add(s.nextJitter)
	}
	return earliest
}

// ResetTiming stops the current cron, rebuilds it from the latest store config,
// and returns the new next fire time. Called after schedule config changes.
func (s *Scheduler) ResetTiming() time.Time {
	if s.store == nil {
		return time.Time{}
	}
	s.mu.Lock()
	if s.cr != nil {
		s.cr.Stop()
	}
	s.cr = s.buildCron()
	s.cr.Start()
	earliest := s.earliestLocked()
	s.mu.Unlock()
	if !earliest.IsZero() && s.log != nil {
		s.log.User("info", messages.FormatNextScan(time.Until(earliest)))
	}
	return earliest
}

// StopScan cancels the in-flight run's context, if any.
func (s *Scheduler) StopScan() {
	s.mu.Lock()
	cancel := s.cancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// buildCron builds a new cron instance from the current store config and pre-rolls
// the jitter for the first scheduled run. Must be called while holding s.mu.
func (s *Scheduler) buildCron() *cron.Cron {
	cr := cron.New(cron.WithChain(cron.SkipIfStillRunning(cron.DefaultLogger)))
	if s.store == nil {
		return cr
	}
	cfg := s.store.Get()
	if cfg.Schedule.Cron != "" {
		cr.AddFunc(cfg.Schedule.Cron, s.scheduledRun) //nolint:errcheck
		s.nextJitter = jitterDuration(cfg.Schedule.JitterMinutes)
		if s.log != nil {
			s.log.Debug("scheduler: cron=%q jitter=up to %dm", cfg.Schedule.Cron, cfg.Schedule.JitterMinutes)
		}
	}
	return cr
}

// earliestLocked returns the earliest cron entry next fire time plus nextJitter.
// Must be called while holding s.mu.
func (s *Scheduler) earliestLocked() time.Time {
	var earliest time.Time
	for _, e := range s.cr.Entries() {
		if earliest.IsZero() || e.Next.Before(earliest) {
			earliest = e.Next
		}
	}
	if !earliest.IsZero() {
		earliest = earliest.Add(s.nextJitter)
	}
	return earliest
}

func (s *Scheduler) scheduledRun() {
	if s.store != nil && s.store.IsRunning() {
		if s.log != nil {
			s.log.Debug("scheduler: skipping scheduled run — manual scan in progress")
		}
		return
	}

	s.mu.Lock()
	jitter := s.nextJitter
	s.mu.Unlock()

	if jitter > 0 {
		select {
		case <-time.After(jitter):
		case <-s.stopCh:
			return
		}
	}
	s.runScrapers(false)

	// Re-roll jitter for the next cycle, then broadcast.
	s.mu.Lock()
	s.nextJitter = jitterDuration(s.store.Get().Schedule.JitterMinutes)
	s.mu.Unlock()

	s.broadcastNextScan()
}

func (s *Scheduler) manualLoop() {
	defer s.wg.Done()
	for {
		select {
		case <-s.manual:
			if s.store != nil {
				s.runScrapers(true)
				s.broadcastNextScan()
			}
		case <-s.stopCh:
			return
		}
	}
}

func (s *Scheduler) broadcastNextScan() {
	next := s.NextFireTime()
	if next.IsZero() {
		return
	}
	s.broadcast("next_scan", map[string]string{"at": next.UTC().Format(time.RFC3339)})
	if s.log != nil {
		s.log.User("info", messages.FormatNextScan(time.Until(next)))
	}
}

func (s *Scheduler) broadcast(eventType string, v any) {
	if s.broker == nil {
		return
	}
	data, _ := json.Marshal(v)
	s.broker.Broadcast(sse.SSEMessage{EventType: eventType, Data: data})
}

func (s *Scheduler) runScrapers(isManual bool) {
	if s.store == nil {
		return
	}
	cfg := s.store.Get()
	if !cfg.SetupDone {
		return
	}
	msg := messages.ScanStartedSched
	if isManual {
		msg = messages.ScanStartedManual
	}
	if s.log != nil {
		s.log.User("info", msg)
	}
	s.store.SetRunning(true)
	s.broadcast("state", logger.StateEvent{State: "running"})
	defer func() {
		s.store.SetRunning(false)
		s.broadcast("state", logger.StateEvent{State: "idle"})
	}()

	ctx, cancel := context.WithCancel(context.Background())
	if s.log != nil {
		ctx = scraper.WithLog(ctx, func(level, msg string) { s.log.User(level, msg) })
	}
	ctx = scraper.WithGlobalConfig(ctx, scraper.GlobalConfig{
		Keywords:        cfg.Keywords,
		BannedKeywords:  cfg.BannedKeywords,
		BannedCompanies: cfg.BannedCompanies,
	})
	s.mu.Lock()
	s.cancel = cancel
	s.mu.Unlock()
	defer func() {
		cancel()
		s.mu.Lock()
		s.cancel = nil
		s.mu.Unlock()
	}()

	var b [8]byte
	var triggerID string
	if _, err := cryptorand.Read(b[:]); err != nil {
		triggerID = fmt.Sprintf("%d", time.Now().UnixNano())
	} else {
		triggerID = hex.EncodeToString(b[:])
	}

	var totalFound, totalNew int64

	var allScrapers []scraper.Scraper
	s.mu.Lock()
	qForDyn := s.db
	s.mu.Unlock()
	if qForDyn != nil {
		ctxDB, cancelDB := context.WithTimeout(context.Background(), 5*time.Second)
		dyns, err := qForDyn.ListDynamicScrapers(ctxDB)
		cancelDB()
		if err == nil {
			for _, d := range dyns {
				allScrapers = append(allScrapers, scraper.NewDynamicScraper(d.ID, d.Name, d.Description, d.Engine, d.Script, d.FieldsJson))
			}
		} else if s.log != nil {
			s.log.Debug("scheduler: failed to load dynamic scrapers: %v", err)
		}
	}

	for _, sc := range allScrapers {
		if ctx.Err() != nil {
			if s.log != nil {
				s.log.Debug("scheduler: run cancelled")
				s.log.User("warn", messages.ScanCancelled)
			}
			return
		}
		scraperCfg := cfg.Scrapers[sc.ID()]
		enabled, _ := scraperCfg["enabled"].(bool)
		if !enabled {
			if s.log != nil {
				s.log.Debug("scheduler: skipping %s — disabled", sc.ID())
			}
			continue
		}
		if s.log != nil {
			s.log.Debug("scheduler: running scraper %s", sc.ID())
			s.log.User("info", messages.ScrapingStarted(sc.ID()))
		}

		// Create scrape row.
		var scrapeID int64
		s.mu.Lock()
		q := s.db
		s.mu.Unlock()
		
		if q != nil {
			res, err := q.InsertScrape(ctx, db.InsertScrapeParams{TriggerID: triggerID, ScraperID: sc.ID()})
			if err != nil && s.log != nil {
				s.log.Debug("scheduler: failed to create scrape for %s: %v", sc.ID(), err)
			} else if err == nil {
				scrapeID, _ = res.LastInsertId()
			}
		}

		writerQ := q
		if scrapeID == 0 {
			writerQ = nil
		}
		writer := &jobWriter{q: writerQ, scrapeID: scrapeID}
		runCtx := scraper.WithJobWriter(ctx, writer)

		runErr := runSafe(runCtx, sc, scraperCfg)

		// Finalize scrape row using background context with timeout so cancellation doesn't skip it.
		if q != nil && scrapeID != 0 {
			status := "done"
			var errStr sql.NullString
			if ctx.Err() != nil {
				status = "cancelled"
			} else if runErr != nil {
				status = "error"
				errStr = sql.NullString{String: runErr.Error(), Valid: true}
			}
			updateCtx, cancelUpdate := context.WithTimeout(context.Background(), 5*time.Second)
			_ = q.UpdateScrape(updateCtx, db.UpdateScrapeParams{
				JobsFound: writer.found,
				JobsNew:   writer.new,
				Status:    status,
				Error:     errStr,
				ID:        scrapeID,
			})
			cancelUpdate()
		}

		if runErr != nil {
			if s.log != nil {
				s.log.Debug("scheduler: scraper %s error: %v", sc.ID(), runErr)
				s.log.User("error", messages.ScraperError(sc.ID(), runErr))
			}
		} else {
			totalFound += writer.found
			totalNew += writer.new
			if s.log != nil {
				s.log.Debug("scheduler: %s done — found=%d new=%d", sc.ID(), writer.found, writer.new)
				s.log.User("ok", messages.ScraperDone(sc.ID()))
			}
		}
	}
	if s.log != nil {
		s.log.Debug("scheduler: run complete — total found=%d new=%d", totalFound, totalNew)
	}

	if s.aiWorker != nil {
		if !cfg.AIEnabled {
			if s.log != nil {
				s.log.User("warn", messages.AIDisabled)
			}
		} else {
			s.mu.Lock()
			q := s.db
			s.mu.Unlock()
			if q != nil {
				_ = q.ResetErrorAIJobs(context.Background())
			}
			s.aiWorker.Signal()
		}
	}
}

// runSafe calls sc.Run and recovers any panic, returning it as an error.
func runSafe(ctx context.Context, sc scraper.Scraper, cfg map[string]any) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("panic: %v", r)
		}
	}()
	return sc.Run(ctx, cfg)
}

// jitterDuration returns a random duration in [0, minutes*60] seconds.
func jitterDuration(minutes int) time.Duration {
	if minutes <= 0 {
		return 0
	}
	n := big.NewInt(int64(minutes*60 + 1))
	v, err := cryptorand.Int(cryptorand.Reader, n)
	if err != nil {
		return 0
	}
	return time.Duration(v.Int64()) * time.Second
}
