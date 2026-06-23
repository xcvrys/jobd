package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/xcvrys/jobd/backend/internal/config"
)

func TestNormalizeScore(t *testing.T) {
	tests := []struct {
		input float64
		want  float64
	}{
		{7.4, 7.4},
		{73.7, 7.37},
		{100.0, 10.0},
		{0.0, 0.0},
		{-1.0, 0.0},
		{10.0, 10.0},
		{10.1, 10.0},
		{10.5, 10.0},
		{11.0, 10.0},
	}
	for _, tt := range tests {
		got := normalizeScore(tt.input)
		if abs(got-tt.want) > 0.01 {
			t.Errorf("normalizeScore(%.2f) = %.4f, want %.4f", tt.input, got, tt.want)
		}
	}
}

func TestOpenAIClientAnalyze(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		resp := map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": `{"score": 8.0, "summary": "great match"}`}},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	cfg := config.AppConfig{
		AIProvider: "openrouter",
		AIAPIKey:   "test-key",
		AIModel:    "test-model",
	}
	client := newOpenAIClientWithURL(cfg, srv.URL)
	score, summary, err := client.Analyze(context.Background(), "you are helpful", "Engineer", "Acme", "http://example.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if abs(score-8.0) > 0.01 {
		t.Errorf("score = %.2f, want 8.0", score)
	}
	if summary != "great match" {
		t.Errorf("summary = %q, want %q", summary, "great match")
	}
}

func TestOpenAIClientRateLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer srv.Close()

	cfg := config.AppConfig{
		AIProvider: "openrouter",
		AIAPIKey:   "test-key",
		AIModel:    "test-model",
	}
	client := newOpenAIClientWithURL(cfg, srv.URL)
	_, _, err := client.Analyze(context.Background(), "prompt", "title", "company", "url")
	if err == nil {
		t.Fatal("expected RateLimitError, got nil")
	}
	rlErr, ok := err.(*RateLimitError)
	if !ok {
		t.Fatalf("expected *RateLimitError, got %T: %v", err, err)
	}
	if rlErr.RetryAfter != "30" {
		t.Errorf("RetryAfter = %q, want %q", rlErr.RetryAfter, "30")
	}
}

func TestAnthropicClientAnalyze(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("x-api-key") != "test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		resp := map[string]any{
			"content": []map[string]string{
				{"text": `{"score": 6.5, "summary": "decent match"}`},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	cfg := config.AppConfig{
		AIProvider: "anthropic",
		AIAPIKey:   "test-key",
		AIModel:    "claude-test",
	}
	// Override the Anthropic URL for test
	client := newAnthropicClientWithURL(cfg, srv.URL+"/v1/messages")
	score, summary, err := client.Analyze(context.Background(), "prompt", "Engineer", "Corp", "http://x.com")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if abs(score-6.5) > 0.01 {
		t.Errorf("score = %.2f, want 6.5", score)
	}
	if summary != "decent match" {
		t.Errorf("summary = %q, want %q", summary, "decent match")
	}
}
