package ai

import (
	"net/http"
	"strconv"
	"time"

	"golang.org/x/time/rate"
)

var providerDefaultRPM = map[string]int{
	"anthropic":  50,
	"openrouter": 20,
	"groq":       30,
	"ollama":     10,
}

// limiterForProvider returns a token-bucket rate limiter for the given provider.
// Returns nil for providers with no limit (ollama, unknown).
func limiterForProvider(provider string, rpmOverride int) *rate.Limiter {
	rpm := rpmOverride
	if rpm <= 0 {
		rpm = providerDefaultRPM[provider]
	}
	if rpm <= 0 {
		return nil
	}
	r := rate.Limit(float64(rpm) / 60.0)
	return rate.NewLimiter(r, 1)
}

// parseRetryAfter parses a Retry-After header value (integer seconds or HTTP date).
// Returns 60s if the header is absent or unparseable.
func parseRetryAfter(s string) time.Duration {
	if s == "" {
		return 60 * time.Second
	}
	if n, err := strconv.Atoi(s); err == nil {
		return time.Duration(n) * time.Second
	}
	if t, err := http.ParseTime(s); err == nil {
		d := time.Until(t)
		if d < 0 {
			return 0
		}
		return d
	}
	return 60 * time.Second
}
