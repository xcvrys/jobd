package ai

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/db"
	"github.com/xcvrys/jobd/backend/internal/logger"
	"github.com/xcvrys/jobd/backend/internal/messages"
	"github.com/xcvrys/jobd/backend/internal/sse"
	"golang.org/x/time/rate"
)

const maxRetries = 3

// Worker pulls pending jobs from ai_queue and analyzes them via an LLM.
type Worker struct {
	store      *config.Store
	broker     *sse.Broker // retained for future direct SSE events; logs fan out via w.log
	log        *logger.Logger
	mu         sync.RWMutex
	db         *db.Queries
	signal     chan struct{}
	stopCh     chan struct{}
	wg         sync.WaitGroup
	activeJobs atomic.Int32
}

func New(store *config.Store, broker *sse.Broker, lgr *logger.Logger, queries *db.Queries) *Worker {
	return &Worker{
		store:  store,
		broker: broker,
		log:    lgr,
		db:     queries,
		signal: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}
}

func (w *Worker) Start() {
	w.wg.Add(1)
	go w.loop()
}

func (w *Worker) Stop() {
	close(w.stopCh)
	w.wg.Wait()
}

// ActiveJobs returns the number of jobs currently being analyzed.
func (w *Worker) ActiveJobs() int {
	return int(w.activeJobs.Load())
}

// Signal wakes the worker to drain the queue. Safe to call concurrently; drops
// silently if a signal is already pending.
func (w *Worker) Signal() {
	select {
	case w.signal <- struct{}{}:
	default:
	}
}

// SetDB safely updates the database connection (e.g. after setup is complete).
func (w *Worker) SetDB(q *db.Queries) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.db = q
}

func (w *Worker) loop() {
	defer w.wg.Done()
	// Increased to 5 minutes to minimize resource usage (e.g., CPU wakeups) for a background daemon
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	// Initial drain on startup to catch any pending jobs instantly
	w.drain()

	for {
		select {
		case <-w.signal:
		case <-ticker.C:
		case <-w.stopCh:
			return
		}
		w.drain()
	}
}

func (w *Worker) drain() {
	w.mu.RLock()
	q := w.db
	w.mu.RUnlock()

	if q == nil {
		return
	}
	cfg := w.store.Get()

	if !cfg.SetupDone || !cfg.AIEnabled {
		return
	}

	needsKey := cfg.AIProvider != "ollama"
	if (needsKey && cfg.AIAPIKey == "") || cfg.AIPrompt == "" {
		w.log.Debug("AI: skipped, missing config (api_key or prompt)")
		return
	}

	ctx := context.Background()
	w.log.Debug("AI: draining — provider=%s model=%s", cfg.AIProvider, cfg.AIModel)

	client := NewClient(cfg)
	limiter := limiterForProvider(cfg.AIProvider, cfg.AIRateLimitRPM)

	concurrency := 5
	if cfg.AIProvider == "ollama" {
		concurrency = 1
	}
	sem := make(chan struct{}, concurrency)

	for {
		select {
		case <-w.stopCh:
			return
		default:
		}

		newCfg := w.store.Get()
		if !newCfg.AIEnabled {
			w.log.Debug("AI: disabled, stopping queue drain")
			return
		}

		if newCfg.AIProvider != cfg.AIProvider || newCfg.AIRateLimitRPM != cfg.AIRateLimitRPM || newCfg.AIAPIKey != cfg.AIAPIKey || newCfg.AIModel != cfg.AIModel || newCfg.AIPrompt != cfg.AIPrompt {
			w.log.Debug("AI: config changed mid-run, restarting drain")
			w.Signal()
			return
		}
		cfg = newCfg

		jobs, err := q.ListPendingAIJobs(ctx, 10)
		if err != nil || len(jobs) == 0 {
			if err == nil {
				w.log.User("info", messages.AIQueueDrained)
			} else {
				w.log.Debug("AI: queue error: %v", err)
			}
			return
		}

		var batchWg sync.WaitGroup
		for _, job := range jobs {
			batchWg.Add(1)
			sem <- struct{}{}
			go w.processJob(ctx, job, q, client, limiter, sem, &batchWg)
		}
		batchWg.Wait()
	}
}

