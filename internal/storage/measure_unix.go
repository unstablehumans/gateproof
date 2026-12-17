//go:build linux || darwin

package storage

import (
	"errors"
	"io"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

const directoryFlags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK

// Pin every directory before descending. Readdirnames needs no per-entry
// handles and fstatat observes metadata without opening links or devices.
func measurePinned(path string, info os.FileInfo, device int64) (int64, error) {
	if !info.IsDir() {
		return 0, ErrLimit
	}
	issued, ok := info.Sys().(*syscall.Stat_t)
	if !ok || issued.Dev != syscallDevice(device) {
		return 0, ErrLimit
	}
	fd, err := unix.Open(path, directoryFlags, 0)
	if err != nil {
		return 0, err
	}
	state := observationWalk{device: device, remaining: 1000000}
	err = state.directory(fd, issued.Ino)
	return state.total, err
}

type observationWalk struct {
	device, total int64
	remaining     int
}

func (w *observationWalk) add(st *unix.Stat_t) error {
	if st.Dev != syscallDevice(w.device) || st.Blocks < 0 || st.Blocks > (Maximum-w.total)/512 {
		return ErrLimit
	}
	w.total += st.Blocks * 512
	return nil
}

func (w *observationWalk) directory(fd int, ino uint64) (err error) {
	f := os.NewFile(uintptr(fd), "storage")
	defer func() {
		if closeErr := f.Close(); closeErr != nil {
			err = errors.Join(ErrLimit, closeErr)
		}
	}()
	var current unix.Stat_t
	if e := unix.Fstat(fd, &current); e != nil {
		return e
	}
	if current.Ino != ino {
		return ErrLimit
	}
	if err = w.add(&current); err != nil {
		return err
	}
	for {
		names, e := f.Readdirnames(128)
		if e == io.EOF {
			return nil
		}
		if e != nil {
			// On Linux getdents can return ENOENT on an open directory
			// concurrently unlinked by a compiler. It can no longer have children.
			if errors.Is(e, unix.ENOENT) && unix.Fstat(fd, &current) == nil && current.Nlink == 0 {
				return nil
			}
			return e
		}
		for _, name := range names {
			w.remaining--
			if w.remaining < 0 {
				return ErrLimit
			}
			var st unix.Stat_t
			e = unix.Fstatat(fd, name, &st, unix.AT_SYMLINK_NOFOLLOW)
			if errors.Is(e, unix.ENOENT) {
				continue
			}
			if e != nil {
				return e
			}
			if st.Mode&unix.S_IFMT != unix.S_IFDIR {
				if e = w.add(&st); e != nil {
					return e
				}
				continue
			}
			child, e := unix.Openat(fd, name, directoryFlags, 0)
			if errors.Is(e, unix.ENOENT) {
				continue
			}
			if e != nil {
				return e
			}
			if e = w.directory(child, st.Ino); e != nil {
				// A compiler may remove a directory even after openat.
				// Confirm that the name is gone before accepting that race.
				if errors.Is(e, unix.ENOENT) && errors.Is(unix.Fstatat(fd, name, &st, unix.AT_SYMLINK_NOFOLLOW), unix.ENOENT) {
					continue
				}
				return e
			}
		}
	}
}
