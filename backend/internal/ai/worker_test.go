package ai

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xcvrys/jobd/backend/internal/config"
	"github.com/xcvrys/jobd/backend/internal/logger"
)

func TestWorkerSignalWakesLoop(t *testing.T) {
	w := &Worker{
		signal: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}
	woken := make(chan struct{}, 1)
	w.wg.Go(func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-w.signal:
				woken <- struct{}{}
				return
			case <-ticker.C:
			case <-w.stopCh:
				return
			}
		}
	})
	w.Signal()
	select {
	case <-woken:
	case <-time.After(time.Second):
		t.Fatal("worker did not wake on Signal() within 1s")
	}
	close(w.stopCh)
	w.wg.Wait()
}

func TestWorkerSignalDropsWhenFull(t *testing.T) {
	w := &Worker{
		signal: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}
	w.Signal()
	w.Signal() // second call must not block
	if len(w.signal) != 1 {
		t.Errorf("signal channel len = %d, want 1", len(w.signal))
	}
}

func TestWorkerStopIsGraceful(t *testing.T) {
	w := &Worker{
		signal: make(chan struct{}, 1),
		stopCh: make(chan struct{}),
	}
	w.wg.Go(func() {
		<-w.stopCh
	})
	done := make(chan struct{})
	go func() {
		w.Stop()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Stop() did not return within 1s")
	}
}

func TestDrainSkipsWhenAIDisabled(t *testing.T) {
	dir := t.TempDir()
	store, _ := config.Load(filepath.Join(dir, "cfg.json"))
	cfg := store.Get()
	cfg.SetupDone = true
	cfg.AIEnabled = false
	_ = store.Update(cfg)

	w := New(store, nil, logger.New(nil, nil, ""), nil)
	// drain must return without panicking; db is nil so any DB call would panic
	w.drain()
}

func TestDrainSkipsWhenPromptEmpty(t *testing.T) {
	dir := t.TempDir()
	store, _ := config.Load(filepath.Join(dir, "cfg.json"))
	cfg := store.Get()
	cfg.SetupDone = true
	cfg.AIEnabled = true
	cfg.AIPrompt = ""
	_ = store.Update(cfg)

	logged := &strings.Builder{}
	// Use a no-op logger — just verify no panic
	w := New(store, nil, logger.New(nil, nil, ""), nil)
	_ = logged
	w.drain()
}
