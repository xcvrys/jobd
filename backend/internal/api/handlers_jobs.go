package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/db"
	"github.com/xcvrys/jobd/backend/internal/sse"
)

// JobFilter holds query params for filtering, sorting, and paginating the jobs list.
type JobFilter struct {
	Title    string
	Company  string
	Status   string
	ScoreMin *float64
	ScoreMax *float64
	Sort     string
	Order    string
	Limit    int
	Offset   int
}

func listJobsFiltered(ctx context.Context, conn *sql.DB, f JobFilter) ([]db.Job, error) {
	valid := map[string]bool{
		"title": true, "company": true, "ai_score": true, "discovered_at": true,
	}
	if !valid[f.Sort] {
		f.Sort = "discovered_at"
	}
	order := "DESC"
	if strings.EqualFold(f.Order, "asc") {
		order = "ASC"
	}

	q := `SELECT hash, title, company, url, source, description, ai_score, ai_summary, status, discovered_at, updated_at
          FROM jobs WHERE 1=1`
	args := []any{}

	if f.Title != "" {
		q += ` AND LOWER(title) LIKE LOWER(?)`
		args = append(args, "%"+f.Title+"%")
	}
	if f.Company != "" {
		q += ` AND LOWER(company) LIKE LOWER(?)`
		args = append(args, "%"+f.Company+"%")
	}
	if f.Status != "" {
		q += ` AND status = ?`
		args = append(args, f.Status)
	}
	if f.ScoreMin != nil {
		q += ` AND ai_score >= ?`
		args = append(args, *f.ScoreMin)
	}
	if f.ScoreMax != nil {
		q += ` AND ai_score <= ?`
		args = append(args, *f.ScoreMax)
	}

	q += ` ORDER BY ` + f.Sort + ` ` + order

	if f.Limit > 0 {
		q += ` LIMIT ? OFFSET ?`
		args = append(args, f.Limit, f.Offset)
	}

	rows, err := conn.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []db.Job
	for rows.Next() {
		var j db.Job
		if err := rows.Scan(
			&j.Hash, &j.Title, &j.Company, &j.Url, &j.Source, &j.Description,
			&j.AiScore, &j.AiSummary, &j.Status, &j.DiscoveredAt, &j.UpdatedAt,
		); err != nil {
			return nil, err
		}
		jobs = append(jobs, j)
	}
	return jobs, rows.Err()
}

func (s *Server) GetJobs(c *fiber.Ctx) error {
	if s.Queries == nil || s.Conn == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "database not ready"})
	}

	f := JobFilter{
		Title:   c.Query("title"),
		Company: c.Query("company"),
		Status:  c.Query("status"),
		Sort:    c.Query("sort", "discovered_at"),
		Order:   c.Query("order", "desc"),
	}
	if v := c.Query("score_min"); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			f.ScoreMin = &n
		}
	}
	if v := c.Query("score_max"); v != "" {
		if n, err := strconv.ParseFloat(v, 64); err == nil {
			f.ScoreMax = &n
		}
	}

	f.Limit = 20
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 100 {
			f.Limit = n
		}
	}
	if v := c.Query("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n >= 0 {
			f.Offset = n
		}
	}

	jobs, err := listJobsFiltered(c.UserContext(), s.Conn, f)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch jobs"})
	}
	if jobs == nil {
		jobs = []db.Job{}
	}
	return c.JSON(jobs)
}

func (s *Server) GetJob(c *fiber.Ctx) error {
	if s.Queries == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "database not ready"})
	}
	hash := c.Params("hash")
	job, err := s.Queries.GetJob(c.UserContext(), hash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "job not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch job"})
	}
	return c.JSON(job)
}

var validJobStatuses = map[string]bool{
	"new": true, "to_apply": true, "applied": true,
	"interviewing": true, "rejected": true, "dismissed": true,
}

