package logger

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/xcvrys/jobd/backend/internal/sse"
	lumberjack "gopkg.in/lumberjack.v2"
)

const (
	RedisLogsKey = "jobd:logs"
	maxEntries   = 1000
)

type Logger struct {
	broker    *sse.Broker
	rdb       *redis.Client
	file      *log.Logger
	redisWarn sync.Once
}

func New(broker *sse.Broker, rdb *redis.Client, logPath string) *Logger {
	w := &lumberjack.Logger{
		Filename:   logPath,
		MaxSize:    10,
		MaxBackups: 3,
		MaxAge:     14,
		Compress:   true,
	}
	return &Logger{
		broker: broker,
		rdb:    rdb,
		file:   log.New(w, "", log.LstdFlags|log.Lshortfile),
	}
}

func (l *Logger) emitEvent(entry LogEvent) {
	data, _ := json.Marshal(entry)

	if l.rdb != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		pipe := l.rdb.Pipeline()
		pipe.LPush(ctx, RedisLogsKey, string(data))
		pipe.LTrim(ctx, RedisLogsKey, 0, maxEntries-1)
		if _, err := pipe.Exec(ctx); err != nil {
			l.redisWarn.Do(func() {
				l.broadcastWarn("Redis unavailable: logs will not be persisted or replayed for new connections")
			})
		}
	}

	if l.broker != nil {
		l.broker.Broadcast(sse.SSEMessage{EventType: "log", Data: data})
	}
}

func (l *Logger) User(status, message string) {
	if l == nil || message == "" {
		return
	}
	l.emitEvent(LogEvent{
		Time:    time.Now().UTC().Format(time.RFC3339),
		Status:  status,
		Message: message,
	})
}

func (l *Logger) UserWithJob(status, message, jobHash string) {
	if l == nil || message == "" {
		return
	}
	l.emitEvent(LogEvent{
		Time:    time.Now().UTC().Format(time.RFC3339),
		Status:  status,
		Message: message,
		JobHash: jobHash,
	})
}

func (l *Logger) broadcastWarn(message string) {
	if l.broker == nil {
		return
	}
	warn := LogEvent{
		Time:    time.Now().UTC().Format(time.RFC3339),
		Status:  "warn",
		Message: message,
	}
	data, _ := json.Marshal(warn)
	l.broker.Broadcast(sse.SSEMessage{EventType: "log", Data: data})
}

func (l *Logger) Debug(format string, args ...any) {
	if l == nil {
		return
	}
	l.file.Output(2, fmt.Sprintf(format, args...))
}
