package golang

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strings"

	"github.com/unstablehumans/gateproof/internal/language"
)

// Manifest returns the captured module file, including for package targets.
func (Module) Manifest(t language.Target) string { return path.Join(t.ProjectRoot(), "go.mod") }

// ResolveDirectory stops at the first discovered module. An absent manifest
// proves nothing if capture would have pruned the file.
func (Module) ResolveDirectory(ctx context.Context, w *language.Workspace, dir string, projects map[string]language.Target, covers func(string) bool) (string, error) {
	for part := range strings.SplitSeq(dir, "/") {
		if part == "vendor" || strings.HasPrefix(part, ".") {
			return "", language.ErrNoOwner
		}
	}
	root, err := w.OpenRoot()
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if _, ok := projects[dir]; ok {
			return dir, nil
		}
		name := path.Join(dir, "go.mod")
		if !covers(name) {
			return "", language.ErrUncoveredBoundary
		}
		if _, err := root.Lstat(name); err == nil {
			return "", errors.New("golang: unusable module boundary")
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		if dir == "." {
			return "", language.ErrNoOwner
		}
		dir = path.Dir(dir)
	}
}
