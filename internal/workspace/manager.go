// Package workspace materializes private copies of captured project files.
package workspace

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/storage"
)

type allocation struct {
	path     string
	identity os.FileInfo
	pending  *execution.Cleanup
}

// Manager owns all workspaces it issues.
type Manager struct {
	parentCharge   *storage.Charge
	budget         *storage.Budget
	leases         map[*language.Workspace]*lease
	closing        bool
	creating       sync.WaitGroup
	acquiring      int
	mu             sync.Mutex
	parent         string
	parentIdentity os.FileInfo
	privateParent  os.FileInfo
	remove         func(string, os.FileInfo) error
	owned          map[*language.Workspace]allocation
	released       map[*language.Workspace]struct{}
}

// New creates a manager with workspace directories beneath parent. source may
// be empty for a remote project; otherwise parent must not overlap it.
func New(parent, source string) (*Manager, error) {
	if parent == "" {
		return nil, errors.New("workspace: empty parent")
	}
	absParent, err := filepath.Abs(parent)
	if err != nil {
		return nil, fmt.Errorf("workspace: resolve parent: %w", err)
	}
	if source != "" && checkStorage(source, absParent, true) != nil {
		return nil, ErrStorage
	}
	if err := os.MkdirAll(absParent, 0o700); err != nil {
		return nil, fmt.Errorf("workspace: create parent: %w", err)
	}
	resolvedParent, err := filepath.EvalSymlinks(absParent)
	if err != nil {
		return nil, fmt.Errorf("workspace: resolve parent: %w", err)
	}
	identity, err := os.Lstat(resolvedParent)
	if err != nil {
		return nil, fmt.Errorf("workspace: inspect parent: %w", err)
	}
	return &Manager{parent: resolvedParent, parentIdentity: identity, remove: removeAllocation, owned: map[*language.Workspace]allocation{}, released: map[*language.Workspace]struct{}{}}, nil
}

// NewAssessment creates a private parent shared by the working copies and
// command scratch directories of a single run. Close removes this parent.
func NewAssessment(parent, source string) (*Manager, string, error) {
	return NewBoundAssessment(parent, source, nil)
}

// NewBoundAssessment reserves parent metadata before creating the private run directory.
func NewBoundAssessment(parent, source string, b *storage.Budget) (*Manager, string, error) {
	// The parent may also hold the checkout. The randomly issued child
	// must be independent, and we must reject descendants before creation.
	if source != "" && CheckTempParent(source, parent) != nil {
		return nil, "", ErrStorage
	}
	m, err := New(parent, "")
	if err != nil {
		return nil, "", err
	}
	if err = b.Check(m.parent); err != nil {
		return nil, "", err
	}
	charge := b.NewCharge()
	if err = charge.Entry(0); err != nil {
		return nil, "", errors.Join(err, charge.Release(nil))
	}
	root, err := os.MkdirTemp(m.parent, "assessment-")
	if err != nil {
		return nil, "", errors.Join(b.Fail(err), charge.Release(nil))
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, "", errors.Join(err, charge.Release(execution.StartCleanup(func() error { return os.Remove(root) }).Wait(context.Background())))
	}
	m.parent, m.parentIdentity, m.privateParent = root, info, info
	m.parentCharge = charge
	if err = charge.Materialize(info); err != nil {
		return nil, "", errors.Join(err, m.Close())
	}
	if b != nil {
		m.Bind(b)
	}
	return m, root, nil
}

// ParentIdentity returns the pinned identity of the private assessment root.
func (m *Manager) ParentIdentity() os.FileInfo { return m.privateParent }

type fileWalk func(context.Context, func(string, int64, io.Reader) error) error

// Allocate creates an independent workspace from a borrowed capture.
func (m *Manager) Allocate(ctx context.Context, snapshot domain.Snapshot) (*language.Workspace, error) {
	if m.budget != nil {
		return m.acquire(ctx, snapshot)
	}
	return m.allocate(ctx, snapshot.WalkIndependent)
}

// Create creates an independent workspace from an in-memory fixture.
func (m *Manager) Create(ctx context.Context, files map[string][]byte) (*language.Workspace, error) {
	return m.Allocate(ctx, domain.Snapshot{Files: files})
}

