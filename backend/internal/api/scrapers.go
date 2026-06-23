package api

import (
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/messages"
	"github.com/xcvrys/jobd/backend/internal/scraper"
)

type scraperMeta struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Fields      []scraper.Field `json:"fields"`
	Values      map[string]any  `json:"values"`
}

func (s *Server) GetScrapersMeta(c *fiber.Ctx) error {
	out := []scraperMeta{}
	var allScrapers []scraper.Scraper

	if s.Queries != nil {
		if dyns, err := s.Queries.ListDynamicScrapers(c.Context()); err == nil {
			for _, d := range dyns {
				allScrapers = append(allScrapers, scraper.NewDynamicScraper(d.ID, d.Name, d.Description, d.Engine, d.Script, d.FieldsJson))
			}
		}
	}

	for _, scr := range allScrapers {
		vals := s.Store.ScraperConfig(scr.ID())
		if _, ok := vals["enabled"]; !ok {
			vals["enabled"] = false
		}
		out = append(out, scraperMeta{
			ID:          scr.ID(),
			Name:        scr.Name(),
			Description: scr.Description(),
			Fields:      scr.Fields(),
			Values:      vals,
		})
	}
	return c.JSON(out)
}

func (s *Server) UpdateScraperConfig(c *fiber.Ctx) error {
	id := c.Params("id")
	dyn, err := s.Queries.GetDynamicScraper(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "unknown scraper"})
	}
	scr := scraper.NewDynamicScraper(dyn.ID, dyn.Name, dyn.Description, dyn.Engine, dyn.Script, dyn.FieldsJson)

	var raw map[string]any
	if err := c.BodyParser(&raw); err != nil {
		s.Lgr.Debug("BodyParser error: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	s.Lgr.Debug("UpdateScraperConfig received raw payload: %v", raw)

	clean, errs := scraper.Coerce(scr, raw)
	if len(errs) > 0 {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{
			"error":  "validation failed",
			"fields": errs,
		})
	}

	if err := s.Store.SetScraperConfig(id, clean); err != nil {
		if errors.Is(err, config.ErrScanRunning) {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": err.Error()})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to save"})
	}
	s.Lgr.User("info", messages.SettingsSaved)
	return c.JSON(fiber.Map{"values": clean})
}
