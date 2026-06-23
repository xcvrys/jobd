package main

import (
	"context"
	"flag"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"github.com/xcvrys/jobd/backend/internal/ai"
	"github.com/xcvrys/jobd/backend/internal/api"
	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/db"
	applogger "github.com/xcvrys/jobd/backend/internal/logger"
	"github.com/xcvrys/jobd/backend/internal/messages"
	"github.com/xcvrys/jobd/backend/internal/scheduler"
	"github.com/xcvrys/jobd/backend/internal/sse"
)

func main() {
	seedFlag := flag.Bool("seed", false, "seed the database with sample jobs and exit")
	resetFlag := flag.Bool("reset", false, "delete the database and config, then exit")
	flag.Parse()

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		configPath = "config.json"
	}

	if *resetFlag {
		store, err := config.Load(configPath)
		if err != nil {
			log.Fatalf("reset: failed to load config: %v", err)
		}
		dbPath := store.Get().DBPath
		for _, p := range []string{dbPath, dbPath + "-shm", dbPath + "-wal"} {
			if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
				log.Fatalf("reset: remove %s: %v", p, err)
			}
		}
		if err := os.Remove(configPath); err != nil && !os.IsNotExist(err) {
			log.Fatalf("reset: remove %s: %v", configPath, err)
		}
		log.Println("reset: done")
		return
	}

	store, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	dbPath := store.Get().DBPath
	_, statErr := os.Stat(dbPath)
	isNewDB := os.IsNotExist(statErr) || dbPath == ":memory:"

	conn, err := db.Open(dbPath)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer conn.Close()
	queries := db.New(conn)
	
	if isNewDB {
		if err := db.SeedScrapers(context.Background(), queries); err != nil {
			log.Printf("failed to seed scrapers: %v", err)
		}
	}

	if *seedFlag {
		if queries == nil {
			log.Fatal("seed: setup not complete — run the setup wizard first")
		}
		if err := db.Seed(context.Background(), queries); err != nil {
			log.Fatalf("seed: %v", err)
		}
		log.Println("seed: done")
		return
	}

	broker := sse.NewBroker()
	go broker.Run()
	defer broker.Shutdown()

	rdb := redis.NewClient(&redis.Options{Addr: store.Get().RedisAddr})

	logPath := os.Getenv("LOG_PATH")
	if logPath == "" {
		logPath = "logs/jobd.log"
	}
	if err := os.MkdirAll(filepath.Dir(logPath), 0755); err != nil {
		log.Printf("failed to create logs directory: %v", err)
	}
	lgr := applogger.New(broker, rdb, logPath)

	aiWorker := ai.New(store, broker, lgr, queries)
	aiWorker.Start()
	defer aiWorker.Stop()

	sched := scheduler.New(store, broker, lgr, queries, aiWorker)
	sched.Start()
	defer sched.Stop()
	{
		cfg := store.Get()
		lgr.Debug("startup: port=%s db=%s redis=%s setup_done=%v ai_enabled=%v provider=%s model=%s",
			cfg.Port, cfg.DBPath, cfg.RedisAddr, cfg.SetupDone, cfg.AIEnabled, cfg.AIProvider, cfg.AIModel)
	}
	lgr.User("ok", messages.AppStarted)
	if next := sched.NextFireTime(); !next.IsZero() {
		lgr.User("info", messages.FormatNextScan(time.Until(next)))
	}

	app := fiber.New(fiber.Config{
		AppName: "jobd",
	})

	api.NewServer(store, broker, queries, conn, sched, rdb, lgr, aiWorker).Register(app)

	port := store.Get().Port
	lgr.Debug("jobd listening on :%s", port)

	go func() {
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	lgr.Debug("gracefully shutting down server...")
	if err := app.Shutdown(); err != nil {
		log.Printf("server forced to shutdown: %v", err)
	}
	lgr.Debug("server exiting")
}
