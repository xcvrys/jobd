package config_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/xcvrys/jobd/backend/internal/config"
)

func TestLoadDefaults(t *testing.T) {
	store, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := store.Get()

	// Bare-minimum server fields must be set.
	if cfg.Port != "3000" {
		t.Errorf("expected port 3000, got %s", cfg.Port)
	}
	if cfg.CORSOrigin != "http://localhost:5173" {
		t.Errorf("expected cors_origin http://localhost:5173, got %s", cfg.CORSOrigin)
	}
	if cfg.RedisAddr != "localhost:6379" {
		t.Errorf("expected redis_addr localhost:6379, got %s", cfg.RedisAddr)
	}
	// Setup must be incomplete — everything else is filled by the onboarding wizard.
	if cfg.SetupDone {
		t.Error("expected setup_done false on first run")
	}
	if cfg.DBPath != "jobd.db" {
		t.Errorf("expected fixed db_path jobd.db, got %s", cfg.DBPath)
	}
	if cfg.AIProvider != "" || cfg.AIModel != "" {
		t.Error("expected ai fields empty before onboarding")
	}
	if len(cfg.Keywords) != 0 || len(cfg.Scrapers) != 0 {
		t.Error("expected keywords and scrapers empty before onboarding")
	}
}

func TestLoadFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	data, _ := json.Marshal(config.AppConfig{
		Port:            "9090",
		DBPath:          "file.db",
		CORSOrigin:      "http://example.com",
		RedisAddr:       "redis:6380",
		AIAPIKey:        "file-key",
		AIModel:         "claude-opus-4-8",
		AIPrompt:        "custom prompt",
		Keywords:        []string{"rust", "systems"},
		BannedKeywords:  []string{"intern", "junior"},
		BannedCompanies: []string{"BadCorp"},
		Scrapers: map[string]map[string]any{
			"justjoinit": {"enabled": false},
		},
	})
	os.WriteFile(path, data, 0o644)

	store, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg := store.Get()

	if cfg.Port != "9090" {
		t.Errorf("expected 9090, got %s", cfg.Port)
	}
	if cfg.RedisAddr != "redis:6380" {
		t.Errorf("expected redis:6380, got %s", cfg.RedisAddr)
	}
	if cfg.AIAPIKey != "file-key" {
		t.Errorf("expected file-key, got %s", cfg.AIAPIKey)
	}
	if cfg.AIPrompt != "custom prompt" {
		t.Errorf("expected custom prompt, got %s", cfg.AIPrompt)
	}
	if len(cfg.Keywords) != 2 || cfg.Keywords[0] != "rust" {
		t.Errorf("unexpected keywords: %v", cfg.Keywords)
	}
	if len(cfg.BannedKeywords) != 2 {
		t.Errorf("expected 2 banned keywords, got %v", cfg.BannedKeywords)
	}
	if len(cfg.BannedCompanies) != 1 || cfg.BannedCompanies[0] != "BadCorp" {
		t.Errorf("unexpected banned companies: %v", cfg.BannedCompanies)
	}
	if len(cfg.Scrapers) != 1 {
		t.Errorf("expected 1 scraper, got %v", cfg.Scrapers)
	}
}

func TestUpdatePersistsToFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store, _ := config.Load(path)

	updated := config.AppConfig{
		Port:      "4000",
		DBPath:    "new.db",
		RedisAddr: "redis:6379",
		Keywords:  []string{"go", "rust"},
		Scrapers: map[string]map[string]any{
			"justjoinit": {"enabled": true},
		},
	}
	if err := store.Update(updated); err != nil {
		t.Fatal(err)
	}

	store2, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg := store2.Get()
	if cfg.Port != "4000" {
		t.Errorf("expected persisted port 4000, got %s", cfg.Port)
	}
	if len(cfg.Keywords) != 2 {
		t.Errorf("expected 2 keywords, got %v", cfg.Keywords)
	}
	if len(cfg.Scrapers) != 1 {
		t.Errorf("expected 1 scraper, got %v", cfg.Scrapers)
	}
}

