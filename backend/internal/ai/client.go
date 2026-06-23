package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/xcvrys/jobd/backend/internal/config"
)

// Client sends a job to an LLM and returns a 0-10 score and a brief summary.
type Client interface {
	Analyze(ctx context.Context, prompt, title, company, description string) (score float64, summary string, err error)
}

// RateLimitError is returned when the provider responds with HTTP 429.
type RateLimitError struct {
	RetryAfter string // Retry-After header value; may be empty
}

func (e *RateLimitError) Error() string {
	return fmt.Sprintf("rate limited (retry-after: %s)", e.RetryAfter)
}

type llmResult struct {
	Score   float64 `json:"score"`
	Summary string  `json:"summary"`
}

func normalizeScore(s float64) float64 {
	if s > 11 {
		s /= 10
	}
	if s < 0 {
		s = 0
	}
	if s > 10 {
		s = 10
	}
	return s
}

func parseLLMResponse(content string) (llmResult, error) {
	var result llmResult

	// Tier 1: Raw Parsing
	if err := json.Unmarshal([]byte(content), &result); err == nil && result.Summary != "" {
		return result, nil
	}

	// Tier 2: Bracket Extraction
	first := strings.Index(content, "{")
	last := strings.LastIndex(content, "}")
	if first != -1 && last != -1 && last > first {
		block := content[first : last+1]
		if err := json.Unmarshal([]byte(block), &result); err == nil && result.Summary != "" {
			return result, nil
		}
	}

	// Tier 3: Regex Fallback
	reScore := regexp.MustCompile(`(?i)"?score"?\s*[:=]\s*"?([0-9]*\.?[0-9]+)"?`)
	reSummary := regexp.MustCompile(`(?i)"?summary"?\s*[:=]\s*"?([^"}]+)"?`)

	scoreMatches := reScore.FindStringSubmatch(content)
	summaryMatches := reSummary.FindStringSubmatch(content)

	if len(scoreMatches) > 1 && len(summaryMatches) > 1 {
		score, err := strconv.ParseFloat(scoreMatches[1], 64)
		if err == nil {
			result.Score = score
			result.Summary = strings.TrimSpace(summaryMatches[1])
			if result.Summary != "" {
				return result, nil
			}
		}
	}

	return result, fmt.Errorf("failed to parse llm json, raw: %s", content)
}

// ── OpenAI-compatible adapter (openrouter, groq, ollama) ──────────────────────

type openAIClient struct {
	baseURL string
	apiKey  string
	model   string
	http    *http.Client
}

