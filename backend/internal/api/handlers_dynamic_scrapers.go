package api

import (
	"database/sql"
	"errors"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/db"
	"github.com/xcvrys/jobd/backend/internal/messages"
)

type createDynamicScraperRequest struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Script      string `json:"script"`
	FieldsJSON  string `json:"fields_json"`
	Engine      string `json:"engine"`
}

type updateDynamicScraperRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	Script      *string `json:"script"`
	FieldsJSON  *string `json:"fields_json"`
	Engine      *string `json:"engine"`
}

func (s *Server) ListDynamicScrapers(c *fiber.Ctx) error {
	dyns, err := s.Queries.ListDynamicScrapers(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to load dynamic scrapers"})
	}
	return c.JSON(dyns)
}

func (s *Server) GetDynamicScraper(c *fiber.Ctx) error {
	id := c.Params("id")
	dyn, err := s.Queries.GetDynamicScraper(c.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch dynamic scraper"})
	}
	return c.JSON(dyn)
}

func (s *Server) CreateDynamicScraper(c *fiber.Ctx) error {
	var req createDynamicScraperRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	if req.ID == "" || req.Name == "" || req.Script == "" || req.Engine == "" {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "id, name, engine, and script are required"})
	}

	if req.FieldsJSON == "" {
		req.FieldsJSON = "[]"
	}

	// Prevent overwriting existing scrapers on creation
	if _, err := s.Queries.GetDynamicScraper(c.Context(), req.ID); err == nil {
		return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "a script with this ID already exists"})
	}

	err := s.Queries.UpsertDynamicScraper(c.Context(), db.UpsertDynamicScraperParams{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Script:      req.Script,
		FieldsJson:  req.FieldsJSON,
		Engine:      req.Engine,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to create dynamic scraper"})
	}

	if s.Lgr != nil {
		s.Lgr.User("info", messages.DynamicScraperCreated(req.Name))
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{"status": "ok"})
}

func (s *Server) UpdateDynamicScraper(c *fiber.Ctx) error {
	id := c.Params("id")
	var req updateDynamicScraperRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}

	// First verify it exists and get current values
	existing, err := s.Queries.GetDynamicScraper(c.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch dynamic scraper"})
	}

	// Apply partial updates
	name := existing.Name
	if req.Name != nil {
		if *req.Name == "" {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "name cannot be empty"})
		}
		name = *req.Name
	}

	description := existing.Description
	if req.Description != nil {
		description = *req.Description
	}

	script := existing.Script
	if req.Script != nil {
		if *req.Script == "" {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "script cannot be empty"})
		}
		script = *req.Script
	}

	fieldsJson := existing.FieldsJson
	if req.FieldsJSON != nil {
		if *req.FieldsJSON == "" {
			fieldsJson = "[]"
		} else {
			fieldsJson = *req.FieldsJSON
		}
	}

	engine := existing.Engine
	if req.Engine != nil {
		if *req.Engine == "" {
			return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "engine cannot be empty"})
		}
		engine = *req.Engine
	}

	err = s.Queries.UpsertDynamicScraper(c.Context(), db.UpsertDynamicScraperParams{
		ID:          id,
		Name:        name,
		Description: description,
		Script:      script,
		FieldsJson:  fieldsJson,
		Engine:      engine,
	})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update dynamic scraper"})
	}

	if s.Lgr != nil {
		s.Lgr.User("info", messages.DynamicScraperUpdated(name))
	}

	return c.JSON(fiber.Map{"status": "ok"})
}

func (s *Server) DeleteDynamicScraper(c *fiber.Ctx) error {
	id := c.Params("id")
	err := s.Queries.DeleteDynamicScraper(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete dynamic scraper"})
	}

	if s.Store != nil {
		_ = s.Store.DeleteScraperConfig(id)
	}

	if s.Lgr != nil {
		s.Lgr.User("info", messages.DynamicScraperDeleted(id))
	}

	return c.JSON(fiber.Map{"status": "ok"})
}
