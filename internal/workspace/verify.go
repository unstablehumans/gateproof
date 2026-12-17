package workspace

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/unstablehumans/gateproof/internal/language"
)

// ErrInputChanged indicates that the expected regular file set or bytes differ.
var ErrInputChanged = errors.New("workspace: project inputs changed")

// Verify compares the captured files and disjoint planned additions without
// retaining a second in-memory copy of the workspace.
func Verify(ctx context.Context, w *language.Workspace, base, added map[string][]byte) error {
	root, err := w.OpenRoot()
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	remaining := len(base) + len(added)
	buf := make([]byte, 64*1024)
	err = fs.WalkDir(root.FS(), ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err = ctx.Err(); err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		want, ok := base[name]
		if !ok {
			want, ok = added[name]
		}
		if !ok {
			return ErrInputChanged
		}
		remaining--
		if err := compareFile(ctx, root, name, want, buf); err != nil {
			return fmt.Errorf("verify %q: %w", name, err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	if remaining != 0 {
		return ErrInputChanged
	}
	return nil
}

func compareFile(ctx context.Context, root *os.Root, name string, want, buf []byte) error {
	f, err := OpenRegular(root, name)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		n, err := f.Read(buf)
		if n > len(want) || !bytes.Equal(buf[:n], want[:n]) {
			return ErrInputChanged
		}
		want = want[n:]
		if errors.Is(err, io.EOF) {
			if len(want) != 0 {
				return ErrInputChanged
			}
			return nil
		}
		if err != nil {
			return err
		}
	}
}