func (s *Server) PatchJobStatus(c *fiber.Ctx) error {
	if s.Queries == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "database not ready"})
	}
	hash := c.Params("hash")

	var body struct {
		Status string `json:"status"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid body"})
	}
	if !validJobStatuses[body.Status] {
		return c.Status(fiber.StatusUnprocessableEntity).JSON(fiber.Map{"error": "invalid status"})
	}

	if _, err := s.Queries.GetJob(c.UserContext(), hash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "job not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch job"})
	}

	if err := s.Queries.UpdateJobStatus(c.UserContext(), db.UpdateJobStatusParams{
		Status: body.Status,
		Hash:   hash,
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to update job"})
	}

	job, err := s.Queries.GetJob(c.UserContext(), hash)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch updated job"})
	}
	return c.JSON(job)
}

func (s *Server) DeleteJob(c *fiber.Ctx) error {
	if s.Queries == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "database not ready"})
	}
	hash := c.Params("hash")

	if _, err := s.Queries.GetJob(c.UserContext(), hash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "job not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch job"})
	}

	if err := s.Queries.DeleteJob(c.UserContext(), hash); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to delete job"})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (s *Server) ReanalyzeJob(c *fiber.Ctx) error {
	if s.Queries == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "database not ready"})
	}
	hash := c.Params("hash")
	job, err := s.Queries.GetJob(c.UserContext(), hash)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return c.Status(fiber.StatusNotFound).JSON(fiber.Map{"error": "job not found"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch job"})
	}
	if status, err := s.Queries.GetAIQueueStatus(c.UserContext(), hash); err == nil && status == "pending" {
		return c.JSON(fiber.Map{"ok": true, "warning": "job is already in the analysis queue"})
	}

	if err := s.Queries.UpdateJobAI(c.UserContext(), db.UpdateJobAIParams{
		AiScore:   0,
		AiSummary: "",
		Hash:      hash,
	}); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to reset job AI data"})
	}

	if err := s.Queries.EnqueueJob(c.UserContext(), hash); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to enqueue job"})
	}

	if s.Lgr != nil {
		s.Lgr.User("info", fmt.Sprintf("Added '%s @ %s' to AI queue", job.Title, job.Company))
	}
	if s.Broker != nil {
		data, _ := json.Marshal(map[string]any{"hash": hash, "ai_score": 0, "ai_summary": ""})
		s.Broker.Broadcast(sse.SSEMessage{EventType: "job_update", Data: data})
	}

	cfg := s.Store.Get()
	aiDisabled := !cfg.AIEnabled
	if s.AIWorker != nil {
		if !aiDisabled {
			s.AIWorker.Signal()
		}
		s.AIWorker.BroadcastQueueStatus()
	}
	if aiDisabled {
		return c.JSON(fiber.Map{"ok": true, "warning": "AI is currently disabled"})
	}
	return c.JSON(fiber.Map{"ok": true})
}

func (s *Server) ReanalyzeMissing(c *fiber.Ctx) error {
	if s.Queries == nil {
		return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "database not ready"})
	}
	result, err := s.Queries.EnqueueMissingJobs(c.UserContext())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to enqueue jobs"})
	}
	n, _ := result.RowsAffected()

	if s.Lgr != nil && n > 0 {
		s.Lgr.User("info", fmt.Sprintf("Added %d missing jobs to AI queue", n))
	} else if s.Lgr != nil {
		s.Lgr.User("info", "No missing jobs to add to AI queue")
	}

	cfg := s.Store.Get()
	aiDisabled := !cfg.AIEnabled
	if s.AIWorker != nil {
		if !aiDisabled {
			s.AIWorker.Signal()
		}
		s.AIWorker.BroadcastQueueStatus()
	}
	if aiDisabled {
		return c.JSON(fiber.Map{"enqueued": n, "warning": "AI is currently disabled"})
	}
	return c.JSON(fiber.Map{"enqueued": n})
}
