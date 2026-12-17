package source

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
)

type Local struct {
	Dir    string
	Policy Policy
}

func (l Local) Capture(ctx context.Context) (domain.Snapshot, error) {
	s, err := l.Open(ctx)
	return captureOnce(ctx, s, err)
}

func (l Local) Open(ctx context.Context) (domain.Session, error) {
	original, err := filepath.Abs(l.LocalRoot())
	if err != nil {
		return nil, ErrRead
	}
	original, err = filepath.EvalSymlinks(original)
	if err != nil {
		return nil, ErrRead
	}
	root, err := os.OpenRoot(original)
	if err != nil {
		return nil, ErrRead
	}
	c, cancel := l.Policy.start(ctx)
	c.stage, err = newStage(ctx, original)
	if err != nil {
		cancel()
		return nil, errors.Join(err, cleanup(root.Close()))
	}
	s := &session{capture: c, cancel: cancel, release: func() error { return cleanup(root.Close()) }}
	s.read = func(ctx context.Context) ([]byte, bool, error) {
		info, e := root.Lstat(configName)
		if errors.Is(e, os.ErrNotExist) || e == nil && !info.Mode().IsRegular() {
			return nil, false, nil
		}
		if e != nil {
			return nil, false, ErrRead
		}
		f, e := root.OpenFile(configName, os.O_RDONLY|nonblock, 0)
		if e != nil {
			return nil, false, ErrUnsafe
		}
		actual, e := f.Stat()
		if e != nil || !os.SameFile(info, actual) {
			return nil, false, errors.Join(ErrUnsafe, cleanup(f.Close()))
		}
		if !singleLink(f, actual) {
			return nil, false, cleanup(f.Close())
		}
		b, e := io.ReadAll(io.LimitReader(checkedReader{ctx, f}, configLimit+1))
		if len(b) > configLimit {
			e = ErrLimit
		}
		return b, true, errors.Join(e, cleanup(f.Close()))
	}
	s.extract = func() (string, error) {
		if err := c.walk(root, "."); err != nil {
			return "", err
		}
		slices.SortFunc(c.stage.entries, func(a, b entry) int { return strings.Compare(a.Name, b.Name) })
		h := sha256.New()
		err := c.stage.Walk(c.ctx, func(name string, size int64, r io.Reader) error {
			h.Write(binary.BigEndian.AppendUint64(nil, uint64(len(name))))
			h.Write([]byte(name))
			if size < 0 {
				return ErrUnsafe
			}
			h.Write(binary.BigEndian.AppendUint64(nil, uint64(size)))
			_, err := io.CopyBuffer(h, r, c.stage.buf)
			return err
		})
		return hex.EncodeToString(h.Sum(nil)), err
	}
	return s, nil
}

// Read directories in batches so an oversized directory cannot bypass the entry budget.
func (c *capture) walk(root *os.Root, dir string) (result error) {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	before, err := root.Lstat(".")
	if err != nil || !before.IsDir() {
		return ErrUnsafe
	}
	d, err := root.OpenFile(".", os.O_RDONLY|nonblock, 0)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, cleanup(d.Close())) }()
	actual, err := d.Stat()
	if err != nil || !os.SameFile(actual, before) {
		return ErrUnsafe
	}
	for {
		entries, err := d.ReadDir(64)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, de := range entries {
			name := path.Join(dir, de.Name())
			include, err := c.entry(name, de.IsDir())
			if err != nil {
				return err
			}
			if !include || de.Type()&os.ModeSymlink != 0 {
				continue
			}
			info, err := root.Lstat(de.Name())
			if err != nil {
				return err
			}
			switch {
			case info.IsDir() && de.IsDir():
				if err = c.walkChild(root, name, info); err != nil {
					return err
				}
			case info.Mode().IsRegular():
				if err = c.readLocal(root, name, info); err != nil {
					return err
				}
			}
		}
	}
}

// Pin each directory separately. A concurrent rename must never redirect
// a selected descendant into a pruned sibling such as .git.
func (c *capture) walkChild(parent *os.Root, name string, before os.FileInfo) error {
	base := path.Base(name)
	child, err := parent.OpenRoot(base)
	if err != nil {
		return ErrUnsafe
	}
	opened, err := child.Stat(".")
	if err != nil || !os.SameFile(opened, before) {
		return errors.Join(ErrUnsafe, cleanup(child.Close()))
	}
	err = c.walk(child, name)
	current, e := parent.Lstat(base)
	if e != nil || !os.SameFile(current, before) {
		err = errors.Join(err, ErrUnsafe)
	}
	return errors.Join(err, cleanup(child.Close()))
}

func (c *capture) readLocal(root *os.Root, name string, before os.FileInfo) (result error) {
	if before.Size() > c.MaxBytes {
		return ErrLimit
	}
	f, err := root.OpenFile(path.Base(name), os.O_RDONLY|nonblock, 0)
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, cleanup(f.Close())) }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(info, before) {
		return ErrUnsafe
	}
	if !singleLink(f, info) {
		return nil
	}
	if info.Size() != before.Size() {
		return ErrUnsafe
	}
	c.MaxBytes -= info.Size()
	if err = c.stage.Add(c.ctx, name, f, info.Size()); err != nil {
		return err
	}
	current, err := root.Lstat(path.Base(name))
	if err != nil || !os.SameFile(current, info) || current.Size() != info.Size() || !singleLink(f, current) {
		return ErrUnsafe
	}
	return nil
}

// LocalRoot identifies the original project for working-copy overlap checks.
func (l Local) LocalRoot() string {
	if l.Dir == "" {
		return "."
	}
	return l.Dir
}
