// Package mutation renders scenario implementations deterministically
// and applies them to isolated workspaces as ordered, add-only file
// operations with workspace containment.
package mutation

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"

	"golang.org/x/text/unicode/norm"
)

// ErrExistingFile is returned when a mutation targets a file that already
// exists in the workspace: mutations are add-only and never overwrite or
// delete existing files.
var ErrExistingFile = errors.New("mutation: target file already exists")

// AddFile is one ordered add-only file operation with fully rendered
// content.
type AddFile struct {
	// Path is the added file's path relative to the workspace root.
	Path string
	// Content is the rendered file content.
	Content string
}

// Apply applies the ordered add-only file operations to the workspace.
// All operations are validated before any file is written: every path
// must resolve inside the workspace, no path may repeat within the
// mutation, and no target may already exist. Preflight errors leave the workspace unchanged.
// Discard the private copy after an interrupted or failed write.
func Apply(workspace *language.Workspace, operations []AddFile) error {
	return apply(context.Background(), workspace, operations)
}

func apply(ctx context.Context, w *language.Workspace, operations []AddFile) error {
	root, err := w.OpenRoot()
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	seen := make(map[string]bool)
	for _, op := range operations {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := preflight(root, op.Path, seen); err != nil {
			return err
		}
	}
	for _, op := range operations {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := root.MkdirAll(path.Dir(op.Path), 0700); err != nil {
			return err
		}
		f, err := root.OpenFile(op.Path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, writeErr := f.WriteString(op.Content)
		if err := errors.Join(writeErr, f.Close()); err != nil {
			return err
		}
	}
	return ctx.Err()
}

// Track both directories and files so conflicts are independent of order.
// Reject portable aliases before writing even on a case-sensitive volume.
func preflight(root *os.Root, name string, seen map[string]bool) error {
	if !domain.ValidPath(name) || name == "." {
		return language.ErrEscapesWorkspace
	}
	for current := name; current != "."; current = path.Dir(current) {
		file := current == name
		key := strings.ToLower(norm.NFD.String(current))
		if wasFile, ok := seen[key]; ok && (file || wasFile) {
			return fmt.Errorf("mutation: conflicting path %q", current)
		}
		seen[key] = file
		info, err := root.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return language.ErrEscapesWorkspace
		}
		if file || !info.IsDir() {
			return fmt.Errorf("%w: %q", ErrExistingFile, current)
		}
	}
	return nil
}
