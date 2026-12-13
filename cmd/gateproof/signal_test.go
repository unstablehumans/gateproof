package main

import (
	"context"
	"errors"
	"syscall"
	"testing"
	"time"
)

// TestForwardSignalsCancelsOnInterrupt delivers a real SIGINT to the test
// process while the handler is registered: the process must survive, the
// context must carry the interrupt cause, and later signals must be
// drained without panicking.
func TestForwardSignalsCancelsOnInterrupt(t *testing.T) {
	ctx, cancel := context.WithCancelCause(context.Background())
	defer cancel(nil)
	stop := forwardSignals(cancel)
	defer stop()

	if err := syscall.Kill(syscall.Getpid(), syscall.SIGINT); err != nil {
		t.Fatalf("send SIGINT: %v", err)
	}
	deadline := time.Now().Add(2 * time.Second)
	for context.Cause(ctx) == nil && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if !errors.Is(context.Cause(ctx), errInterrupted) {
		t.Fatalf("cause = %v, want %v", context.Cause(ctx), errInterrupted)
	}

	// Draining: two more signals must not panic or change the cause.
	cause := context.Cause(ctx)
	for range 2 {
		if err := syscall.Kill(syscall.Getpid(), syscall.SIGINT); err != nil {
			t.Fatalf("send SIGINT: %v", err)
		}
	}
	time.Sleep(50 * time.Millisecond)
	if context.Cause(ctx) != cause {
		t.Errorf("cause changed after repeated signals: %v", context.Cause(ctx))
	}
}
