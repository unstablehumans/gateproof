package execution

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// CleanupWindow bounds how long a cleanup phase can delay the caller.
const CleanupWindow = 5 * time.Second

// ErrCleanupTimeout is distinct from an assessment or command deadline.
var ErrCleanupTimeout = fmt.Errorf("%w: cleanup deadline exceeded", ErrCleanup)

// CleanupContext deliberately ignores parent cancellation and expiry. Cleanup
// must still run after interruption, under a fresh deadline of its own.

// RemoveTree removes a directory tree even when a tool left read-only
// directories behind, the way the Go module cache does: write permission is
// restored bottom-up and removal retries once. It is cleanup infrastructure,
// not a general-purpose file helper.
func RemoveTree(root string) error {
	err := os.RemoveAll(root)
	if err == nil || errors.Is(err, os.ErrNotExist) {
		return nil
	}
	paths := []string{}
	walkErr := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			paths = append(paths, path)
		}
		return nil
	})
	if walkErr != nil {
		return walkErr
	}
	for i := len(paths) - 1; i >= 0; i-- {
		info, infoErr := os.Lstat(paths[i])
		if infoErr != nil {
			if errors.Is(infoErr, os.ErrNotExist) {
				continue
			}
			return infoErr
		}
		if info.IsDir() && info.Mode().Perm()&0o200 == 0 {
			if err := os.Chmod(paths[i], info.Mode().Perm()|0o200); err != nil {
				return err
			}
		}
	}
	return os.RemoveAll(root)
}
func CleanupContext(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(parent), CleanupWindow)
}

// Cleanup represents a single operation that may be waiting in the OS.
// Multiple waiters can observe its result without retrying a live removal.
type Cleanup struct {
	done chan struct{}
	err  error
}

func StartCleanup(fn func() error) *Cleanup {
	job := &Cleanup{done: make(chan struct{})}
	go func() {
		defer close(job.done)
		job.err = fn()
		if job.err != nil && !errors.Is(job.err, ErrCleanup) {
			job.err = fmt.Errorf("%w: %w", ErrCleanup, job.err)
		}
	}()
	return job
}

// Wait honors the cleanup deadline. Ordinary cancellation cannot skip
// removal. A blocked filesystem call may finish after the caller returns.
func (job *Cleanup) Wait(ctx context.Context) error {
	limit := CleanupWindow
	if deadline, ok := ctx.Deadline(); ok {
		limit = min(limit, time.Until(deadline))
	}
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-job.done:
		return job.err
	case <-timer.C:
		return ErrCleanupTimeout
	}
}
