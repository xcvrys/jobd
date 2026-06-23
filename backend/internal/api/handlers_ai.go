package api

import (
	"context"

	"github.com/gofiber/fiber/v2"
)

type AIQueueStatusResponse struct {
	Pending int64 `json:"pending"`
	Errors  int64 `json:"errors"`
	Missing int64 `json:"missing"`
}

// GetAIQueueStatus returns the current status of the AI queue
func (s *Server) GetAIQueueStatus(c *fiber.Ctx) error {
	ctx := context.Background()

	pending, err := s.Queries.CountPendingAIJobs(ctx)
	if err != nil {
		s.Lgr.Debug("Failed to count pending AI jobs: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to count pending AI jobs"})
	}

	errorsCount, err := s.Queries.CountErrorAIJobs(ctx)
	if err != nil {
		s.Lgr.Debug("Failed to count error AI jobs: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to count error AI jobs"})
	}

	missing, err := s.Queries.CountMissingAIJobs(ctx)
	if err != nil {
		s.Lgr.Debug("Failed to count missing AI jobs: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to count missing AI jobs"})
	}

	return c.JSON(AIQueueStatusResponse{
		Pending: pending,
		Errors:  errorsCount,
		Missing: missing,
	})
}

// RetryErrorJobs resets jobs with 'error' status back to 'pending'
func (s *Server) RetryErrorJobs(c *fiber.Ctx) error {
	ctx := context.Background()

	if err := s.Queries.ResetErrorAIJobs(ctx); err != nil {
		s.Lgr.Debug("Failed to reset error AI jobs: %v", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "Failed to reset error AI jobs"})
	}

	if s.AIWorker != nil {
		s.AIWorker.Signal()
		s.AIWorker.BroadcastQueueStatus()
	}

	return c.JSON(fiber.Map{"success": true})
}
