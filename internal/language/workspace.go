package language

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
)

// ErrEscapesWorkspace is returned when a path resolves outside the
// workspace root. Language module operations and mutations must fail with
// this error instead of reading or writing outside the workspace.
var ErrEscapesWorkspace = errors.New("language: path escapes workspace root")

// Workspace is an isolated copy of the assessed project. All file access by
// engine components goes through the workspace and is containment-checked:
// reads and writes outside the workspace root fail with ErrEscapesWorkspace.
type Workspace struct {
	current      *atomic.Pointer[Workspace]
	root         string
	resolvedRoot string
	identity     os.FileInfo
}

// OpenWorkspace opens the directory at root as a workspace. The root must
// exist and be a directory.
func OpenWorkspace(root string) (*Workspace, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, fmt.Errorf("language: resolve workspace root: %w", err)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, fmt.Errorf("language: open workspace %q: %w", root, err)
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return nil, fmt.Errorf("language: open workspace %q: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("language: workspace root %q is not a directory", root)
	}
	return &Workspace{root: abs, resolvedRoot: resolved, identity: info}, nil
}

// ScopedWorkspace separates the module handle from immutable physical generations.
// Only the lease owner receives the publication function. Nil suspends access.
func ScopedWorkspace(first *Workspace) (*Workspace, func(*Workspace)) {
	ptr := new(atomic.Pointer[Workspace])
	ptr.Store(first)
	return &Workspace{current: ptr}, ptr.Store
}
func (w *Workspace) generation() *Workspace {
	if w.current != nil {
		return w.current.Load()
	}
	return w
}

// Root returns the absolute workspace root.
func (w *Workspace) Root() string {
	if g := w.generation(); g != nil {
		return g.root
	}
	return ""
}

// OpenRoot pins the directory and verifies that the issued workspace
// has not been replaced since creation. The caller owns the returned handle.
func (w *Workspace) OpenRoot() (*os.Root, error) {
	w = w.generation()
	if w == nil {
		return nil, ErrEscapesWorkspace
	}
	root, err := os.OpenRoot(w.root)
	if err != nil {
		return nil, err
	}
	current, err := root.Stat(".")
	if err != nil || !os.SameFile(w.identity, current) {
		_ = root.Close()
		return nil, ErrEscapesWorkspace
	}
	return root, nil
}

// FS returns a read-only, containment-checked view of the workspace.
func (w *Workspace) FS() fs.FS {
	return containedFS{workspace: w}
}

// Resolve converts a slash-separated path relative to the workspace root
// into an absolute path, rejecting paths that escape the root.
func (w *Workspace) Resolve(rel string) (string, error) {
	return w.resolveInside(rel)
}

// ReadFile reads the file at the workspace-relative path.
func (w *Workspace) ReadFile(rel string) ([]byte, error) {
	path, err := w.resolveInside(rel)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path) //nolint:gosec // G304: path is containment-checked by resolveInside
	if err != nil {
		return nil, wrapPathError("read", rel, err)
	}
	return data, nil
}

// WriteFile writes data to the workspace-relative path, creating parent
// directories as needed. The path must resolve inside the workspace root.
func (w *Workspace) WriteFile(rel string, data []byte, perm fs.FileMode) error {
	path, err := w.resolveInside(rel)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		return wrapPathError("mkdir", rel, err)
	}
	if err := os.WriteFile(path, data, perm); err != nil { //nolint:gosec // G304: path is containment-checked by resolveInside
		return wrapPathError("write", rel, err)
	}
	return nil
}

// Exists reports whether the workspace-relative path exists.
func (w *Workspace) Exists(rel string) (bool, error) {
	path, err := w.resolveInside(rel)
	if err != nil {
		return false, err
	}
	if _, err := os.Lstat(path); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, wrapPathError("stat", rel, err)
	}
	return true, nil
}

