package e2e_test

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/xcvrys/jobd/backend/internal/ai"
	"github.com/xcvrys/jobd/backend/internal/api"
	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/db"
	applogger "github.com/xcvrys/jobd/backend/internal/logger"
	"github.com/xcvrys/jobd/backend/internal/scheduler"
	"github.com/xcvrys/jobd/backend/internal/sse"
)

type E2EEnv struct {
	App      *fiber.App
	Store    *config.Store
	DB       *sql.DB
	Queries  *db.Queries
	Redis    *miniredis.Miniredis
	RDB      *redis.Client
	Broker   *sse.Broker
	Logger   *applogger.Logger
	AIWorker *ai.Worker
	Sched    *scheduler.Scheduler
}

func SetupE2EEnv(t *testing.T) *E2EEnv {
	t.Helper()

	// 1. Setup Miniredis
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { rdb.Close() })

	// 2. Setup SQLite DB
	dbPath := filepath.Join(t.TempDir(), "e2e_test.db")
	conn, err := db.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	queries := db.New(conn)
	if err := db.Seed(context.Background(), queries); err != nil {
		t.Fatal(err)
	}
	if err := db.SeedScrapers(context.Background(), queries); err != nil {
		t.Fatal(err)
	}

	// 3. Setup Config
	configPath := filepath.Join(t.TempDir(), "config.json")
	store, err := config.Load(configPath)
	if err != nil {
		t.Fatal(err)
	}

	// Pre-configure the store with test database and redis
	cfg := store.Get()
	cfg.DBPath = dbPath
	cfg.RedisAddr = mr.Addr()
	cfg.SetupDone = true // Start with setup completed for most tests
	cfg.AIProvider = "openrouter"
	cfg.AIAPIKey = "sk-test"
	cfg.Schedule = config.ScheduleConfig{Cron: "0 */6 * * *", JitterMinutes: 15}
	if err := store.Update(cfg); err != nil {
		t.Fatal(err)
	}

	// 4. Setup Services
	broker := sse.NewBroker()
	go broker.Run()
	t.Cleanup(func() { broker.Shutdown() })

	lgr := applogger.New(broker, rdb, filepath.Join(t.TempDir(), "test.log"))

	aiWorker := ai.New(store, broker, lgr, queries)
	aiWorker.Start()
	t.Cleanup(func() { aiWorker.Stop() })

	sched := scheduler.New(store, broker, lgr, queries, aiWorker)
	sched.Start()
	t.Cleanup(func() { sched.Stop() })

	// 5. Setup Fiber App
	app := fiber.New()
	server := api.NewServer(store, broker, queries, conn, sched, rdb, lgr, aiWorker)
	server.Register(app)

	return &E2EEnv{
		App:      app,
		Store:    store,
		DB:       conn,
		Queries:  queries,
		Redis:    mr,
		RDB:      rdb,
		Broker:   broker,
		Logger:   lgr,
		AIWorker: aiWorker,
		Sched:    sched,
	}
}
