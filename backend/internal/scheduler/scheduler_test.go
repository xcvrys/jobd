package scheduler

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/xcvrys/jobd/backend/internal/config"
)

func TestStartStop(t *testing.T) {
	s := New(nil, nil, nil, nil, nil)
	s.Start()
	s.Stop()
}

func TestNextFireTime_ZeroWithNilStore(t *testing.T) {
	s := New(nil, nil, nil, nil, nil)
	s.Start()
	defer s.Stop()
	if !s.NextFireTime().IsZero() {
		t.Error("expected zero NextFireTime with nil store")
	}
}

func TestNextFireTime_NonZeroWithValidCron(t *testing.T) {
	store, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := store.Get()
	cfg.Schedule = config.ScheduleConfig{Cron: "0 */1 * * *"}
	if err := store.Update(cfg); err != nil {
		t.Fatal(err)
	}

	s := New(store, nil, nil, nil, nil)
	s.Start()
	defer s.Stop()

	if s.NextFireTime().IsZero() {
		t.Error("expected non-zero NextFireTime with valid cron spec")
	}
}

func TestResetTiming_ReturnsNonZero(t *testing.T) {
	store, err := config.Load(filepath.Join(t.TempDir(), "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	cfg := store.Get()
	cfg.Schedule = config.ScheduleConfig{Cron: "@hourly"}
	if err := store.Update(cfg); err != nil {
		t.Fatal(err)
	}

	s := New(store, nil, nil, nil, nil)
	s.Start()
	defer s.Stop()

	t2 := s.ResetTiming()
	if t2.IsZero() {
		t.Error("expected non-zero time from ResetTiming")
	}
}

func TestJitterDuration_InRange(t *testing.T) {
	for range 100 {
		d := jitterDuration(10)
		if d < 0 || d > 10*60*1e9 {
			t.Errorf("jitter %v out of [0, 10m] range", d)
		}
	}
}

func TestScheduledRunExitsOnStop(t *testing.T) {
	store, _ := config.Load(filepath.Join(t.TempDir(), "cfg.json"))
	sched := New(store, nil, nil, nil, nil)
	sched.stopCh = make(chan struct{})

	// Pre-set a 1-hour jitter so the sleep would block
	sched.mu.Lock()
	sched.nextJitter = time.Hour
	sched.mu.Unlock()

	done := make(chan struct{})
	go func() {
		defer close(done)
		sched.scheduledRun()
	}()

	// Close stopCh immediately
	close(sched.stopCh)

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("scheduledRun did not exit after Stop within 1 second")
	}
}