func (c *openAIClient) Analyze(ctx context.Context, prompt, title, company, description string) (float64, string, error) {
	body := map[string]any{
		"model": c.model,
		"messages": []map[string]string{
			{"role": "system", "content": prompt},
			{"role": "user", "content": fmt.Sprintf("Title: %s\nCompany: %s\nDescription:\n%s", title, company, description)},
		},
		"response_format": map[string]any{
			"type": "json_object",
		},
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/chat/completions", bytes.NewReader(data))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return 0, "", &RateLimitError{RetryAfter: resp.Header.Get("Retry-After")}
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return 0, "", fmt.Errorf("provider %d: %s", resp.StatusCode, string(b))
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, "", fmt.Errorf("read response body: %w", err)
	}

	var apiResp struct {
		Error *struct {
			Message string `json:"message"`
			Code    any    `json:"code"`
		} `json:"error"`
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(b, &apiResp); err != nil {
		return 0, "", fmt.Errorf("decode response: %w, raw body: %s", err, string(b))
	}
	if apiResp.Error != nil {
		return 0, "", fmt.Errorf("provider error: %s (code: %v)", apiResp.Error.Message, apiResp.Error.Code)
	}
	if len(apiResp.Choices) == 0 {
		return 0, "", fmt.Errorf("empty choices in response, raw body: %s", string(b))
	}
	content := apiResp.Choices[0].Message.Content
	if content == "" {
		return 0, "", fmt.Errorf("empty content from model, raw body: %s", string(b))
	}

	result, err := parseLLMResponse(content)
	if err != nil {
		// Include the raw HTTP body in the parser error if it fails
		return 0, "", fmt.Errorf("%w, raw body: %s", err, string(b))
	}
	return normalizeScore(result.Score), result.Summary, nil
}

// ── Anthropic adapter ─────────────────────────────────────────────────────────

type anthropicClient struct {
	url    string
	apiKey string
	model  string
	http   *http.Client
}

func (c *anthropicClient) Analyze(ctx context.Context, prompt, title, company, description string) (float64, string, error) {
	body := map[string]any{
		"model":      c.model,
		"max_tokens": 512,
		"system":     prompt,
		"messages": []map[string]string{
			{"role": "user", "content": fmt.Sprintf("Title: %s\nCompany: %s\nDescription:\n%s", title, company, description)},
		},
	}
	data, _ := json.Marshal(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url, bytes.NewReader(data))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.apiKey)
	req.Header.Set("anthropic-version", "2023-06-01")
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusTooManyRequests {
		return 0, "", &RateLimitError{RetryAfter: resp.Header.Get("Retry-After")}
	}
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		return 0, "", fmt.Errorf("anthropic %d: %s", resp.StatusCode, string(b))
	}
	b, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, "", fmt.Errorf("read response body: %w", err)
	}

	var apiResp struct {
		Content []struct {
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(b, &apiResp); err != nil {
		return 0, "", fmt.Errorf("decode response: %w, raw body: %s", err, string(b))
	}
	if len(apiResp.Content) == 0 {
		return 0, "", fmt.Errorf("empty content in response, raw body: %s", string(b))
	}
	content := apiResp.Content[0].Text
	if content == "" {
		return 0, "", fmt.Errorf("empty content from model, raw body: %s", string(b))
	}

	result, err := parseLLMResponse(content)
	if err != nil {
		return 0, "", fmt.Errorf("%w, raw body: %s", err, string(b))
	}
	return normalizeScore(result.Score), result.Summary, nil
}

// newAnthropicClientWithURL is used in tests to override the Anthropic endpoint.
func newAnthropicClientWithURL(cfg config.AppConfig, url string) *anthropicClient {
	timeoutS := cfg.AIRequestTimeoutS
	if timeoutS <= 0 {
		timeoutS = 120
	}
	return &anthropicClient{
		url:    url,
		apiKey: cfg.AIAPIKey,
		model:  cfg.AIModel,
		http:   &http.Client{Timeout: time.Duration(timeoutS) * time.Second},
	}
}

// NewClient builds a Client from the current config.
// Anthropic uses the official Messages API; all others use OpenAI-compatible chat completions.
var providerDefaultBaseURL = map[string]string{
	"openrouter": "https://openrouter.ai/api/v1",
	"groq":       "https://api.groq.com/openai/v1",
	"ollama":     "http://localhost:11434/v1",
}

func NewClient(cfg config.AppConfig) Client {
	timeoutS := cfg.AIRequestTimeoutS
	if timeoutS <= 0 {
		timeoutS = 120
	}
	hc := &http.Client{Timeout: time.Duration(timeoutS) * time.Second}
	if cfg.AIProvider == "anthropic" {
		return &anthropicClient{
			url:    "https://api.anthropic.com/v1/messages",
			apiKey: cfg.AIAPIKey,
			model:  cfg.AIModel,
			http:   hc,
		}
	}
	return &openAIClient{
		baseURL: providerDefaultBaseURL[cfg.AIProvider],
		apiKey:  cfg.AIAPIKey,
		model:   cfg.AIModel,
		http:    hc,
	}
}

// newOpenAIClientWithURL is used in tests to override the endpoint.
func newOpenAIClientWithURL(cfg config.AppConfig, baseURL string) *openAIClient {
	timeoutS := cfg.AIRequestTimeoutS
	if timeoutS <= 0 {
		timeoutS = 120
	}
	return &openAIClient{
		baseURL: baseURL,
		apiKey:  cfg.AIAPIKey,
		model:   cfg.AIModel,
		http:    &http.Client{Timeout: time.Duration(timeoutS) * time.Second},
	}
}
