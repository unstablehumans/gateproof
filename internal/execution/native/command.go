package native

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/storage"
)

func workingDirectory(r execution.Request) (string, error) {
	if r.Workspace == nil {
		return "", execution.ErrDenied
	}
	root, err := r.Workspace.OpenRoot()
	if err != nil {
		return "", execution.ErrDenied
	}
	defer func() { _ = root.Close() }()
	dir := r.Workspace.Root()
	if r.Scope == "" || r.Scope == "." {
		return dir, nil
	}
	if !domain.ValidPath(r.Scope) {
		return "", execution.ErrDenied
	}
	for part := range strings.SplitSeq(r.Scope, "/") {
		dir = filepath.Join(dir, part)
		info, err := os.Lstat(dir)
		if err != nil || !info.IsDir() {
			return "", execution.ErrDenied
		}
	}
	return dir, nil
}

func command(ctx context.Context, r execution.Request, c Command, scratch string, gateEnv map[string]string) (*exec.Cmd, error) {
	dir, err := workingDirectory(r)
	if err != nil {
		return nil, err
	}
	root, err := filepath.EvalSymlinks(r.Workspace.Root())
	if err != nil {
		return nil, execution.ErrDenied
	}
	tool, err := filepath.EvalSymlinks(c.Path)
	if err != nil {
		return nil, execution.ErrStart
	}
	rel, err := filepath.Rel(root, tool)
	if err != nil || filepath.IsLocal(rel) || !filepath.IsAbs(tool) {
		return nil, execution.ErrDenied
	}
	pathEnv := filepath.Dir(tool)
	for _, dir := range r.ToolPath {
		if !filepath.IsAbs(dir) {
			return nil, execution.ErrDenied
		}
		pathEnv += string(os.PathListSeparator) + dir
	}
	env := []string{"PATH=" + pathEnv, "LANG=C", "LC_ALL=C"}
	for key, name := range map[string]string{"HOME": "home", "TMPDIR": "tmp", "XDG_CACHE_HOME": "cache"} {
		path := filepath.Join(scratch, name)
		if err := os.Mkdir(path, 0700); err != nil {
			if errors.Is(storage.From(ctx).Fail(err), storage.ErrLimit) {
				return nil, storage.ErrLimit
			}
			return nil, execution.ErrStart
		}
		env = append(env, key+"="+path)
	}
	// Only gate commands receive the composition-supplied environment;
	// internal operations keep their per-request environment and stay able
	// to fetch.
	if !r.Internal {
		for key, value := range gateEnv {
			if !envKeyAllowed(key) {
				return nil, execution.ErrDenied
			}
			env = append(env, key+"="+value)
		}
	}
	for key, value := range r.Env {
		if !r.Internal || !envKeyAllowed(key) {
			return nil, execution.ErrDenied
		}
		env = append(env, key+"="+value)
	}
	// The caller authorized this exact argument vector and absolute host tool.
	cmd := exec.CommandContext(ctx, tool, r.Arguments...) //nolint:gosec // G204: authorized direct invocation, no shell
	cmd.Dir = dir
	cmd.Env = env
	return cmd, nil
}

// envKeyAllowed rejects empty or malformed names and the keys the executor
// owns for every command.
func envKeyAllowed(key string) bool {
	return key != "" && !strings.ContainsAny(key, "=\x00") &&
		!slices.Contains([]string{"PATH", "HOME", "TMPDIR", "XDG_CACHE_HOME", "LANG", "LC_ALL"}, key)
}
