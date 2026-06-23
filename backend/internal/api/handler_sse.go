package api

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/valyala/fasthttp"
	"github.com/xcvrys/jobd/backend/internal/logger"
	"github.com/xcvrys/jobd/backend/internal/sse"
)

func (s *Server) SSEHandler(c *fiber.Ctx) error {
	c.Set("Content-Type", "text/event-stream")
	c.Set("Cache-Control", "no-cache")
	c.Set("Connection", "keep-alive")
	c.Set("Transfer-Encoding", "chunked")

	clientCh := make(chan sse.SSEMessage, 10)
	s.Broker.Register(clientCh)

	var replayEntries []string
	if s.Rdb != nil {
		replayCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		entries, _ := s.Rdb.LRange(replayCtx, logger.RedisLogsKey, 0, 79).Result()
		cancel()
		replayEntries = make([]string, len(entries))
		for i, j := 0, len(entries)-1; i <= j; i, j = i+1, j-1 {
			replayEntries[i], replayEntries[j] = entries[j], entries[i]
		}
	}

	var nextScanData []byte
	if t := s.Sched.NextFireTime(); !t.IsZero() {
		nextScanData, _ = json.Marshal(map[string]string{"at": t.UTC().Format(time.RFC3339)})
	}

	var pending, errorsCount, missing int64
	if s.Queries != nil {
		pending, _ = s.Queries.CountPendingAIJobs(context.Background())
		errorsCount, _ = s.Queries.CountErrorAIJobs(context.Background())
		missing, _ = s.Queries.CountMissingAIJobs(context.Background())
	}

	var currentState string
	if s.Store != nil && s.Store.IsRunning() {
		currentState = `{"state":"running"}`
	} else {
		currentState = `{"state":"idle"}`
	}

	c.Context().SetBodyStreamWriter(fasthttp.StreamWriter(func(w *bufio.Writer) {
		defer s.Broker.Unregister(clientCh)

		fmt.Fprintf(w, "event: state\ndata: %s\n\n", currentState)
		if err := w.Flush(); err != nil {
			return
		}
		if len(replayEntries) > 0 {
			fmt.Fprintf(w, "event: log_replay\ndata: [%s]\n\n", strings.Join(replayEntries, ","))
			if err := w.Flush(); err != nil {
				return
			}
		}
		if nextScanData != nil {
			fmt.Fprintf(w, "event: next_scan\ndata: %s\n\n", nextScanData)
			if err := w.Flush(); err != nil {
				return
			}
		}
		if s.Queries != nil {
			active := int64(0)
			if s.AIWorker != nil {
				active = int64(s.AIWorker.ActiveJobs())
			}
			data, _ := json.Marshal(map[string]int64{
				"pending": pending,
				"errors":  errorsCount,
				"missing": missing,
				"active":  active,
			})
			fmt.Fprintf(w, "event: ai_queue_status\ndata: %s\n\n", data)
			if err := w.Flush(); err != nil {
				return
			}
		}
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case msg, ok := <-clientCh:
				if !ok {
					return
				}
				fmt.Fprintf(w, "event: %s\ndata: %s\n\n", msg.EventType, msg.Data)
				if err := w.Flush(); err != nil {
					return
				}
			case <-ticker.C:
				fmt.Fprintf(w, "event: ping\ndata: {}\n\n")
				if err := w.Flush(); err != nil {
					return
				}
			}
		}
	}))
	return nil
}
