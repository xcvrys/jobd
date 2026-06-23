package sse_test

import (
	"sync"
	"testing"
	"time"

	"github.com/xcvrys/jobd/backend/internal/sse"
)

func TestBrokerShutdown(t *testing.T) {
	b := sse.NewBroker()
	var wg sync.WaitGroup
	wg.Go(func() {
		b.Run()
	})
	b.Shutdown()
	done := make(chan struct{})
	go func() { wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run() did not return after Shutdown()")
	}
}

func TestBroadcastFansOutToAllClients(t *testing.T) {
	b := sse.NewBroker()
	go b.Run()

	ch1 := make(chan sse.SSEMessage, 1)
	ch2 := make(chan sse.SSEMessage, 1)
	b.Register(ch1)
	b.Register(ch2)
	time.Sleep(10 * time.Millisecond) // allow register to be processed

	b.Broadcast(sse.SSEMessage{EventType: "log", Data: []byte(`{"event":"test"}`)})

	for i, ch := range []chan sse.SSEMessage{ch1, ch2} {
		select {
		case msg := <-ch:
			if string(msg.Data) != `{"event":"test"}` {
				t.Errorf("ch%d: expected {\"event\":\"test\"}, got %s", i+1, msg.Data)
			}
		case <-time.After(100 * time.Millisecond):
			t.Errorf("ch%d: timed out waiting for broadcast", i+1)
		}
	}
}

func TestUnregisteredClientReceivesNothing(t *testing.T) {
	b := sse.NewBroker()
	go b.Run()

	ch := make(chan sse.SSEMessage, 1)
	b.Register(ch)
	time.Sleep(10 * time.Millisecond)
	b.Unregister(ch)
	time.Sleep(10 * time.Millisecond)

	b.Broadcast(sse.SSEMessage{EventType: "log", Data: []byte(`{"event":"test"}`)})

	select {
	case msg, ok := <-ch:
		if !ok {
			return // channel closed by Unregister — correct behavior
		}
		t.Errorf("expected no message after unregister, got %s", msg.Data)
	case <-time.After(50 * time.Millisecond):
		// pass: nothing received
	}
}