// resolveInside validates rel and returns the joined absolute path,
// verifying after symlink resolution that it stays inside the workspace.
func (w *Workspace) resolveInside(rel string) (string, error) {
	w = w.generation()
	if w == nil {
		return "", ErrEscapesWorkspace
	}
	if rel == "" || rel == "." {
		return "", fmt.Errorf("language: invalid workspace path %q", rel)
	}
	if filepath.IsAbs(rel) {
		return "", fmt.Errorf("%w: %q", ErrEscapesWorkspace, rel)
	}
	cleaned := filepath.Clean(filepath.FromSlash(rel))
	if escapesParent(cleaned) {
		return "", fmt.Errorf("%w: %q", ErrEscapesWorkspace, rel)
	}
	joined := filepath.Join(w.root, cleaned) //nolint:gosec // G305: joined path is verified below after symlink resolution
	resolved, err := resolveSymlinked(joined)
	if err != nil {
		return "", wrapPathError("resolve", rel, err)
	}
	if !isInside(resolved, w.resolvedRoot) {
		return "", fmt.Errorf("%w: %q", ErrEscapesWorkspace, rel)
	}
	return joined, nil
}

// escapesParent reports whether a cleaned relative path starts with a
// parent-directory element and therefore walks out of its base.
func escapesParent(cleaned string) bool {
	return cleaned == ".." || strings.HasPrefix(cleaned, ".."+string(filepath.Separator))
}

// isInside reports whether path is root or located below root.
func isInside(path, root string) bool {
	if path == root {
		return true
	}
	return strings.HasPrefix(path+string(os.PathSeparator), root+string(os.PathSeparator))
}

// resolveSymlinked resolves symlinks in the longest existing ancestor of
// path and appends the non-existing remainder.
func resolveSymlinked(path string) (string, error) {
	missing := ""
	cur := path
	for {
		if _, err := os.Lstat(cur); err == nil {
			break
		}
		missing = filepath.Join(filepath.Base(cur), missing)
		parent := filepath.Dir(cur)
		if parent == cur {
			break
		}
		cur = parent
	}
	resolved, err := filepath.EvalSymlinks(cur)
	if err != nil {
		return "", err
	}
	return filepath.Join(resolved, missing), nil
}

// wrapPathError rewrites the path of an os error to the
// workspace-relative path.
func wrapPathError(op, rel string, err error) error {
	var pathErr *fs.PathError
	if errors.As(err, &pathErr) {
		return &fs.PathError{Op: op, Path: rel, Err: pathErr.Err}
	}
	return err
}

// containedFS adapts the workspace to io/fs with a containment check on
// every open.
type containedFS struct {
	workspace *Workspace
}

// Open opens the named file. Names must be valid io/fs paths and must
// resolve inside the workspace root; "." opens the workspace root
// directory itself.
func (f containedFS) Open(name string) (fs.File, error) {
	if !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	if name == "." {
		file, err := os.Open(f.workspace.Root()) //nolint:gosec // G304: opens the workspace root directory itself
		if err != nil {
			return nil, wrapPathError("open", name, err)
		}
		return file, nil
	}
	path, err := f.workspace.resolveInside(name)
	if err != nil {
		return nil, &fs.PathError{Op: "open", Path: name, Err: err}
	}
	file, err := os.Open(path) //nolint:gosec // G304: path is containment-checked by resolveInside
	if err != nil {
		return nil, wrapPathError("open", name, err)
	}
	return file, nil
}

// Lstat inspects a contained path without following its final symlink.
// The read-only FS view implements Open only, so fs.Lstat on that view
// would follow the link just like fs.Stat.
func (w *Workspace) Lstat(name string) (fs.FileInfo, error) {
	if name == "." {
		return fs.Stat(w.FS(), ".")
	}
	resolved, err := w.Resolve(name)
	if err != nil {
		return nil, err
	}
	info, err := os.Lstat(resolved)
	if err != nil {
		return nil, wrapPathError("lstat", name, err)
	}
	return info, nil
}
