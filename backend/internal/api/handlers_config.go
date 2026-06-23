package api

import (
	"encoding/json"
	"errors"
	"maps"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/messages"
)

func (s *Server) GetConfig(c *fiber.Ctx) error {
		cfg := s.Store.Get()
		return c.JSON(fiber.Map{
			"config":       cfg,
			"scan_running": s.Store.IsRunning(),
		})
}

func (s *Server) UpdateConfig(c *fiber.Ctx) error {
		current := s.Store.Get()

		// Decode the incoming body as a raw field map so we can merge only
		// the provided fields over the current config (partial-update support).
		var patch map[string]json.RawMessage
		if err := json.Unmarshal(c.Body(), &patch); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
		}

		currentBytes, _ := json.Marshal(current)
		var base map[string]json.RawMessage
		_ = json.Unmarshal(currentBytes, &base)
		maps.Copy(base, patch)
		merged, _ := json.Marshal(base)

		var cfg config.AppConfig
		if err := json.Unmarshal(merged, &cfg); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
		}

		// Server-side protected fields — never overridable via this endpoint.
		cfg.SetupDone = true
		cfg.DBPath = current.DBPath
		cfg.Scrapers = current.Scrapers

		if cfg.AIEnabled && cfg.AIProvider != "ollama" && cfg.AIAPIKey == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "API key is required to enable AI"})
		}

		if errs := validateSchedule(cfg.Schedule); len(errs) > 0 {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
				"error":  "validation failed",
				"fields": errs,
			})
		}
		if err := s.Store.Update(cfg); err != nil {
			if errors.Is(err, config.ErrScanRunning) {
				return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
			}
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save config"})
		}
		
		if s.AIWorker != nil {
			s.AIWorker.Signal()
		}
		
		var isAiToggleOnly bool
		if len(patch) == 1 {
			_, ok := patch["ai_enabled"]
			isAiToggleOnly = ok
		}

		if isAiToggleOnly {
			if cfg.AIEnabled {
				s.Lgr.User("info", "AI module enabled")
			} else {
				s.Lgr.User("info", "AI module disabled")
			}
		} else {
			s.Lgr.User("info", messages.SettingsSaved)
		}

		if !current.AIEnabled && cfg.AIEnabled {
			if s.Sched != nil {
				s.Sched.TriggerManual()
			}
		}

		return c.JSON(fiber.Map{"config": s.Store.Get()})
}
