package api

import (
	"strconv"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/db"
)

type scrapeResponse struct {
	ID         int64   `json:"id"`
	TriggerID  string  `json:"trigger_id"`
	ScraperID  string  `json:"scraper_id"`
	StartedAt  string  `json:"started_at"`
	FinishedAt *string `json:"finished_at"`
	JobsFound  int64   `json:"jobs_found"`
	JobsNew    int64   `json:"jobs_new"`
	Status     string  `json:"status"`
	Error      *string `json:"error"`
}

func toScrapeResponse(s db.Scrape) scrapeResponse {
	r := scrapeResponse{
		ID:        s.ID,
		TriggerID: s.TriggerID,
		ScraperID: s.ScraperID,
		StartedAt: s.StartedAt.UTC().Format(time.RFC3339),
		JobsFound: s.JobsFound,
		JobsNew:   s.JobsNew,
		Status:    s.Status,
	}
	if s.FinishedAt.Valid {
		t := s.FinishedAt.Time.UTC().Format(time.RFC3339)
		r.FinishedAt = &t
	}
	if s.Error.Valid {
		r.Error = &s.Error.String
	}
	return r
}

func (s *Server) GetScrapes(c *fiber.Ctx) error {
		if s.Queries == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "database not ready"})
		}

		limit := 20
		if v := c.Query("limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
				limit = n
			}
		}
		offset := 0
		if v := c.Query("offset"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				offset = n
			}
		}

		total, err := s.Queries.CountScrapes(c.UserContext())
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to count scrapes"})
		}

		scrapes, err := s.Queries.ListScrapes(c.UserContext(), db.ListScrapesParams{
			Limit:  int64(limit),
			Offset: int64(offset),
		})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch scrapes"})
		}

		result := make([]scrapeResponse, len(scrapes))
		for i, s := range scrapes {
			result[i] = toScrapeResponse(s)
		}

		return c.JSON(fiber.Map{
			"data":   result,
			"total":  total,
			"limit":  limit,
			"offset": offset,
		})
}

func (s *Server) GetScrapeJobs(c *fiber.Ctx) error {
		if s.Queries == nil {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "database not ready"})
		}
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid scrape id"})
		}
		limit := 20
		if v := c.Query("limit"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
				limit = n
			}
		}
		offset := 0
		if v := c.Query("offset"); v != "" {
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				offset = n
			}
		}
		jobs, err := s.Queries.ListJobsByScrape(c.UserContext(), db.ListJobsByScrapeParams{
			ScrapeID: id,
			Limit:    int64(limit),
			Offset:   int64(offset),
		})
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch jobs"})
		}
		if jobs == nil {
			jobs = []db.Job{}
		}
		return c.JSON(jobs)
}
