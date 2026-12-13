// Package workspace materializes private copies of captured project files.
package workspace

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
)

type allocation struct {
	path     string
	identity os.FileInfo
	pending  *execution.Cleanup
}

// Manager owns all workspaces it issues.
type Manager struct {
	mu            sync.Mutex
	parent        string
	privateParent os.FileInfo
	remove        func(string, os.FileInfo) error
	owned         map[*language.Workspace]allocation
	released      map[*language.Workspace]struct{}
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
	if source != "" {
		absSource, e := filepath.Abs(source)
		if e != nil {
			return nil, fmt.Errorf("workspace: resolve source: %w", e)
		}
		resolvedSource, e := filepath.EvalSymlinks(absSource)
		if e != nil {
			return nil, fmt.Errorf("workspace: resolve source: %w", e)
		}
		resolvedCandidate, e := resolveFuture(absParent)
		if e != nil {
			return nil, fmt.Errorf("workspace: resolve parent: %w", e)
		}
		if overlaps(resolvedCandidate, resolvedSource) {
			return nil, errors.New("workspace: parent overlaps source")
		}
	}
	if err := os.MkdirAll(absParent, 0o700); err != nil {
		return nil, fmt.Errorf("workspace: create parent: %w", err)
	}
	resolvedParent, err := filepath.EvalSymlinks(absParent)
	if err != nil {
		return nil, fmt.Errorf("workspace: resolve parent: %w", err)
	}
	return &Manager{parent: resolvedParent, remove: removeAllocation, owned: map[*language.Workspace]allocation{}, released: map[*language.Workspace]struct{}{}}, nil
}

// NewAssessment creates a private parent shared by the working copies and
// command scratch directories of a single run. Close removes this parent.
func NewAssessment(parent, source string) (*Manager, string, error) {
	m, err := New(parent, source)
	if err != nil {
		return nil, "", err
	}
	root, err := os.MkdirTemp(m.parent, "assessment-")
	if err != nil {
		return nil, "", err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return nil, "", errors.Join(err, execution.StartCleanup(func() error { return os.Remove(root) }).Wait(context.Background()))
	}
	m.parent, m.privateParent = root, info
	return m, root, nil
}

// Create creates a new private workspace containing an independent copy of files.
func (m *Manager) Create(ctx context.Context, files map[string][]byte) (*language.Workspace, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(files))
	for name := range files {
		if !domain.ValidPath(name) || name == "." {
			return nil, fmt.Errorf("workspace: invalid file path %q", name)
		}
		keys = append(keys, name)
	}
	sort.Strings(keys)
	dir, err := os.MkdirTemp(m.parent, "workspace-")
	if err != nil {
		return nil, fmt.Errorf("workspace: allocate: %w", err)
	}
	identity, err := os.Lstat(dir)
	if err != nil {
		return nil, cleanupFailure(fmt.Errorf("workspace: inspect allocation: %w", err), dir)
	}
	rollback := func() error {
		cleanup, cancel := execution.CleanupContext(ctx)
		defer cancel()
		return execution.StartCleanup(func() error { return m.remove(dir, identity) }).Wait(cleanup)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errors.Join(err, rollback())
	}
	cleanup := func(e error) (*language.Workspace, error) {
		closeErr := root.Close()
		if closeErr != nil {
			e = errors.Join(e, execution.ErrCleanup, closeErr)
		}
		return nil, errors.Join(e, rollback())
	}
	for _, name := range keys {
		if err := ctx.Err(); err != nil {
			return cleanup(err)
		}
		parent := filepath.ToSlash(filepath.Dir(filepath.FromSlash(name)))
		if parent != "." {
			if err := root.MkdirAll(parent, 0o700); err != nil {
				return cleanup(fmt.Errorf("workspace: create directory %q: %w", parent, err))
			}
		}
		file, err := root.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
		if err != nil {
			return cleanup(fmt.Errorf("workspace: create file %q: %w", name, err))
		}
		_, writeErr := file.Write(files[name])
		closeErr := file.Close()
		if writeErr != nil {
			return cleanup(fmt.Errorf("workspace: write file %q: %w", name, writeErr))
		}
		if closeErr != nil {
			return cleanup(fmt.Errorf("workspace: close file %q: %w", name, closeErr))
		}
	}
	if err := ctx.Err(); err != nil {
		return cleanup(err)
	}
	if err := root.Close(); err != nil {
		return nil, errors.Join(fmt.Errorf("workspace: close root: %w", err), rollback())
	}
	w, err := language.OpenWorkspace(dir)
	if err != nil {
		return nil, errors.Join(err, rollback())
	}
	m.mu.Lock()
	m.owned[w] = allocation{path: dir, identity: identity}
	m.mu.Unlock()
	return w, nil
}

// Release honors a supplied cleanup deadline even when the assessment was
// cancelled. A later Release or Close joins any removal still in progress.
func (m *Manager) Release(ctx context.Context, w *language.Workspace) error {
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
	owned := make([]*language.Workspace, 0, len(m.owned))
	for w := range m.owned {
		owned = append(owned, w)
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
	return execution.StartCleanup(m.removeParent).Wait(ctx)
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

func overlaps(a, b string) bool {
	rel, err := filepath.Rel(a, b)
	if err == nil && (rel == "." || rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))) {
		return true
	}
	rel, err = filepath.Rel(b, a)
	return err == nil && (rel == "." || rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

// resolveFuture resolves symlinks in existing ancestors of a not-yet-created path.
func resolveFuture(path string) (string, error) {
	missing := []string{}
	cur := path
	for {
		if _, err := os.Lstat(cur); err == nil {
			break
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
