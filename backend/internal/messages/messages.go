package messages

import (
	"fmt"
	"time"
)

const (
	AppStarted             = "Welcome to jobd"
	ScanStartedSched       = "scheduled scan started"
	ScanStartedManual      = "manual scan started"
	SettingsSaved          = "settings saved"
	ScanCancelled          = "scan cancelled"
	AIDisabled             = "AI: disabled — skipping analysis"
	AISkippedMissingConfig = "AI: skipping — api_key or prompt not configured"
	AIQueueDrained         = "AI: queue drained"
)

func FormatNextScan(d time.Duration) string {
	if d <= 0 {
		return "next scan scheduled — starting soon"
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf("next scan scheduled in %dh %dm", h, m)
	}
	return fmt.Sprintf("next scan scheduled in %dm", m)
}

// Scraper Messages
func ScrapingStarted(id string) string {
	return fmt.Sprintf("scraping %s", id)
}

func ScraperError(id string, err error) string {
	return fmt.Sprintf("%s: %v", id, err)
}

func ScraperDone(id string) string {
	return fmt.Sprintf("%s: done", id)
}

func ScraperFetchingPage(scraperID string, page, totalPages int) string {
	return fmt.Sprintf("%s: fetching page %d of %d", scraperID, page, totalPages)
}

func ScraperFailedSave(scraperID string, err error) string {
	return fmt.Sprintf("%s: failed to save job: %v", scraperID, err)
}

func ScraperPageProcessed(scraperID string, page, count int) string {
	return fmt.Sprintf("%s: page %d — %d jobs processed", scraperID, page, count)
}

// AI Messages
func AIAnalyzing(title, company string) string {
	return fmt.Sprintf("AI: analyzing '%s @ %s'", title, company)
}

func AIFailedRetries(title, company string, retries int, err error) string {
	return fmt.Sprintf("AI: failed '%s @ %s' after %d retries - %v", title, company, retries, err)
}

func AIFailedMarkDone(title string, err error) string {
	return fmt.Sprintf("AI: failed to mark '%s' done: %v", title, err)
}

func AIAnalyzed(title, company string, score float64) string {
	return fmt.Sprintf("AI: analyzed '%s @ %s' → score %.1f", title, company, score)
}

func AIRateLimit(waitSeconds int) string {
	return fmt.Sprintf("AI: rate limit hit, waiting %ds", waitSeconds)
}

func AITimeout(title, company string) string {
	return fmt.Sprintf("AI: timeout analyzing '%s @ %s'", title, company)
}

func AIInvalidResponse(title, company string, err error) string {
	return fmt.Sprintf("AI: invalid response for '%s @ %s': %v", title, company, err)
}

// Dynamic Scraper Messages
func DynamicScraperCreated(name string) string {
	return fmt.Sprintf("dynamic scraper '%s' created", name)
}

func DynamicScraperUpdated(name string) string {
	return fmt.Sprintf("dynamic scraper '%s' updated", name)
}

func DynamicScraperDeleted(id string) string {
	return fmt.Sprintf("dynamic scraper '%s' deleted", id)
}
