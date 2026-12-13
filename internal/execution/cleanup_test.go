package execution

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCleanupOutlivesWaitAndPreservesResult(t *testing.T) {
	unblock := make(chan struct{})
	failure := errors.New("filesystem failure")
	job := StartCleanup(func() error { <-unblock; return failure })
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	err := job.Wait(ctx)
	close(unblock)
	if !errors.Is(err, ErrCleanupTimeout) || !errors.Is(err, ErrCleanup) {
		t.Fatalf("deadline: %v", err)
	}
	if err := job.Wait(t.Context()); !errors.Is(err, failure) || !errors.Is(err, ErrCleanup) {
		t.Fatalf("late result: %v", err)
	}
}

func TestCleanupIgnoresParentCancellation(t *testing.T) {
	parent, cancel := context.WithCancel(t.Context())
	cancel()
	ctx, stop := CleanupContext(parent)
	defer stop()
	deadline, ok := ctx.Deadline()
	if !ok || ctx.Err() != nil || time.Until(deadline) > CleanupWindow {
		t.Fatalf("invalid cleanup context %v", ctx.Err())
	}
	if err := StartCleanup(func() error { return nil }).Wait(ctx); err != nil {
		t.Fatal(err)
	}
}
