package api

import (
	"context"
	"database/sql"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	"github.com/redis/go-redis/v9"
	"github.com/xcvrys/jobd/backend/internal/ai"
	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/db"
	applogger "github.com/xcvrys/jobd/backend/internal/logger"
	"github.com/xcvrys/jobd/backend/internal/scheduler"
	"github.com/xcvrys/jobd/backend/internal/sse"
)

type Server struct {
	Store    *config.Store
	Broker   *sse.Broker
	Queries  *db.Queries
	Conn     *sql.DB
	Sched    *scheduler.Scheduler
	Rdb      *redis.Client
	Lgr      *applogger.Logger
	AIWorker *ai.Worker
}

func NewServer(store *config.Store, broker *sse.Broker, queries *db.Queries, conn *sql.DB, sched *scheduler.Scheduler, rdb *redis.Client, lgr *applogger.Logger, aiWorker *ai.Worker) *Server {
	return &Server{
		Store:    store,
		Broker:   broker,
		Queries:  queries,
		Conn:     conn,
		Sched:    sched,
		Rdb:      rdb,
		Lgr:      lgr,
		AIWorker: aiWorker,
	}
}

func (s *Server) InitServices() error {
	cfg := s.Store.Get()
	if s.Conn != nil {
		_ = s.Conn.Close()
	}
	conn, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	s.Conn = conn
	s.Queries = db.New(conn)

	if err := db.SeedScrapers(context.Background(), s.Queries); err != nil {
		return err
	}

	if s.Sched != nil {
		s.Sched.SetDB(s.Queries)
		s.Sched.ResetTiming()
	}
	if s.AIWorker != nil {
		s.AIWorker.SetDB(s.Queries)
		s.AIWorker.Signal()
	}
	return nil
}

func (s *Server) Register(app *fiber.App) {
	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New())

	app.Use(cors.New(cors.Config{
		AllowOrigins: s.Store.Get().CORSOrigin,
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	app.Get("/api/health", s.Health)

	v1 := app.Group("/api/v1")

	// Setup endpoints are always reachable — no gate
	v1.Get("/setup/status", s.GetSetupStatus)
	v1.Post("/setup", s.CompleteSetup)
	// ungated — onboarding wizard needs this before setup is complete
	v1.Get("/scrapers/meta", s.GetScrapersMeta)

	// All routes below require completed setup
	v1.Use(s.SetupGate)

	v1.Get("/jobs", s.GetJobs)
	v1.Get("/jobs/:hash", s.GetJob)
	v1.Patch("/jobs/:hash/status", s.PatchJobStatus)
	v1.Delete("/jobs/:hash", s.DeleteJob)
	v1.Get("/scrapes", s.GetScrapes)
	v1.Get("/scrapes/:id/jobs", s.GetScrapeJobs)
	v1.Post("/scan/trigger", s.TriggerScan)
	v1.Post("/scan/stop", s.StopScan)
	v1.Post("/schedule/reset", s.ResetSchedule)
	v1.Get("/config", s.GetConfig)
	v1.Put("/config", s.UpdateConfig)
	v1.Get("/events", s.SSEHandler)
	v1.Get("/logs", s.GetLogs)
	v1.Delete("/logs", s.FlushLogs)
	v1.Put("/scrapers/:id/config", s.UpdateScraperConfig)
	
	// Dynamic Scrapers API
	v1.Get("/dynamic-scrapers", s.ListDynamicScrapers)
	v1.Post("/dynamic-scrapers", s.CreateDynamicScraper)
	v1.Get("/dynamic-scrapers/:id", s.GetDynamicScraper)
	v1.Put("/dynamic-scrapers/:id", s.UpdateDynamicScraper)
	v1.Delete("/dynamic-scrapers/:id", s.DeleteDynamicScraper)

	v1.Post("/jobs/:hash/reanalyze", s.ReanalyzeJob)
	v1.Post("/ai/reanalyze-missing", s.ReanalyzeMissing)
	v1.Get("/ai/queue", s.GetAIQueueStatus)
	v1.Post("/ai/queue/retry", s.RetryErrorJobs)
}
