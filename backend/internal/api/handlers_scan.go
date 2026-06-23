package api

import (
	"encoding/json"
	"time"

	"github.com/gofiber/fiber/v2"
	cron "github.com/robfig/cron/v3"
	"github.com/xcvrys/jobd/backend/internal/sse"
)

var cronParser = cron.NewParser(cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow | cron.Descriptor)

func (s *Server) Health(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
}

func (s *Server) ResetSchedule(c *fiber.Ctx) error {
		t := s.Sched.ResetTiming()
		if t.IsZero() {
			return c.Status(fiber.StatusServiceUnavailable).JSON(fiber.Map{"error": "scheduler not running"})
		}
		data, _ := json.Marshal(map[string]string{"at": t.UTC().Format(time.RFC3339)})
		s.Broker.Broadcast(sse.SSEMessage{EventType: "next_scan", Data: data})
		return c.JSON(fiber.Map{"next_scan": t.UTC().Format(time.RFC3339)})
}

func (s *Server) TriggerScan(c *fiber.Ctx) error {
		if s.Store.IsRunning() {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "scan already running"})
		}
		s.Sched.TriggerManual()
		return c.JSON(fiber.Map{"ok": true})
}

func (s *Server) StopScan(c *fiber.Ctx) error {
		if !s.Store.IsRunning() {
			return c.Status(fiber.StatusConflict).JSON(fiber.Map{"error": "no scan running"})
		}
		s.Sched.StopScan()
		return c.JSON(fiber.Map{"ok": true})
}
