package api

import (
	"context"
	"maps"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/db"
	"github.com/xcvrys/jobd/backend/internal/scraper"
)

// SetupInput is the body for POST /api/v1/setup.
// Only fields the user must or may provide are included; everything else is
// derived automatically (AIBaseURL, AIPrompt, DBPath).
type SetupInput struct {
	// Required
	AIProvider string                    `json:"ai_provider"`
	AIAPIKey   string                    `json:"ai_api_key"`
	Scrapers   map[string]map[string]any `json:"scrapers"` // scraperID -> values
	Keywords   []string                  `json:"keywords"` // ≥1 entry
	Schedule   config.ScheduleConfig     `json:"schedule"`

	// Optional
	AIEnabled       bool     `json:"ai_enabled"`
	AIPrompt        string   `json:"ai_prompt"`
	AIModel         string   `json:"ai_model"` // overrides the provider default
	BannedKeywords  []string `json:"banned_keywords"`
	BannedCompanies []string `json:"banned_companies"`
}

// aiProviderDefaults holds the default model per provider.
var aiProviderDefaults = map[string]struct {
	model string
}{
	"anthropic":  {"claude-haiku-4-5-20251001"},
	"openrouter": {"openai/gpt-4o-mini"},
	"groq":       {"llama-3.1-8b-instant"},
	"ollama":     {"llama3"},
}

func validateSetupInput(input SetupInput, queries *db.Queries) map[string]string {
	fields := map[string]string{}

	if input.AIProvider == "" {
		fields["ai_provider"] = "required"
	}
	// We no longer require AIAPIKey here. If it's missing, we just disable AI later.

	enabledCount := 0
	for id, vals := range input.Scrapers {
		if _, err := queries.GetDynamicScraper(context.Background(), id); err != nil {
			continue
		}
		if en, _ := vals["enabled"].(bool); en {
			enabledCount++
		}
	}
	if enabledCount == 0 {
		fields["scrapers"] = "enable at least one scraper"
	}
	if len(input.Keywords) == 0 {
		fields["keywords"] = "at least one keyword is required"
	}

	maps.Copy(fields, validateSchedule(input.Schedule))

	return fields
}

func validateSchedule(s config.ScheduleConfig) map[string]string {
	errs := map[string]string{}
	if s.Cron == "" {
		errs["schedule.cron"] = "required"
	} else if _, err := cronParser.Parse(s.Cron); err != nil {
		errs["schedule.cron"] = "invalid cron expression"
	}
	return errs
}

func (s *Server) GetSetupStatus(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"done": s.Store.IsSetupComplete()})
}

func (s *Server) CompleteSetup(c *fiber.Ctx) error {
		var input SetupInput
		if err := c.BodyParser(&input); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
		}

		if errs := validateSetupInput(input, s.Queries); len(errs) > 0 {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"error":  "validation failed",
				"fields": errs,
			})
		}

		cfg := s.Store.Get()

		cfg.AIEnabled = input.AIEnabled
		cfg.AIProvider = input.AIProvider
		cfg.AIAPIKey = input.AIAPIKey
		cfg.AIPrompt = input.AIPrompt

		if cfg.AIEnabled && cfg.AIProvider != "ollama" && cfg.AIAPIKey == "" {
			cfg.AIEnabled = false
		}

		// Auto-wire default model from the known provider map
		if p, ok := aiProviderDefaults[input.AIProvider]; ok {
			cfg.AIModel = p.model
		}
		// User override for model (optional)
		if input.AIModel != "" {
			cfg.AIModel = input.AIModel
		}

		cfg.Scrapers = map[string]map[string]any{}
		for id, vals := range input.Scrapers {
			dyn, err := s.Queries.GetDynamicScraper(c.Context(), id)
			if err != nil {
				continue
			}
			scr := scraper.NewDynamicScraper(dyn.ID, dyn.Name, dyn.Description, dyn.Engine, dyn.Script, dyn.FieldsJson)
			clean, errs := scraper.Coerce(scr, vals)
			if len(errs) > 0 {
				return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
					"error":  "validation failed",
					"fields": fiber.Map{id: errs},
				})
			}
			cfg.Scrapers[id] = clean
		}
		cfg.Keywords = input.Keywords
		cfg.BannedKeywords = input.BannedKeywords
		cfg.BannedCompanies = input.BannedCompanies
		cfg.Schedule = input.Schedule
		cfg.SetupDone = true

		if err := s.Store.Update(cfg); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save setup"})
		}

		if err := s.InitServices(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to initialize services: " + err.Error()})
		}

		return c.JSON(fiber.Map{"ok": true})
}

func (s *Server) SetupGate(c *fiber.Ctx) error {
		if !s.Store.IsSetupComplete() {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "setup_required"})
		}
		return c.Next()
}
