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
}

// Manager owns all workspaces it issues.
type Manager struct {
	mu            sync.Mutex
	parent        string
	privateParent os.FileInfo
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
	return &Manager{parent: resolvedParent, owned: map[*language.Workspace]allocation{}, released: map[*language.Workspace]struct{}{}}, nil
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
		return nil, "", errors.Join(err, os.Remove(root))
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
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, errors.Join(err, removeAllocation(dir, identity))
	}
	cleanup := func(e error) (*language.Workspace, error) {
		closeErr := root.Close()
		if closeErr != nil {
			e = errors.Join(e, execution.ErrCleanup, closeErr)
		}
		return nil, errors.Join(e, removeAllocation(dir, identity))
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
		return nil, errors.Join(fmt.Errorf("workspace: close root: %w", err), removeAllocation(dir, identity))
	}
	w, err := language.OpenWorkspace(dir)
	if err != nil {
		return nil, errors.Join(err, removeAllocation(dir, identity))
	}
	m.mu.Lock()
	m.owned[w] = allocation{path: dir, identity: identity}
	m.mu.Unlock()
	return w, nil
}

// Release removes a workspace issued by this manager. Releasing it repeatedly is safe.
func (m *Manager) Release(_ context.Context, w *language.Workspace) error {
	if w == nil {
		return errors.New("workspace: nil handle")
	}
	m.mu.Lock()
	allocation, ok := m.owned[w]
	_, released := m.released[w]
	m.mu.Unlock()
	if !ok {
		if released {
			return nil
		}
		return errors.New("workspace: foreign handle")
	}
	if err := removeAllocation(allocation.path, allocation.identity); err != nil {
		return err
	}
	m.mu.Lock()
	delete(m.owned, w)
	m.released[w] = struct{}{}
	m.mu.Unlock()
	return nil
}

// Close retries removal of all allocations still owned by the manager.
func (m *Manager) Close() error {
	m.mu.Lock()
	owned := make(map[*language.Workspace]allocation, len(m.owned))
	for w, item := range m.owned {
		owned[w] = item
	}
	m.mu.Unlock()
	var errs []error
	for w, item := range owned {
		if err := removeAllocation(item.path, item.identity); err != nil {
			errs = append(errs, err)
			continue
		}
		m.mu.Lock()
		delete(m.owned, w)
		m.released[w] = struct{}{}
		m.mu.Unlock()
	}
	if m.privateParent != nil && len(errs) == 0 {
		// Never recursively remove a substituted or otherwise unowned tree.
		current, err := os.Lstat(m.parent)
		if !errors.Is(err, os.ErrNotExist) && (err != nil || !os.SameFile(m.privateParent, current) || os.Remove(m.parent) != nil) {
			errs = append(errs, execution.ErrCleanup)
		}
	}
	return errors.Join(errs...)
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
	if err := os.RemoveAll(path); err != nil {
		return cleanupFailure(fmt.Errorf("workspace: remove allocation: %w", err), path)
	}
	return nil
}

func cleanupFailure(err error, path string) error {
	return fmt.Errorf("%w: workspace cleanup %s: %w", execution.ErrCleanup, filepath.Base(path), err)
}