func TestUpdateBlockedWhenRunning(t *testing.T) {
	store, _ := config.Load(filepath.Join(t.TempDir(), "config.json"))

	store.SetRunning(true)
	err := store.Update(config.AppConfig{Port: "9999"})
	if err != config.ErrScanRunning {
		t.Errorf("expected ErrScanRunning, got %v", err)
	}

	store.SetRunning(false)
	if err := store.Update(config.AppConfig{Port: "9999"}); err != nil {
		t.Errorf("expected update to succeed after stop, got %v", err)
	}
}

func TestSetAndGetScraperConfig(t *testing.T) {
	store, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SetScraperConfig("linkedin", map[string]any{"enabled": true, "location": "Berlin"}); err != nil {
		t.Fatal(err)
	}
	got := store.ScraperConfig("linkedin")
	if got["enabled"] != true || got["location"] != "Berlin" {
		t.Fatalf("unexpected scraper config: %v", got)
	}
	if len(store.ScraperConfig("missing")) != 0 {
		t.Error("expected empty map for unknown scraper")
	}
}

func TestSetScraperConfigBlockedWhenRunning(t *testing.T) {
	store, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	store.SetRunning(true)
	if err := store.SetScraperConfig("linkedin", map[string]any{"enabled": true}); err != config.ErrScanRunning {
		t.Fatalf("expected ErrScanRunning, got %v", err)
	}
}

func TestScheduleConfigRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	store, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	cfg := store.Get()
	cfg.SetupDone = true
	cfg.Schedule = config.ScheduleConfig{
		Cron:          "0 */6 * * *",
		JitterMinutes: 15,
	}
	if err := store.Update(cfg); err != nil {
		t.Fatalf("Update: %v", err)
	}

	store2, err := config.Load(path)
	if err != nil {
		t.Fatalf("reload: %v", err)
	}
	got := store2.Get().Schedule
	if got.Cron != "0 */6 * * *" || got.JitterMinutes != 15 {
		t.Errorf("round-trip mismatch: %+v", got)
	}
}

func TestGetReturnsInMemoryState(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")
	store, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	updated := store.Get()
	updated.Port = "9999"
	if err := store.Update(updated); err != nil {
		t.Fatal(err)
	}
	// Delete the file — Get() must still return the in-memory state
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	got := store.Get()
	if got.Port != "9999" {
		t.Fatalf("expected port 9999, got %s", got.Port)
	}
}

func TestScraperConfigRoundTrip(t *testing.T) {
	store, _ := config.Load(filepath.Join(t.TempDir(), "cfg.json"))
	vals := map[string]any{"enabled": true, "location": "Warsaw"}
	if err := store.SetScraperConfig("pracujpl", vals); err != nil {
		t.Fatal(err)
	}
	got := store.ScraperConfig("pracujpl")
	if got["location"] != "Warsaw" {
		t.Fatalf("expected Warsaw, got %v", got["location"])
	}
	if got["enabled"] != true {
		t.Fatalf("expected enabled true, got %v", got["enabled"])
	}
}

func TestScraperConfigUnknownID(t *testing.T) {
	store, _ := config.Load(filepath.Join(t.TempDir(), "cfg.json"))
	got := store.ScraperConfig("nonexistent")
	if len(got) != 0 {
		t.Fatalf("expected empty map, got %v", got)
	}
}

func TestAIConfigFields(t *testing.T) {
	raw := `{"ai_rate_limit_rpm": 15, "ai_request_timeout_s": 60}`
	var cfg config.AppConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if cfg.AIRateLimitRPM != 15 {
		t.Errorf("AIRateLimitRPM = %d, want 15", cfg.AIRateLimitRPM)
	}
	if cfg.AIRequestTimeoutS != 60 {
		t.Errorf("AIRequestTimeoutS = %d, want 60", cfg.AIRequestTimeoutS)
	}
}

func TestAIConfigDefaults(t *testing.T) {
	raw := `{}`
	var cfg config.AppConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if cfg.AIRateLimitRPM != 0 {
		t.Errorf("AIRateLimitRPM = %d, want 0", cfg.AIRateLimitRPM)
	}
	if cfg.AIRequestTimeoutS != 0 {
		t.Errorf("AIRequestTimeoutS = %d, want 0", cfg.AIRequestTimeoutS)
	}
}
