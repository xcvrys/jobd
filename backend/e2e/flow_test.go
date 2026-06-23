package e2e_test

import (
	"bytes"
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/db"
)

func TestE2E_GetJobsFlow(t *testing.T) {
	env := SetupE2EEnv(t)

	// 1. Verify health
	req := httptest.NewRequest("GET", "/api/health", nil)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 OK for health, got %d", resp.StatusCode)
	}

	// 2. Fetch seeded jobs
	req = httptest.NewRequest("GET", "/api/v1/jobs", nil)
	resp, err = env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 OK for jobs, got %d", resp.StatusCode)
	}

	var jobs []db.Job
	if err := json.NewDecoder(resp.Body).Decode(&jobs); err != nil {
		t.Fatal(err)
	}

	if len(jobs) == 0 {
		t.Fatal("expected at least one job from seed data")
	}

	// 3. Update job status
	jobToUpdate := jobs[0]
	updateBody := `{"status":"applied"}`
	req = httptest.NewRequest("PATCH", "/api/v1/jobs/"+jobToUpdate.Hash+"/status", bytes.NewBufferString(updateBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 OK for patch job status, got %d", resp.StatusCode)
	}

	// Verify update
	req = httptest.NewRequest("GET", "/api/v1/jobs?status=applied", nil)
	resp, err = env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	var appliedJobs []db.Job
	if err := json.NewDecoder(resp.Body).Decode(&appliedJobs); err != nil {
		t.Fatal(err)
	}

	found := false
	for _, j := range appliedJobs {
		if j.Hash == jobToUpdate.Hash {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("job was not updated to 'applied' status")
	}
}

func TestE2E_ConfigUpdateFlow(t *testing.T) {
	env := SetupE2EEnv(t)

	// Fetch current config
	req := httptest.NewRequest("GET", "/api/v1/config", nil)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}

	var configResp struct {
		Config map[string]any `json:"config"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&configResp); err != nil {
		t.Fatal(err)
	}

	// Update config port
	updateBody := `{"port":"8080"}`
	req = httptest.NewRequest("PUT", "/api/v1/config", bytes.NewBufferString(updateBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 OK for config update, got %d", resp.StatusCode)
	}

	// Wait briefly to ensure store sync
	time.Sleep(10 * time.Millisecond)

	// Verify store has the updated port
	if env.Store.Get().Port != "8080" {
		t.Fatalf("expected store port to be updated to 8080, got %s", env.Store.Get().Port)
	}
}

func TestE2E_SetupFlow(t *testing.T) {
	env := SetupE2EEnv(t)

	// Reset setup done to false for this test
	cfg := env.Store.Get()
	cfg.SetupDone = false
	if err := env.Store.Update(cfg); err != nil {
		t.Fatal(err)
	}

	// Try to access gated endpoint (should fail)
	req := httptest.NewRequest("GET", "/api/v1/jobs", nil)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusServiceUnavailable {
		t.Fatalf("expected 503 for jobs before setup, got %d", resp.StatusCode)
	}

	// Complete setup
	body := `{
		"ai_provider": "openrouter",
		"ai_api_key": "sk-test",
		"scrapers": {"example_node": {"enabled": true}},
		"keywords": ["golang","backend"],
		"schedule": {"cron": "0 */6 * * *", "jitter_minutes": 15}
	}`
	req = httptest.NewRequest("POST", "/api/v1/setup", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	resp, err = env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 OK for setup, got %d", resp.StatusCode)
	}

	// Verify setup is complete in store
	if !env.Store.IsSetupComplete() {
		t.Fatal("expected store to reflect setup complete")
	}

	// Access gated endpoint again (should pass)
	req = httptest.NewRequest("GET", "/api/v1/jobs", nil)
	resp, err = env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 OK for jobs after setup, got %d", resp.StatusCode)
	}
}

func TestE2E_TriggerScanAndLogsFlow(t *testing.T) {
	env := SetupE2EEnv(t)

	// Trigger a scan
	req := httptest.NewRequest("POST", "/api/v1/scan/trigger", nil)
	resp, err := env.App.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("expected 200 OK for scan trigger, got %d", resp.StatusCode)
	}

	// Wait and retry a few times for the goroutine to emit log
	var logsResp []map[string]any
	for range 10 {
		time.Sleep(50 * time.Millisecond)
		req = httptest.NewRequest("GET", "/api/v1/logs", nil)
		resp, err = env.App.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != fiber.StatusOK {
			t.Fatalf("expected 200 OK for logs, got %d", resp.StatusCode)
		}

		if err := json.NewDecoder(resp.Body).Decode(&logsResp); err != nil {
			t.Fatal(err)
		}

		if len(logsResp) > 0 {
			break
		}
	}

	if len(logsResp) == 0 {
		t.Fatal("expected at least one log entry (e.g. scan triggered)")
	}
}
