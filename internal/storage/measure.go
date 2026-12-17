package storage

import (
	"errors"
	"io"
	"os"
)

func measure(path string, device int64) (int64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	total := allocated(info, device)
	if total < 0 {
		return 0, ErrLimit
	}
	if !info.IsDir() {
		return total, nil
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return 0, err
	}
	left := 1000000
	err = count(root, info, device, &total, &left)
	return total, errors.Join(err, root.Close())
}
func count(root *os.Root, info os.FileInfo, device int64, total *int64, left *int) (err error) {
	f, err := root.Open(".")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	if opened, e := f.Stat(); e != nil || !os.SameFile(opened, info) {
		return ErrLimit
	}
	for {
		entries, e := f.ReadDir(128)
		if e == io.EOF {
			return nil
		}
		if e != nil {
			return e
		}
		for _, entry := range entries {
			*left--
			if *left < 0 {
				return ErrLimit
			}
			child, e := root.Lstat(entry.Name())
			if errors.Is(e, os.ErrNotExist) {
				continue
			}
			if e != nil {
				return e
			}
			n := allocated(child, device)
			if n < 0 || n > Maximum-*total {
				return ErrLimit
			}
			*total += n
			if child.IsDir() {
				dir, e := root.OpenRoot(entry.Name())
				if errors.Is(e, os.ErrNotExist) {
					continue
				}
				if e != nil {
					return e
				}
				if e = errors.Join(count(dir, child, device, total, left), dir.Close()); e != nil {
					return e
				}
			}
		}
	}
}