func (w *Worker) processJob(ctx context.Context, job db.ListPendingAIJobsRow, q *db.Queries, client Client, limiter *rate.Limiter, sem chan struct{}, batchWg *sync.WaitGroup) {
	defer batchWg.Done()
	defer func() { <-sem }()

	if !w.store.Get().AIEnabled {
		return
	}

	w.log.UserWithJob("info", messages.AIAnalyzing(job.Title, job.Company), job.JobHash)

	desc := job.Description

	cfg := w.store.Get()
	prompt := buildPrompt(cfg.AIPrompt, cfg, job.Title, job.Company, job.Url, desc)
	w.activeJobs.Add(1)
	w.BroadcastQueueStatus()
	score, summary, jobErr := w.analyze(ctx, client, limiter, prompt, job.Title, job.Company, desc)
	w.activeJobs.Add(-1)

	if jobErr != nil {
		_ = q.MarkAIJobError(ctx, db.MarkAIJobErrorParams{
			Error:   sql.NullString{String: jobErr.Error(), Valid: true},
			JobHash: job.JobHash,
		})
		w.log.UserWithJob("error", messages.AIFailedRetries(job.Title, job.Company, maxRetries, jobErr), job.JobHash)
		w.BroadcastQueueStatus()
		return
	}

	_ = q.UpdateJobAI(ctx, db.UpdateJobAIParams{
		AiScore:   score,
		AiSummary: summary,
		Hash:      job.JobHash,
	})
	if err := q.MarkAIJobDone(ctx, job.JobHash); err != nil {
		w.log.UserWithJob("error", messages.AIFailedMarkDone(job.Title, err), job.JobHash)
	}
	w.log.UserWithJob("ok", messages.AIAnalyzed(job.Title, job.Company, score), job.JobHash)
	w.BroadcastQueueStatus()
	if w.broker != nil {
		data, _ := json.Marshal(map[string]any{"hash": job.JobHash, "ai_score": score, "ai_summary": summary})
		w.broker.Broadcast(sse.SSEMessage{EventType: "job_update", Data: data})
	}
}

// analyze calls the LLM up to maxRetries times for non-429 errors.
// 429 errors are also retried up to maxRetries times, unless the Retry-After duration is excessively long.
func (w *Worker) analyze(ctx context.Context, client Client, limiter *rate.Limiter, prompt string, title, company, description string) (float64, string, error) {
	attempts := 0
	rlAttempts := 0
	for {
		if limiter != nil {
			if err := limiter.Wait(ctx); err != nil {
				return 0, "", err
			}
		}

		score, summary, err := client.Analyze(ctx, prompt, title, company, description)
		if err == nil {
			return score, summary, nil
		}
		if rlErr, ok := errors.AsType[*RateLimitError](err); ok {
			wait := parseRetryAfter(rlErr.RetryAfter)

			if wait > 2*time.Minute {
				return 0, "", fmt.Errorf("rate limit retry-after too long (%v)", wait)
			}

			rlAttempts++
			w.log.User("warn", messages.AIRateLimit(int(wait.Seconds())))
			select {
			case <-time.After(wait):
			case <-ctx.Done():
				return 0, "", ctx.Err()
			case <-w.stopCh:
				return 0, "", context.Canceled
			}

			if rlAttempts >= maxRetries {
				return 0, "", err
			}
			continue
		}
		attempts++
		w.log.Debug("AI: attempt %d/%d failed for '%s @ %s': %v", attempts, maxRetries, title, company, err)
		if attempts < maxRetries {
			select {
			case <-time.After(2 * time.Second):
			case <-ctx.Done():
				return 0, "", ctx.Err()
			case <-w.stopCh:
				return 0, "", context.Canceled
			}
		}
		if attempts >= maxRetries {
			return 0, "", err
		}
	}
}

func (w *Worker) BroadcastQueueStatus() {
	if w.broker == nil {
		return
	}
	ctx := context.Background()
	w.mu.RLock()
	q := w.db
	w.mu.RUnlock()
	if q == nil {
		return
	}
	pending, _ := q.CountPendingAIJobs(ctx)
	errorsCount, _ := q.CountErrorAIJobs(ctx)
	missing, _ := q.CountMissingAIJobs(ctx)
	data, _ := json.Marshal(map[string]int64{
		"pending": pending,
		"errors":  errorsCount,
		"missing": missing,
		"active":  int64(w.activeJobs.Load()),
	})
	w.broker.Broadcast(sse.SSEMessage{EventType: "ai_queue_status", Data: data})
}
