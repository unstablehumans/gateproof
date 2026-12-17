package workspace

import (
	"context"
	"io"
	"io/fs"
	"os"

	"github.com/unstablehumans/gateproof/internal/language"
)

// Files reads a workspace into memory for test fixture assertions.
func Files(ctx context.Context, w *language.Workspace) (map[string][]byte, error) {
	files := map[string][]byte{}
	err := walkInputs(ctx, w, func(dir *os.Root, base, name string, info os.FileInfo) error {
		return withInput(dir, base, info, func(r io.Reader) error {
			data, err := io.ReadAll(r)
			if err != nil {
				return err
			}
			files[name] = data
			return nil
		})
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
