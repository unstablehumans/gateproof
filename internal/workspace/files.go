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
	root, err := w.OpenRoot()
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
		f, err := OpenRegular(root, name)
		if err != nil {
			return err
		}
		defer func() { _ = f.Close() }()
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

// OpenRegular opens a single-link regular file without following a
// substituted final symlink or blocking on a substituted named pipe.
func OpenRegular(root *os.Root, name string) (*os.File, error) {
	info, err := root.Lstat(name)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || hasMultipleLinks(info) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	return openChecked(root, name, info)
}

func openChecked(root *os.Root, name string, info fs.FileInfo) (*os.File, error) {
	f, err := root.OpenFile(name, os.O_RDONLY|readFlags, 0)
	if err != nil {
		return nil, err
	}
	opened, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if !os.SameFile(info, opened) || !opened.Mode().IsRegular() || hasMultipleLinks(opened) {
		_ = f.Close()
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
	}
	return f, nil
}
