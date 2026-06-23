package ai

import (
	"strings"

	"github.com/xcvrys/jobd/backend/internal/config"
)

// buildPrompt resolves {{reference}} placeholders in the prompt template.
// Config references: {{keywords}}, {{banned_keywords}}, {{banned_companies}}.
// Job references: {{job_title}}, {{job_company}}, {{job_description}}, {{job_url}}.
func buildPrompt(template string, cfg config.AppConfig, title, company, url, description string) string {
	r := strings.NewReplacer(
		"{{keywords}}", strings.Join(cfg.Keywords, ", "),
		"{{banned_keywords}}", strings.Join(cfg.BannedKeywords, ", "),
		"{{banned_companies}}", strings.Join(cfg.BannedCompanies, ", "),
		"{{job_title}}", title,
		"{{job_company}}", company,
		"{{job_url}}", url,
		"{{job_description}}", description,
	)
	prompt := r.Replace(template)
	return strings.TrimSpace(prompt) + "\n\nYou must respond ONLY with a valid JSON object matching this schema: {\"score\": 8.5, \"summary\": \"Brief explanation\"}."
}
