package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/xcvrys/jobd/backend/internal/sse"
)

func newTestLogger(t *testing.T, broker *sse.Broker) *Logger {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return New(broker, rdb, t.TempDir()+"/test.log")
}

func TestUser_PushesToRedis(t *testing.T) {
	lgr := newTestLogger(t, nil)

	lgr.User("ok", "scraper started")

	entries, err := lgr.rdb.LRange(context.Background(), RedisLogsKey, 0, -1).Result()
	if err != nil {
		t.Fatalf("LRange: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	var ev LogEvent
	if err := json.Unmarshal([]byte(entries[0]), &ev); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ev.Status != "ok" || ev.Message != "scraper started" {
		t.Errorf("unexpected entry: %+v", ev)
	}
}

func TestUser_TrimsAt1000(t *testing.T) {
	lgr := newTestLogger(t, nil)

	for i := range 1001 {
		lgr.User("ok", fmt.Sprintf("msg %d", i))
	}

	n, err := lgr.rdb.LLen(context.Background(), RedisLogsKey).Result()
	if err != nil {
		t.Fatalf("LLen: %v", err)
	}
	if n != maxEntries {
		t.Errorf("expected %d entries, got %d", maxEntries, n)
	}
}

func TestUser_BroadcastsToSSE(t *testing.T) {
	broker := sse.NewBroker()
	go broker.Run()

	ch := make(chan sse.SSEMessage, 1)
	broker.Register(ch)

	lgr := newTestLogger(t, broker)
	lgr.User("ok", "hello")

	msg := <-ch
	if msg.EventType != "log" {
		t.Errorf("expected event type 'log', got %q", msg.EventType)
	}
	var ev LogEvent
	if err := json.Unmarshal(msg.Data, &ev); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if ev.Status != "ok" || ev.Message != "hello" {
		t.Errorf("unexpected event: %+v", ev)
	}
}

func TestUser_EmptyMessageSkipped(t *testing.T) {
	lgr := newTestLogger(t, nil)
	lgr.User("ok", "")
	n, err := lgr.rdb.LLen(context.Background(), RedisLogsKey).Result()
	if err != nil {
		t.Fatalf("LLen: %v", err)
	}
	if n != 0 {
		t.Errorf("expected 0 entries for empty message, got %d", n)
	}
}
