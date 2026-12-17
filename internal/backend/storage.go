package backend

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
)

// launchStorage acquires the parent before opening the source. It is
// request-owned until admission moves it to the queue under Server.mu.
type launchStorage struct {
	dir      string
	identity os.FileInfo
	snapshot domain.Snapshot
}

func newLaunchStorage(root string) (*launchStorage, error) {
	dir, err := os.MkdirTemp(root, "job-")
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, errors.Join(err, execution.ErrCleanup)
	}
	return &launchStorage{dir: dir, identity: info}, nil
}

// LeaseMatches authorizes the runner's inherited directory lease against
// the parent allocated before capture.
func (j Job) LeaseMatches(lease *os.File) bool {
	info, err := lease.Stat()
	return err == nil && j.storage != nil && os.SameFile(info, j.storage.identity)
}

// Parent is the trusted launch directory. It is never supplied by a client.
func (j Job) Parent() string {
	if j.storage == nil {
		return ""
	}
	return j.storage.dir
}

func (l *launchStorage) close() error {
	if l == nil {
		return nil
	}
	ctx, cancel := execution.CleanupContext(context.Background())
	defer cancel()
	return execution.StartCleanup(func() error {
		return errors.Join(l.snapshot.Close(), removeParent(l.dir, l.identity))
	}).Wait(ctx)
}

func removeParent(dir string, identity os.FileInfo) error {
	info, err := os.Lstat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.IsDir() || identity == nil || !os.SameFile(info, identity) {
		return execution.ErrCleanup
	}
	return execution.RemoveTree(dir)
}

var cleanupUnavailable = &failure{503, "SERVICE_UNAVAILABLE", object{"field": "source", "reason": "CLEANUP_FAILED"}}

func cleanupFailure() *failure {
	slog.Error("assessment storage cleanup failed")
	return cleanupUnavailable
}
