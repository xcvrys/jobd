package config

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
)

var ErrScanRunning = errors.New("cannot update config while scan is running")

type ScheduleConfig struct {
	Cron          string `json:"cron"`
	JitterMinutes int    `json:"jitter_minutes"`
}

type AppConfig struct {
	// Setup gate — false until the user completes the first-run wizard
	SetupDone bool `json:"setup_done"`

	// Server
	Port       string `json:"port"`
	CORSOrigin string `json:"cors_origin"`
	RedisAddr  string `json:"redis_addr"`

	// Database
	DBPath string `json:"db_path"` // local SQLite file path

	// AI
	AIEnabled         bool   `json:"ai_enabled"`
	AIProvider        string `json:"ai_provider"` // "anthropic" | "openrouter" | "groq" | "ollama"
	AIAPIKey          string `json:"ai_api_key"`
	AIModel           string `json:"ai_model"`
	AIPrompt          string `json:"ai_prompt"`
	AIRateLimitRPM    int    `json:"ai_rate_limit_rpm"`    // 0 = use provider default
	AIRequestTimeoutS int    `json:"ai_request_timeout_s"` // 0 = use default (120s)

	// Scraping filters
	Keywords        []string `json:"keywords"`
	BannedKeywords  []string `json:"banned_keywords"`
	BannedCompanies []string `json:"banned_companies"`

	// Per-scraper config: scraperID -> {"enabled": bool, ...field values}
	Scrapers map[string]map[string]any `json:"scrapers"`

	// Scheduler
	Schedule ScheduleConfig `json:"schedule"`
}

type Store struct {
	mu       sync.RWMutex
	cfg      AppConfig
	filePath string
	running  bool
}

func defaults() AppConfig {
	return AppConfig{
		Port:       "3000",
		CORSOrigin: "http://localhost:5173",
		RedisAddr:  "localhost:6379",
		DBPath:     "jobd.db",
	}
}

// Load reads config from filePath. If the file does not exist, defaults are
// written to disk and returned. Any other file error is returned.
func Load(filePath string) (*Store, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		// First run: persist defaults so the user has a file to edit.
		cfg := defaults()
		if p := os.Getenv("BACKEND_PORT"); p != "" {
			cfg.Port = p
		}
		if r := os.Getenv("REDIS_PORT"); r != "" {
			cfg.RedisAddr = "redis:" + r
		} else if r := os.Getenv("REDIS_ADDR"); r != "" {
			cfg.RedisAddr = r
		}
		if c := os.Getenv("CORS_ORIGIN"); c != "" {
			cfg.CORSOrigin = c
		}
		if d := os.Getenv("DB_PATH"); d != "" {
			cfg.DBPath = d
		}
		s := &Store{cfg: cfg, filePath: filePath}
		if err := s.save(); err != nil {
			return nil, err
		}
		return s, nil
	}

	var cfg AppConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	
	if p := os.Getenv("BACKEND_PORT"); p != "" {
		cfg.Port = p
	}
	if r := os.Getenv("REDIS_PORT"); r != "" {
		cfg.RedisAddr = "redis:" + r
	} else if r := os.Getenv("REDIS_ADDR"); r != "" {
		cfg.RedisAddr = r
	}
	if c := os.Getenv("CORS_ORIGIN"); c != "" {
		cfg.CORSOrigin = c
	}
	if d := os.Getenv("DB_PATH"); d != "" {
		cfg.DBPath = d
	}

	return &Store{cfg: cfg, filePath: filePath}, nil
}

func (s *Store) Get() AppConfig {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.cfg
}

// Update replaces the config and persists it to disk. Returns ErrScanRunning
// if a scan is currently in progress.
func (s *Store) Update(cfg AppConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return ErrScanRunning
	}
	s.cfg = cfg
	return s.save()
}

func (s *Store) IsRunning() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.running
}

func (s *Store) SetRunning(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.running = v
}

func (s *Store) IsSetupComplete() bool {
	return s.Get().SetupDone
}

func (s *Store) save() error {
	data, err := json.MarshalIndent(s.cfg, "", "  ")
	if err != nil {
		return err
	}
	tmpFile := s.filePath + ".tmp"
	if err := os.WriteFile(tmpFile, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmpFile, s.filePath)
}

// ScraperConfig returns the persisted config block for a scraper, or an empty
// map if none exists yet.
func (s *Store) ScraperConfig(id string) map[string]any {
	cfg := s.Get()
	if cfg.Scrapers == nil {
		return map[string]any{}
	}
	if v, ok := cfg.Scrapers[id]; ok {
		return v
	}
	return map[string]any{}
}

// SetScraperConfig persists a single scraper's config block, leaving all other
// config untouched. Blocked by ErrScanRunning while a scan is in progress.
func (s *Store) SetScraperConfig(id string, values map[string]any) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return ErrScanRunning
	}
	// Reload from disk so we never clobber concurrent edits to other blocks.
	if data, err := os.ReadFile(s.filePath); err == nil {
		_ = json.Unmarshal(data, &s.cfg)
	}
	if s.cfg.Scrapers == nil {
		s.cfg.Scrapers = map[string]map[string]any{}
	}
	s.cfg.Scrapers[id] = values
	return s.save()
}

// DeleteScraperConfig removes a scraper's config block. Blocked by ErrScanRunning while a scan is in progress.
func (s *Store) DeleteScraperConfig(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running {
		return ErrScanRunning
	}
	// Reload from disk so we never clobber concurrent edits to other blocks.
	if data, err := os.ReadFile(s.filePath); err == nil {
		_ = json.Unmarshal(data, &s.cfg)
	}
	if s.cfg.Scrapers != nil {
		delete(s.cfg.Scrapers, id)
	}
	return s.save()
}
