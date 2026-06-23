package api

import (
	"encoding/json"

	"github.com/gofiber/fiber/v2"
	"github.com/xcvrys/jobd/backend/internal/logger"
)

func (s *Server) GetLogs(c *fiber.Ctx) error {
		if s.Rdb == nil {
			return c.JSON([]logger.LogEvent{})
		}
		offset := c.QueryInt("offset", 0)
		limit := min(c.QueryInt("limit", 80), 80)
		if offset < 0 {
			offset = 0
		}

		entries, err := s.Rdb.LRange(c.UserContext(), logger.RedisLogsKey, int64(offset), int64(offset+limit-1)).Result()
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to fetch logs"})
		}

		for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
			entries[i], entries[j] = entries[j], entries[i]
		}

		result := make([]logger.LogEvent, 0, len(entries))
		for _, e := range entries {
			var ev logger.LogEvent
			if err := json.Unmarshal([]byte(e), &ev); err == nil {
				result = append(result, ev)
			}
		}
		return c.JSON(result)
}

func (s *Server) FlushLogs(c *fiber.Ctx) error {
		if s.Rdb == nil {
			return c.JSON(fiber.Map{"ok": true})
		}
		if err := s.Rdb.Del(c.UserContext(), logger.RedisLogsKey).Err(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "failed to flush logs"})
		}
		return c.JSON(fiber.Map{"ok": true})
}
