package golang

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"strings"

	"github.com/unstablehumans/gateproof/internal/language"
)

var errNoOwner = errors.New("golang: no eligible module owner")

// ResolveDirectory stops at the first discovered module. An absent manifest
// proves nothing if capture would have pruned the file.
func (Module) ResolveDirectory(ctx context.Context, w *language.Workspace, dir string, projects map[string]language.Target, covers func(string) bool) (string, error) {
	for part := range strings.SplitSeq(dir, "/") {
		if part == "vendor" || strings.HasPrefix(part, ".") {
			return "", errNoOwner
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
		if _, err := root.Lstat(name); !errors.Is(err, fs.ErrNotExist) || dir == "." {
			return "", errNoOwner
		}
		dir = path.Dir(dir)
	}
}
