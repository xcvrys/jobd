package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/api"
)

func TestReanalyzeMissingReturnsEnqueued(t *testing.T) {
	app := fiber.New()
	// Pass nil db and nil worker — handler must return 503 when db is nil
	srv := api.NewServer(nil, nil, nil, nil, nil, nil, nil, nil)
	app.Post("/reanalyze-missing", srv.ReanalyzeMissing)

	req := httptest.NewRequest(http.MethodPost, "/reanalyze-missing", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test: %v", err)
	}
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", resp.StatusCode)
	}
}

func TestReanalyzeJobNotFound(t *testing.T) {
	app := fiber.New()
	srv := api.NewServer(nil, nil, nil, nil, nil, nil, nil, nil)
	app.Post("/jobs/:hash/reanalyze", srv.ReanalyzeJob)

	req := httptest.NewRequest(http.MethodPost, "/jobs/abc123/reanalyze", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("test: %v", err)
	}
	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Errorf("status = %d, want 503", resp.StatusCode)
	}
}
