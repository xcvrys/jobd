package ai

import (
	"testing"
	"time"
)

func TestLimiterForProvider(t *testing.T) {
	tests := []struct {
		provider    string
		rpmOverride int
		wantNil     bool
		wantRPM     float64
	}{
		{"anthropic", 0, false, 50},
		{"openrouter", 0, false, 20},
		{"groq", 0, false, 30},
		{"ollama", 0, false, 10},
		{"unknown", 0, true, 0},
		{"anthropic", 10, false, 10},
		{"openrouter", 5, false, 5},
	}
	for _, tt := range tests {
		l := limiterForProvider(tt.provider, tt.rpmOverride)
		if tt.wantNil && l != nil {
			t.Errorf("provider=%s rpmOverride=%d: want nil limiter, got non-nil", tt.provider, tt.rpmOverride)
		}
		if !tt.wantNil && l == nil {
			t.Errorf("provider=%s rpmOverride=%d: want non-nil limiter, got nil", tt.provider, tt.rpmOverride)
		}
		if l != nil {
			gotRPM := float64(l.Limit()) * 60
			if abs(gotRPM-tt.wantRPM) > 0.01 {
				t.Errorf("provider=%s rpmOverride=%d: rate = %.2f RPM, want %.2f", tt.provider, tt.rpmOverride, gotRPM, tt.wantRPM)
			}
		}
	}
}

func TestParseRetryAfter(t *testing.T) {
	tests := []struct {
		input   string
		wantMin time.Duration
		wantMax time.Duration
	}{
		{"", 59 * time.Second, 61 * time.Second},
		{"30", 29 * time.Second, 31 * time.Second},
		{"invalid", 59 * time.Second, 61 * time.Second},
	}
	for _, tt := range tests {
		got := parseRetryAfter(tt.input)
		if got < tt.wantMin || got > tt.wantMax {
			t.Errorf("parseRetryAfter(%q) = %v, want between %v and %v", tt.input, got, tt.wantMin, tt.wantMax)
		}
	}
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}
