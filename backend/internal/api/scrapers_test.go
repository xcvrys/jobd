package api_test

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xcvrys/jobd/backend/internal/sse"
)

func TestGetScrapersMetaPreSetup(t *testing.T) {
	app, _ := newTestAppNoSetup(t, sse.NewBroker())
	res, err := app.Test(httptest.NewRequest("GET", "/api/v1/scrapers/meta", nil))
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("meta must be reachable pre-setup, got %d", res.StatusCode)
	}
}

func TestGetScrapersMeta(t *testing.T) {
	broker := sse.NewBroker()
	app, _ := newTestApp(t, broker)

	req := httptest.NewRequest("GET", "/api/v1/scrapers/meta", nil)
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	body, _ := io.ReadAll(res.Body)
	var meta []map[string]any
	if err := json.Unmarshal(body, &meta); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, m := range meta {
		if m["id"] == "example_node" {
			found = true
			if _, ok := m["fields"]; !ok {
				t.Error("meta entry missing fields")
			}
			vals, ok := m["values"].(map[string]any)
			if !ok || vals["enabled"] == nil {
				t.Error("meta entry values missing enabled")
			}
		}
	}
	if !found {
		t.Error("example_node not present in meta")
	}
}

func TestUpdateScraperConfig(t *testing.T) {
	broker := sse.NewBroker()
	app, store := newTestApp(t, broker)

	body := `{"enabled":true}`
	req := httptest.NewRequest("PUT", "/api/v1/scrapers/example_node/config", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	res, err := app.Test(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 {
		t.Fatalf("expected 200, got %d", res.StatusCode)
	}
	saved := store.ScraperConfig("example_node")
	if saved["enabled"] != true {
		t.Fatalf("config not persisted: %v", saved)
	}
}

func TestUpdateScraperConfigUnknownID(t *testing.T) {
	broker := sse.NewBroker()
	app, _ := newTestApp(t, broker)

	req := httptest.NewRequest("PUT", "/api/v1/scrapers/nope/config", strings.NewReader(`{"enabled":true}`))
	req.Header.Set("Content-Type", "application/json")
	res, _ := app.Test(req)
	if res.StatusCode != 404 {
		t.Fatalf("expected 404 for unknown scraper, got %d", res.StatusCode)
	}
}
