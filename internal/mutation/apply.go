// Package mutation renders scenario implementations deterministically
// and applies them to isolated workspaces as ordered, add-only file
// operations with workspace containment.
package mutation

import (
	"errors"
	"fmt"

	"github.com/unstablehumans/gateproof/internal/language"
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
// mutation, and no target may already exist. A rejected mutation leaves
// the workspace unchanged.
func Apply(workspace *language.Workspace, operations []AddFile) error {
	seen := make(map[string]struct{}, len(operations))
	for _, op := range operations {
		if op.Path == "" {
			return errors.New("mutation: operation with empty path")
		}
		if _, err := workspace.Resolve(op.Path); err != nil {
			return fmt.Errorf("mutation: operation path %q: %w", op.Path, err)
		}
		if _, exists := seen[op.Path]; exists {
			return fmt.Errorf("mutation: duplicate target path %q", op.Path)
		}
		seen[op.Path] = struct{}{}

		exists, err := workspace.Exists(op.Path)
		if err != nil {
			return fmt.Errorf("mutation: check target %q: %w", op.Path, err)
		}
		if exists {
			return fmt.Errorf("%w: %q", ErrExistingFile, op.Path)
		}
	}

	for _, op := range operations {
		if err := workspace.WriteFile(op.Path, []byte(op.Content), 0o600); err != nil {
			return fmt.Errorf("mutation: write target %q: %w", op.Path, err)
		}
	}
	return nil
}
