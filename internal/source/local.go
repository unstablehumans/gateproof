package source

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"maps"
	"os"
	"path"
	"slices"

	"github.com/unstablehumans/gateproof/internal/domain"
)

type Local struct {
	Dir    string
	Policy Policy
}

func (l Local) Capture(ctx context.Context) (domain.Snapshot, error) {
	c, cancel := l.Policy.start(ctx)
	defer cancel()
	root, err := os.OpenRoot(l.LocalRoot())
	if err != nil {
		return domain.Snapshot{}, c.failure(err)
	}
	defer func() { _ = root.Close() }()
	if err = c.walk(root, "."); err != nil {
		return domain.Snapshot{}, c.failure(err)
	}
	h := sha256.New()
	for _, name := range slices.Sorted(maps.Keys(c.files)) {
		for _, part := range [][]byte{[]byte(name), c.files[name]} {
			h.Write(binary.BigEndian.AppendUint64(nil, uint64(len(part))))
			h.Write(part)
		}
	}
	if err = c.ctx.Err(); err != nil {
		return domain.Snapshot{}, err
	}
	return domain.Snapshot{Revision: hex.EncodeToString(h.Sum(nil)), Files: c.files}, nil
}

// Read directories in batches so an oversized directory cannot bypass the entry budget.
func (c *capture) walk(root *os.Root, dir string) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	d, err := root.Open(dir)
	if err != nil {
		return err
	}
	defer func() { _ = d.Close() }()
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
			info, err := root.Lstat(name)
			if err != nil {
				return err
			}
			switch {
			case info.IsDir() && de.IsDir():
				if err = c.walk(root, name); err != nil {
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

func (c *capture) readLocal(root *os.Root, name string, before os.FileInfo) error {
	if before.Size() > c.MaxBytes {
		return ErrLimit
	}
	f, err := root.OpenFile(name, os.O_RDONLY|nonblock, 0)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || !os.SameFile(info, before) {
		return ErrUnsafe
	}
	if !singleLink(f, info) {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(f, c.MaxBytes+1))
	if err != nil {
		return err
	}
	if int64(len(data)) != info.Size() {
		return ErrRead
	}
	return c.add(name, data)
}

// LocalRoot identifies the original project for working-copy overlap checks.
func (l Local) LocalRoot() string {
	if l.Dir == "" {
		return "."
	}
	return l.Dir
}
