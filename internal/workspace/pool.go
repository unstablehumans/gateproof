package workspace

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/storage"
)

type lease struct {
	mu                sync.Mutex
	snapshot          domain.Snapshot
	added             map[string][]byte
	current           *language.Workspace
	publish           func(*language.Workspace)
	charge            *storage.Charge
	transferred, done bool
}
type additionsKey struct{}

func WithAdditions(ctx context.Context, added map[string][]byte) context.Context {
	return context.WithValue(ctx, additionsKey{}, added)
}

func (m *Manager) Bind(b *storage.Budget) {
	m.budget = b
	m.leases = make(map[*language.Workspace]*lease)
}

func (m *Manager) cost(s domain.Snapshot, added map[string][]byte) int64 {
	size, err := m.budget.Estimate(0)
	if err != nil {
		return -1
	}
	if v, ok := s.View.(interface{ WorkspaceBytes() int64 }); ok {
		size = v.WorkspaceBytes()
		if size <= 0 || size > storage.Maximum {
			return -1
		}
	} else if s.View != nil {
		return -1
	}
	for _, files := range []map[string][]byte{s.Files, added} {
		for name, data := range files {
			n, err := m.budget.Estimate(int64(len(data)))
			if err != nil {
				return -1
			}
			dir, _ := m.budget.Estimate(0)
			size += n + int64(strings.Count(name, "/"))*dir
			if size > storage.Maximum {
				return -1
			}
		}
	}
	return size + storage.Growth
}

func (m *Manager) acquire(ctx context.Context, s domain.Snapshot) (*language.Workspace, error) {
	m.mu.Lock()
	if m.closing {
		m.mu.Unlock()
		return nil, storage.ErrLimit
	}
	m.creating.Add(1)
	m.acquiring++
	m.mu.Unlock()
	defer func() { m.mu.Lock(); m.acquiring--; m.mu.Unlock(); m.creating.Done() }()
	added, _ := ctx.Value(additionsKey{}).(map[string][]byte)
	charge, err := m.budget.Acquire(ctx, m.cost(s, added))
	if err != nil {
		return nil, err
	}
	g, err := m.allocateCharged(ctx, s.WalkIndependent, charge)
	if err != nil {
		if errors.Is(err, execution.ErrCleanup) {
			return nil, charge.Release(err)
		}
		return nil, errors.Join(m.budget.Fail(err), charge.Release(nil))
	}
	w, publish := language.ScopedWorkspace(g)
	m.mu.Lock()
	m.leases[w] = &lease{snapshot: s, added: added, current: g, publish: publish, charge: charge}
	m.mu.Unlock()
	if err = charge.Observe(g.Root()); err != nil {
		cleanup, cancel := execution.CleanupContext(ctx)
		defer cancel()
		return nil, errors.Join(err, m.Release(cleanup, w))
	}
	return w, nil
}

func (m *Manager) lookup(w *language.Workspace) *lease {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.leases[w]
}

func (m *Manager) Release(ctx context.Context, w *language.Workspace) error {
	l := m.lookup(w)
	if l == nil {
		return m.releasePhysical(ctx, w)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.done {
		return nil
	}
	if l.transferred {
		return execution.ErrCleanup
	}
	l.publish(nil)
	l.charge.FreezeRoots()
	err := m.releasePhysical(ctx, l.current)
	if err == nil {
		l.done = true
		m.mu.Lock()
		delete(m.leases, w)
		m.released[w] = struct{}{}
		m.mu.Unlock()
	}
	return l.charge.Release(err)
}

// Transfer suspends module access until the command generation has been
// removed and its exact recipe restored. No second slot is acquired.
func (m *Manager) Transfer(ctx context.Context, w *language.Workspace) (*language.Workspace, func(context.Context) error, error) {
	l := m.lookup(w)
	if l == nil {
		return nil, nil, ErrStorage
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.transferred || l.done {
		return nil, nil, ErrStorage
	}
	if err := Verify(ctx, l.current, l.snapshot, l.added); err != nil {
		return nil, nil, err
	}
	l.publish(nil)
	l.transferred = true
	g := l.current
	restore := func(cleanup context.Context) error {
		l.mu.Lock()
		defer l.mu.Unlock()
		if !l.transferred || l.current != g {
			return ErrStorage
		}
		l.transferred = false
		l.charge.FreezeRoots()
		if err := m.releasePhysical(cleanup, g); err != nil {
			return l.charge.Release(err)
		}
		if err := context.Cause(ctx); err != nil {
			return err
		}
		if err := l.charge.Observe(); err != nil {
			return err
		}
		fresh, err := m.allocateCharged(ctx, l.snapshot.WalkIndependent, l.charge)
		if err != nil {
			if errors.Is(err, execution.ErrCleanup) {
				return l.charge.Release(err)
			}
			return m.budget.Fail(err)
		}
		l.current = fresh
		for name, data := range l.added {
			if err = fresh.WriteFile(name, data, 0600); err != nil {
				return m.budget.Fail(err)
			}
		}
		if err = Verify(ctx, fresh, l.snapshot, l.added); err != nil {
			return err
		}
		if err = l.charge.Observe(fresh.Root()); err != nil {
			return err
		}
		l.publish(fresh)
		return nil
	}
	return g, restore, nil
}

func (m *Manager) Capacity(s domain.Snapshot) int {
	if m.budget == nil {
		return int(^uint(0) >> 1)
	}
	return m.budget.Capacity(m.cost(s, nil))
}

func (m *Manager) CommandCharge(w *language.Workspace) *storage.Charge {
	if m == nil {
		return nil
	}
	if l := m.lookup(w); l != nil {
		return l.charge
	}
	return nil
}

// ObserveCommand measures disjoint command roots while the supervisor owns
// the generation. The caller joins the sampler before starting disposal.
func (m *Manager) ObserveCommand(w *language.Workspace, scratch string, identity os.FileInfo) error {
	if m == nil || m.budget == nil {
		return nil
	}
	l := m.lookup(w)
	if l == nil {
		return storage.ErrLimit
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	m.mu.Lock()
	item := m.owned[l.current]
	m.mu.Unlock()
	return errors.Join(l.charge.ObserveCommand(item.path, item.identity, scratch, identity), m.budget.ObserveCaches())
}
