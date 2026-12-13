package workspace

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/unstablehumans/gateproof/internal/language"
)

// Files returns an independent copy of regular file contents in w. Links and
// special files are rejected so a snapshot cannot import data from elsewhere.
func Files(ctx context.Context, w *language.Workspace) (map[string][]byte, error) {
	if w == nil {
		return nil, fmt.Errorf("workspace: nil workspace")
	}
	root, err := os.OpenRoot(w.Root())
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	files := map[string][]byte{}
	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		info, err := root.Lstat(name)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("workspace: unsupported entry %q", name)
		}
		f, err := root.Open(name)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
		opened, err := f.Stat()
		if err != nil || !os.SameFile(info, opened) {
			return fmt.Errorf("workspace: changed entry")
		}
		data, err := io.ReadAll(f)
		if err != nil {
			return err
		}
		files[name] = data
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
