package workspace

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

const chunkSize = 64 * 1024

func copyInput(ctx context.Context, output io.Writer, input io.Reader, size int64, buf []byte) error {
	for size > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		chunk := buf[:min(int64(len(buf)), size)]
		if _, err := io.ReadFull(input, chunk); err != nil {
			if err == io.EOF {
				return io.ErrUnexpectedEOF
			}
			return err
		}
		n, err := output.Write(chunk)
		if err != nil {
			return err
		}
		if n != len(chunk) {
			return io.ErrShortWrite
		}
		size -= int64(n)
	}
	return checkEOF(ctx, input)
}

func checkEOF(ctx context.Context, input io.Reader) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	var extra [1]byte
	n, err := io.ReadFull(input, extra[:])
	if n != 0 {
		return ErrInputChanged
	}
	if err == io.EOF {
		return nil
	}
	return err
}

type inputVisitor func(dir *os.Root, base, name string, info os.FileInfo) error

func walkInputs(ctx context.Context, w *language.Workspace, visit inputVisitor) error {
	if w == nil {
		return fs.ErrInvalid
	}
	root, err := w.OpenRoot()
	if err != nil {
		return err
	}
	return errors.Join(withWorkspaceRoot(w, root, func() error {
		return walkDirectory(ctx, root, ".", visit)
	}), root.Close())
}

func withWorkspaceRoot(w *language.Workspace, root *os.Root, use func() error) error {
	identity, err := root.Stat(".")
	if err != nil || !hasIdentity(w.Root(), identity) {
		return errors.Join(err, ErrInputChanged)
	}
	err = use()
	if !hasIdentity(w.Root(), identity) {
		err = errors.Join(err, ErrInputChanged)
	}
	return err
}

func walkDirectory(ctx context.Context, dir *os.Root, prefix string, visit inputVisitor) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	f, err := dir.Open(".")
	if err != nil {
		return err
	}
	return errors.Join(readDirectory(ctx, dir, f, prefix, visit), f.Close())
}

func readDirectory(ctx context.Context, dir *os.Root, listing *os.File, prefix string, visit inputVisitor) error {
	const directoryBatch = 64
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		entries, err := listing.ReadDir(directoryBatch)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return err
		}
		for _, entry := range entries {
			if err := ctx.Err(); err != nil {
				return err
			}
			base := entry.Name()
			name := path.Join(prefix, base)
			if !domain.ValidPath(name) {
				return &fs.PathError{Op: "walk", Path: name, Err: fs.ErrInvalid}
			}
			info, err := dir.Lstat(base)
			if err != nil {
				return err
			}
			if info.IsDir() {
				sub, err := checkedDir(dir, base, info)
				if err != nil {
					return err
				}
				err = errors.Join(walkDirectory(ctx, sub, name, visit), sub.Close())
				if err != nil {
					return err
				}
				continue
			}
			if !info.Mode().IsRegular() || hasMultipleLinks(info) {
				return &fs.PathError{Op: "open", Path: name, Err: fs.ErrInvalid}
			}
			if err := visit(dir, base, name, info); err != nil {
				return err
			}
		}
	}
}

func checkedDir(dir *os.Root, base string, info os.FileInfo) (*os.Root, error) {
	if !info.IsDir() {
		return nil, fs.ErrInvalid
	}
	sub, err := dir.OpenRoot(base)
	if err != nil {
		return nil, err
	}
	opened, err := sub.Stat(".")
	if err == nil && os.SameFile(info, opened) {
		return sub, nil
	}
	return nil, errors.Join(err, fs.ErrInvalid, sub.Close())
}

func withInput(dir *os.Root, base string, info os.FileInfo, use func(io.Reader) error) error {
	if !info.Mode().IsRegular() || hasMultipleLinks(info) {
		return fs.ErrInvalid
	}
	f, err := openChecked(dir, base, info)
	if err != nil {
		return err
	}
	useErr := use(f)
	current, err := dir.Lstat(base)
	if err == nil && (!os.SameFile(info, current) || !current.Mode().IsRegular() || hasMultipleLinks(current) ||
		info.Size() != current.Size() || !info.ModTime().Equal(current.ModTime())) {
		err = ErrInputChanged
	}
	return errors.Join(useErr, err, f.Close())
}

// withPathInput descends one checked directory at a time so an intermediate
// link cannot redirect a verification read, even within the workspace.
func withPathInput(dir *os.Root, name string, use func(io.Reader) error) error {
	base, rest, nested := strings.Cut(name, "/")
	info, err := dir.Lstat(base)
	if err != nil {
		return err
	}
	if !nested {
		return withInput(dir, base, info, use)
	}
	sub, err := checkedDir(dir, base, info)
	if err != nil {
		return err
	}
	return errors.Join(withPathInput(sub, rest, use), sub.Close())
}