func (m *Manager) allocate(ctx context.Context, walk fileWalk) (*language.Workspace, error) {
	return m.allocateCharged(ctx, walk, nil)
}
func (m *Manager) allocateCharged(ctx context.Context, walk fileWalk, charge *storage.Charge) (*language.Workspace, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	parent, err := os.OpenRoot(m.parent)
	if err != nil {
		return nil, err
	}
	base := "workspace-" + rand.Text()
	register := charge.BeginDirectory()
	identity, err := createDirectory(parent, base, m.parentIdentity)
	register(filepath.Join(m.parent, base), identity)
	closeErr := parent.Close()
	dir := filepath.Join(m.parent, base)
	if err != nil {
		return nil, errors.Join(err, closeErr)
	}
	verified := func() bool {
		return hasIdentity(m.parent, m.parentIdentity) && hasIdentity(dir, identity)
	}
	w, err := language.OpenWorkspace(dir)
	if err != nil || closeErr != nil || !verified() {
		charge.FreezeRoots()
		cleanup, cancel := execution.CleanupContext(ctx)
		defer cancel()
		return nil, errors.Join(err, closeErr, ErrStorage, execution.StartCleanup(func() error { return m.remove(dir, identity) }).Wait(cleanup))
	}
	m.mu.Lock()
	m.owned[w] = allocation{path: dir, identity: identity}
	m.mu.Unlock()
	rollback := func(err error) (*language.Workspace, error) {
		charge.FreezeRoots()
		cleanup, cancel := execution.CleanupContext(ctx)
		defer cancel()
		return nil, errors.Join(err, m.Release(cleanup, w))
	}
	root, err := w.OpenRoot()
	if err != nil {
		return rollback(err)
	}
	opened, err := root.Stat(".")
	if err == nil && os.SameFile(identity, opened) {
		err = populate(ctx, root, walk)
	} else {
		err = errors.Join(err, ErrStorage)
	}
	if closeErr := root.Close(); closeErr != nil {
		err = errors.Join(err, execution.ErrCleanup, closeErr)
	}
	if !verified() {
		err = errors.Join(err, ErrStorage)
	}
	if err != nil {
		return rollback(err)
	}
	return w, nil
}

func createDirectory(parent *os.Root, base string, parentIdentity os.FileInfo) (os.FileInfo, error) {
	opened, err := parent.Stat(".")
	if err != nil || !os.SameFile(parentIdentity, opened) {
		return nil, errors.Join(err, ErrStorage)
	}
	if err := parent.Mkdir(base, 0o700); err != nil {
		return nil, fmt.Errorf("workspace: allocate: %w", err)
	}
	identity, err := parent.Lstat(base)
	if err != nil || !identity.IsDir() {
		return nil, cleanupFailure(errors.Join(err, ErrStorage), base)
	}
	return identity, nil
}

func hasIdentity(path string, identity os.FileInfo) bool {
	current, err := os.Lstat(path)
	return err == nil && current.IsDir() && os.SameFile(identity, current)
}

