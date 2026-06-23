package scheduler_test

import (
	"testing"

	"github.com/xcvrys/jobd/backend/internal/ai"
	"github.com/xcvrys/jobd/backend/internal/scheduler"
)

func TestNewAcceptsAIWorker(t *testing.T) {
	// Verify the constructor accepts a nil *ai.Worker without panicking.
	s := scheduler.New(nil, nil, nil, nil, nil)
	if s == nil {
		t.Fatal("New returned nil")
	}
	_ = s
}

func TestNewAcceptsRealAIWorker(t *testing.T) {
	w := ai.New(nil, nil, nil, nil)
	s := scheduler.New(nil, nil, nil, nil, w)
	if s == nil {
		t.Fatal("New returned nil")
	}
}
