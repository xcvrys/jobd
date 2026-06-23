package api_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/api"
	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/db"
	"github.com/xcvrys/jobd/backend/internal/scheduler"
	"github.com/xcvrys/jobd/backend/internal/sse"
)

func newTestDB(t *testing.T) (*db.Queries, *sql.DB) {
	t.Helper()
	conn, err := db.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	q := db.New(conn)
	if err := db.Seed(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	if err := db.SeedScrapers(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	return q, conn
}

// newTestApp creates a Fiber app with setup already marked complete.
func newTestApp(t *testing.T, broker *sse.Broker) (*fiber.App, *config.Store) {
	t.Helper()
	store, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := store.Get()
	cfg.SetupDone = true
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	if err := store.Update(cfg); err != nil {
		t.Fatal(err)
	}
	app := fiber.New()
	q, conn := newTestDB(t)
	sched := scheduler.New(store, broker, nil, nil, nil)
	api.NewServer(store, broker, q, conn, sched, nil, nil, nil).Register(app)
	return app, store
}

// newTestAppNoSetup creates an app with setup NOT complete (for setup endpoint tests).
func newTestAppNoSetup(t *testing.T, broker *sse.Broker) (*fiber.App, *config.Store) {
	t.Helper()
	store, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := store.Get()
	cfg.DBPath = filepath.Join(t.TempDir(), "test.db")
	store.Update(cfg)
	app := fiber.New()
	q, conn := newTestDB(t)
	sched := scheduler.New(store, broker, nil, nil, nil)
	api.NewServer(store, broker, q, conn, sched, nil, nil, nil).Register(app)
	return app, store
}

func TestHealth(t *testing.T) {
	app, _ := newTestApp(t, sse.NewBroker())
	req := httptest.NewRequest("GET", "/api/health", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status ok, got %s", body["status"])
	}
}

func TestGetJobs(t *testing.T) {
	app, _ := newTestApp(t, sse.NewBroker())
	req := httptest.NewRequest("GET", "/api/v1/jobs", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var jobs []db.Job
	if err := json.NewDecoder(resp.Body).Decode(&jobs); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(jobs) == 0 {
		t.Fatal("expected at least one job in response")
	}
	for _, j := range jobs {
		if j.Hash == "" {
			t.Error("job missing ID")
		}
		if j.Title == "" {
			t.Error("job missing Title")
		}
	}
}

func TestTriggerScan(t *testing.T) {
	broker := sse.NewBroker()
	go broker.Run()
	app, _ := newTestApp(t, broker)

	req := httptest.NewRequest("POST", "/api/v1/scan/trigger", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var body map[string]bool
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if !body["ok"] {
		t.Fatal("expected ok:true in response")
	}
}

func TestTriggerScanWhileRunning(t *testing.T) {
	broker := sse.NewBroker()
	go broker.Run()
	app, store := newTestApp(t, broker)
	store.SetRunning(true)

	req := httptest.NewRequest("POST", "/api/v1/scan/trigger", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestGetConfig(t *testing.T) {
	app, _ := newTestApp(t, sse.NewBroker())
	req := httptest.NewRequest("GET", "/api/v1/config", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var body struct {
		Config      config.AppConfig `json:"config"`
		ScanRunning bool             `json:"scan_running"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if body.Config.Port == "" {
		t.Fatal("expected port in config response")
	}
	if body.ScanRunning {
		t.Fatal("expected scan_running to be false")
	}
}

func TestUpdateConfig(t *testing.T) {
	app, _ := newTestApp(t, sse.NewBroker())
	body := `{"port":"4000","db_path":"new.db","cors_origin":"http://example.com","schedule":{"cron":"0 */6 * * *"}}`
	req := httptest.NewRequest("PUT", "/api/v1/config", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var result struct {
		Config config.AppConfig `json:"config"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if result.Config.Port != "4000" {
		t.Errorf("expected port 4000, got %s", result.Config.Port)
	}
}

func TestUpdateConfigBlockedWhileRunning(t *testing.T) {
	app, store := newTestApp(t, sse.NewBroker())
	store.SetRunning(true)

	body := `{"port":"4000","db_path":"new.db","cors_origin":"http://example.com","schedule":{"cron":"0 */6 * * *"}}`
	req := httptest.NewRequest("PUT", "/api/v1/config", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusConflict {
		t.Fatalf("expected 409, got %d", resp.StatusCode)
	}
}

func TestUpdateConfig_PartialUpdate_PreservesUntouchedFields(t *testing.T) {
	app, store := newTestApp(t, sse.NewBroker())

	initial := store.Get()
	initial.Keywords = []string{"Python"}
	initial.Port = "3001"
	initial.Schedule = config.ScheduleConfig{Cron: "@every 10m", JitterMinutes: 5}
	if err := store.Update(initial); err != nil {
		t.Fatal(err)
	}

	body := `{"keywords": ["Go", "React"]}`
	req := httptest.NewRequest("PUT", "/api/v1/config", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	var result struct {
		Config config.AppConfig `json:"config"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(result.Config.Keywords) != 2 || result.Config.Keywords[0] != "Go" {
		t.Errorf("expected keywords [Go React], got %v", result.Config.Keywords)
	}
	if result.Config.Port != "3001" {
		t.Errorf("expected port 3001 preserved, got %s", result.Config.Port)
	}
	if result.Config.Schedule.Cron != "@every 10m" {
		t.Errorf("expected cron @every 10m preserved, got %s", result.Config.Schedule.Cron)
	}
	if result.Config.Schedule.JitterMinutes != 5 {
		t.Errorf("expected jitter_minutes 5 preserved, got %d", result.Config.Schedule.JitterMinutes)
	}
}

func TestUpdateConfig_ProtectedFieldsNotOverridable(t *testing.T) {
	app, store := newTestApp(t, sse.NewBroker())

	initial := store.Get()
	initial.DBPath = "real.db"
	initial.Schedule = config.ScheduleConfig{Cron: "@every 10m"}
	initial.Scrapers = map[string]map[string]any{"example_node": {"enabled": true}}
	if err := store.Update(initial); err != nil {
		t.Fatal(err)
	}

	body := `{"setup_done": false, "db_path": "evil.db", "scrapers": {}, "port": "9999"}`
	req := httptest.NewRequest("PUT", "/api/v1/config", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}

	cfg := store.Get()
	if !cfg.SetupDone {
		t.Error("setup_done must not be clearable via UpdateConfig")
	}
	if cfg.DBPath != "real.db" {
		t.Errorf("db_path must not be overridable, got %s", cfg.DBPath)
	}
	if len(cfg.Scrapers) == 0 {
		t.Error("scrapers must not be overridable via UpdateConfig")
	}
	// non-protected field should update normally
	if cfg.Port != "9999" {
		t.Errorf("expected port updated to 9999, got %s", cfg.Port)
	}
}

func TestUpdateConfig_InvalidBody(t *testing.T) {
	app, _ := newTestApp(t, sse.NewBroker())

	req := httptest.NewRequest("PUT", "/api/v1/config", strings.NewReader("not json"))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusBadRequest {
		t.Fatalf("expected 400, got %d", resp.StatusCode)
	}
}

func TestUpdateConfig_InvalidCronInPartialUpdate(t *testing.T) {
	app, store := newTestApp(t, sse.NewBroker())

	initial := store.Get()
	initial.Schedule = config.ScheduleConfig{Cron: "@every 10m"}
	if err := store.Update(initial); err != nil {
		t.Fatal(err)
	}

	body := `{"schedule": {"cron": "not a cron"}}`
	req := httptest.NewRequest("PUT", "/api/v1/config", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", resp.StatusCode)
	}
	var result struct {
		Fields map[string]string `json:"fields"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if result.Fields["schedule.cron"] == "" {
		t.Error("expected schedule.cron field error")
	}
}

func TestGetSetupStatus(t *testing.T) {
	app, _ := newTestAppNoSetup(t, sse.NewBroker())

	req := httptest.NewRequest("GET", "/api/v1/setup/status", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var body map[string]bool
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if body["done"] {
		t.Fatal("expected done:false before setup")
	}
}

func TestCompleteSetup(t *testing.T) {
	app, store := newTestAppNoSetup(t, sse.NewBroker())

	if store.IsSetupComplete() {
		t.Fatal("expected setup not complete before POST /setup")
	}

	// Minimal valid payload — no db_path, ai_base_url, or ai_prompt needed
	body := `{
		"ai_provider": "openrouter",
		"ai_api_key": "sk-test",
		"scrapers": {"example_node": {"enabled": true}},
		"keywords": ["golang","backend"],
		"schedule": {"cron": "0 */6 * * *", "jitter_minutes": 15}
	}`
	req := httptest.NewRequest("POST", "/api/v1/setup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		bodyBytes, _ := io.ReadAll(resp.Body)
		t.Fatalf("expected 200, got %d. body: %s", resp.StatusCode, string(bodyBytes))
	}
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if result["ok"] != true {
		t.Fatal("expected ok:true")
	}
	if !store.IsSetupComplete() {
		t.Fatal("expected setup complete after POST /setup")
	}
	cfg := store.Get()
	if cfg.AIProvider != "openrouter" {
		t.Errorf("expected ai_provider openrouter, got %s", cfg.AIProvider)
	}
	if cfg.AIModel != "openai/gpt-4o-mini" {
		t.Errorf("expected openrouter default model, got %s", cfg.AIModel)
	}
}

func TestCompleteSetupValidation(t *testing.T) {
	cases := []struct {
		name  string
		body  string
		field string
	}{
		{
			name:  "missing ai_provider",
			body:  `{"ai_api_key":"k","scrapers":{"example_node":{"enabled":true}},"keywords":["go"],"schedule":{"cron":"0 */6 * * *"}}`,
			field: "ai_provider",
		},
		{
			name:  "no enabled scraper",
			body:  `{"ai_provider":"anthropic","ai_api_key":"k","scrapers":{"example_node":{"enabled":false}},"keywords":["go"],"schedule":{"cron":"0 */6 * * *"}}`,
			field: "scrapers",
		},
		{
			name:  "empty keywords",
			body:  `{"ai_provider":"anthropic","ai_api_key":"k","scrapers":{"example_node":{"enabled":true}},"keywords":[],"schedule":{"cron":"0 */6 * * *"}}`,
			field: "keywords",
		},
		{
			name:  "missing cron",
			body:  `{"ai_provider":"anthropic","ai_api_key":"k","scrapers":{"example_node":{"enabled":true}},"keywords":["go"],"schedule":{}}`,
			field: "schedule.cron",
		},
		{
			name:  "invalid cron expression",
			body:  `{"ai_provider":"anthropic","ai_api_key":"k","scrapers":{"example_node":{"enabled":true}},"keywords":["go"],"schedule":{"cron":"not a cron"}}`,
			field: "schedule.cron",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app, _ := newTestAppNoSetup(t, sse.NewBroker())
			req := httptest.NewRequest("POST", "/api/v1/setup", strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")

			resp, err := app.Test(req)
			if err != nil {
				t.Fatal(err)
			}
			if resp.StatusCode != fiber.StatusUnprocessableEntity {
				t.Fatalf("expected 422, got %d", resp.StatusCode)
			}
			var body struct {
				Error  string            `json:"error"`
				Fields map[string]string `json:"fields"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatalf("decode error: %v", err)
			}
			if _, ok := body.Fields[tc.field]; !ok {
				t.Errorf("expected field error for %q, got fields: %v", tc.field, body.Fields)
			}
		})
	}
}

func TestSetupGateBlocks(t *testing.T) {
	app, _ := newTestAppNoSetup(t, sse.NewBroker())

	req := httptest.NewRequest("GET", "/api/v1/jobs", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusServiceUnavailable {
		t.Fatalf("expected 503, got %d", resp.StatusCode)
	}
	var body map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if body["error"] != "setup_required" {
		t.Errorf("expected error setup_required, got %s", body["error"])
	}
}

func TestGetJobs_FilterByStatus(t *testing.T) {
	app, _ := newTestApp(t, sse.NewBroker())
	req := httptest.NewRequest("GET", "/api/v1/jobs?status=new", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var jobs []db.Job
	if err := json.NewDecoder(resp.Body).Decode(&jobs); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(jobs) == 0 {
		t.Fatal("expected at least one job with status 'new'")
	}
	for _, j := range jobs {
		if j.Status != "new" {
			t.Errorf("expected status 'new', got %q for job %s", j.Status, j.Hash)
		}
	}
}

func TestGetJobs_FilterByTitle(t *testing.T) {
	app, _ := newTestApp(t, sse.NewBroker())
	req := httptest.NewRequest("GET", "/api/v1/jobs?title=Go", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var jobs []db.Job
	if err := json.NewDecoder(resp.Body).Decode(&jobs); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	if len(jobs) == 0 {
		t.Fatal("expected at least one job with title containing 'go'")
	}
	for _, j := range jobs {
		if !strings.Contains(strings.ToLower(j.Title), "go") {
			t.Errorf("expected title to contain 'go', got %q", j.Title)
		}
	}
}

func TestGetJobs_SortByScoreDesc(t *testing.T) {
	app, _ := newTestApp(t, sse.NewBroker())
	req := httptest.NewRequest("GET", "/api/v1/jobs?sort=ai_score&order=desc", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var jobs []db.Job
	if err := json.NewDecoder(resp.Body).Decode(&jobs); err != nil {
		t.Fatalf("decode error: %v", err)
	}
	for i := 1; i < len(jobs); i++ {
		if jobs[i].AiScore > jobs[i-1].AiScore {
			t.Errorf("expected descending score order, got %.1f after %.1f at index %d",
				jobs[i].AiScore, jobs[i-1].AiScore, i)
		}
	}
}

func TestGetJobs_InvalidSortIgnored(t *testing.T) {
	app, _ := newTestApp(t, sse.NewBroker())
	// Injected sort should be silently replaced with discovered_at; must not 500.
	req := httptest.NewRequest("GET", "/api/v1/jobs?sort=DROP+TABLE+jobs", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
}