func populate(ctx context.Context, root *os.Root, walk fileWalk) error {
	var dirs sync.Map
	buffers := sync.Pool{New: func() any { return new([chunkSize]byte) }}
	err := walk(ctx, func(name string, size int64, input io.Reader) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !domain.ValidPath(name) || name == "." || size < 0 {
			return fmt.Errorf("workspace: invalid file entry %q", name)
		}
		parent := filepath.ToSlash(filepath.Dir(filepath.FromSlash(name)))
		if _, exists := dirs.Load(parent); parent != "." && !exists {
			if err := root.MkdirAll(parent, 0o700); err != nil {
				return fmt.Errorf("workspace: create directory %q: %w", parent, err)
			}
			dirs.Store(parent, true)
		}
		file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return fmt.Errorf("workspace: create file %q: %w", name, err)
		}
		buf := buffers.Get().(*[chunkSize]byte)
		copyErr := copyInput(ctx, file, input, size, buf[:])
		buffers.Put(buf)
		if err := errors.Join(copyErr, file.Close()); err != nil {
			return fmt.Errorf("workspace: write file %q: %w", name, err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return ctx.Err()
}

// Release honors a supplied cleanup deadline even when the assessment was
// cancelled. A later Release or Close joins any removal still in progress.
func (m *Manager) releasePhysical(ctx context.Context, w *language.Workspace) error {
	m.mu.Lock()
	item, ok := m.owned[w]
	if !ok {
		_, released := m.released[w]
		m.mu.Unlock()
		if released {
			return nil
		}
		return errors.New("workspace: foreign handle")
	}
	if item.pending == nil {
		item.pending = execution.StartCleanup(func() error {
			err := m.remove(item.path, item.identity)
			m.mu.Lock()
			defer m.mu.Unlock()
			if err == nil {
				delete(m.owned, w)
				m.released[w] = struct{}{}
			} else {
				m.owned[w] = allocation{path: item.path, identity: item.identity}
			}
			return err
		})
		m.owned[w] = item
	}
	m.mu.Unlock()
	return item.pending.Wait(ctx)
}

// Close gives all outstanding removals and the private parent one deadline.
func (m *Manager) Close() error {
	ctx, cancel := execution.CleanupContext(context.Background())
	defer cancel()
	return m.closeContext(ctx)
}

func (m *Manager) closeContext(ctx context.Context) error {
	m.mu.Lock()
	m.closing = true
	if m.acquiring > 0 {
		m.budget.Close()
	}
	m.mu.Unlock()
	if err := execution.StartCleanup(func() error { m.creating.Wait(); return nil }).Wait(ctx); err != nil {
		return err
	}
	m.mu.Lock()
	owned := make([]*language.Workspace, 0, len(m.owned))
	for w := range m.leases {
		owned = append(owned, w)
	}
	if len(owned) == 0 {
		for w := range m.owned {
			owned = append(owned, w)
		}
	}
	m.mu.Unlock()
	var errs []error
	for _, w := range owned {
		if err := m.Release(ctx, w); err != nil {
			errs = append(errs, err)
		}
	}
	if len(errs) != 0 || m.privateParent == nil {
		return errors.Join(errs...)
	}
	return m.parentCharge.Release(execution.StartCleanup(m.removeParent).Wait(ctx))
}

func (m *Manager) removeParent() error {
	// Never recursively remove a substituted or otherwise unowned tree.
	current, err := os.Lstat(m.parent)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return cleanupFailure(err, m.parent)
	}
	if !os.SameFile(m.privateParent, current) {
		return cleanupFailure(errors.New("private parent identity changed"), m.parent)
	}
	if err := os.Remove(m.parent); err != nil && !errors.Is(err, os.ErrNotExist) {
		return cleanupFailure(err, m.parent)
	}
	return nil
}

// resolveFuture resolves symlinks in existing ancestors of a not-yet-created path.
func resolveFuture(path string) (string, error) {
	missing := []string{}
	cur := path
	for {
		if _, err := os.Lstat(cur); err == nil {
			break
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		missing = append(missing, filepath.Base(cur))
		cur = parent
	}
	resolved, err := filepath.EvalSymlinks(cur)
	if err != nil {
		return "", err
	}
	for i := len(missing) - 1; i >= 0; i-- {
		resolved = filepath.Join(resolved, missing[i])
	}
	return resolved, nil
}

func removeAllocation(path string, identity os.FileInfo) error {
	current, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return cleanupFailure(fmt.Errorf("workspace: inspect allocation: %w", err), path)
	}
	if identity == nil || !os.SameFile(identity, current) {
		return cleanupFailure(errors.New("workspace: allocation identity changed"), path)
	}
	if err := execution.RemoveTree(path); err != nil {
		return cleanupFailure(fmt.Errorf("workspace: remove allocation: %w", err), path)
	}
	return nil
}

func cleanupFailure(err error, path string) error {
	// Keep the operation and system cause without exposing the host directory.
	var pathErr *os.PathError
	if errors.As(err, &pathErr) {
		return fmt.Errorf("%w: %w", execution.ErrCleanup, &os.PathError{Op: pathErr.Op, Path: filepath.Base(path), Err: pathErr.Err})
	}
	return fmt.Errorf("%w: workspace cleanup %s: %w", execution.ErrCleanup, filepath.Base(path), err)
}
