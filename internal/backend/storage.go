package backend

import (
	"context"
	"errors"
	"log/slog"
	"os"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/execution/lease"
	"github.com/unstablehumans/gateproof/internal/source"
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/usage"
)

// launchStorage acquires the parent before opening the source. It is
// request-owned until admission moves it to the queue under Server.mu.
type launchStorage struct {
	scope            *usage.Scope
	recoverOnRestart bool
	dir              string
	identity         os.FileInfo
	snapshot         domain.Snapshot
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
	_, err := l.finish(nil)
	return err
}

// finish reconciles only after all inherited runner and guard leases drain.
// A late filesystem operation cannot change the published terminal result.
func (l *launchStorage) finish(b *storage.Budget) (error, error) {
	if l == nil {
		return nil, nil
	}
	if l.scope != nil {
		l.scope.Boundary()
		defer l.scope.Stop()
	}
	if l.recoverOnRestart {
		return nil, errors.Join(execution.ErrCleanupTimeout, source.AbandonOwner(l.snapshot))
	}
	ctx, cancel := execution.CleanupContext(context.Background())
	defer cancel()
	resource := make(chan error, 1)
	err := execution.StartCleanup(func() error {
		leaseCtx, stop := context.WithTimeout(context.Background(), 2*execution.CleanupWindow)
		defer stop()
		lease, err := lease.Wait(leaseCtx, l.dir)
		if errors.Is(err, os.ErrNotExist) {
			return l.snapshot.Close()
		}
		if err != nil {
			return errors.Join(err, source.AbandonOwner(l.snapshot))
		}
		defer func() { _ = lease.Close() }()
		info, err := lease.Stat()
		if err != nil || !os.SameFile(info, l.identity) {
			return errors.Join(execution.ErrCleanup, source.AbandonOwner(l.snapshot))
		}
		if b != nil {
			resource <- b.Reconcile(l.dir)
		}
		return errors.Join(l.snapshot.Close(), removeParent(l.dir, l.identity))
	}).Wait(ctx)
	select {
	case e := <-resource:
		return e, err
	default:
		return nil, err
	}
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
