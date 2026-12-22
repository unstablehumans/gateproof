//go:build linux || darwin

package usage

import (
	"context"
	"errors"
	"io"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

const directoryOpen = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK

type linked struct {
	remaining uint64
	bytes     int64
	counter   *int64
}
type diskWalk struct {
	details     Breakdown
	volume      *syscall.Stat_t
	remaining   int
	total       int64
	directories map[uint64]bool
	links       map[uint64]linked
}

// occupied walks pinned assessment roots only. Admission measurements have
// different error and hard-link semantics, so never use them as a fallback.
func occupied(ctx context.Context, roots map[string]root) (int64, *Breakdown, error) {
	w := diskWalk{remaining: 1000000, directories: make(map[uint64]bool), links: make(map[uint64]linked)}
	for path, r := range roots {
		info := r.info
		if err := ctx.Err(); err != nil {
			return 0, nil, err
		}
		if info == nil || !info.IsDir() {
			return 0, nil, errObservation
		}
		st, ok := info.Sys().(*syscall.Stat_t)
		if !ok {
			return 0, nil, errObservation
		}
		if len(w.directories) == 0 {
			w.volume = st
		}
		fd, err := unix.Open(path, directoryOpen, 0)
		if err != nil {
			return 0, nil, err
		}
		if err := w.walk(ctx, fd, st.Ino, 0, r.layout); err != nil {
			return 0, nil, err
		}
	}
	for _, link := range w.links {
		if link.remaining != 0 {
			return 0, nil, errObservation
		}
	}
	for path, r := range roots {
		info := r.info
		if err := ctx.Err(); err != nil {
			return 0, nil, err
		}
		current, err := os.Lstat(path)
		if err != nil || !os.SameFile(info, current) {
			return 0, nil, errObservation
		}
	}
	// Detach the published counters from the walk and its inode maps.
	details := w.details
	return w.total, &details, nil
}

func (w *diskWalk) count(st *unix.Stat_t, r role) error {
	if st.Dev != w.volume.Dev || st.Nlink == 0 {
		return errObservation
	}
	counter := w.details.counter(r)
	multi := st.Mode&unix.S_IFMT != unix.S_IFDIR && st.Nlink > 1
	if multi {
		if link, seen := w.links[st.Ino]; seen {
			if link.remaining == 0 {
				return errObservation
			}
			// Move the original charge exactly once even with three or more aliases.
			if link.counter != counter && link.counter != &w.details.OtherBytes {
				*link.counter -= link.bytes
				link.counter = &w.details.OtherBytes
				*link.counter += link.bytes
			}
			link.remaining--
			w.links[st.Ino] = link
			return nil
		}
	}
	if st.Blocks < 0 || st.Blocks > (1<<53-1-w.total)/512 {
		return errObservation
	}
	n := st.Blocks * 512
	if multi {
		w.links[st.Ino] = linked{remaining: uint64(st.Nlink) - 1, bytes: n, counter: counter}
	}
	w.total += n
	*counter += n
	return nil
}

func (w *diskWalk) walk(ctx context.Context, fd int, ino uint64, depth int, layout Layout) (err error) {
	f := os.NewFile(uintptr(fd), "usage")
	defer func() { err = errors.Join(err, f.Close()) }()
	if depth > 256 {
		return errObservation
	}
	var current unix.Stat_t
	if err := unix.Fstat(fd, &current); err != nil {
		return err
	}
	if current.Ino != ino || current.Dev != w.volume.Dev {
		return errObservation
	}
	if w.directories[ino] {
		return nil
	}
	w.directories[ino] = true
	if err := w.count(&current, layout.boundary); err != nil {
		return err
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		names, err := f.Readdirnames(128)
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		w.remaining -= len(names)
		if w.remaining < 0 {
			return errObservation
		}
		for _, name := range names {
			var st unix.Stat_t
			if err := unix.Fstatat(fd, name, &st, unix.AT_SYMLINK_NOFOLLOW); err != nil {
				return err
			}
			if st.Mode&unix.S_IFMT != unix.S_IFDIR {
				if err := w.count(&st, layout.child(name, false).boundary); err != nil {
					return err
				}
				continue
			}
			child, err := unix.Openat(fd, name, directoryOpen, 0)
			if err != nil {
				return err
			}
			if err := w.walk(ctx, child, st.Ino, depth+1, layout.child(name, true)); err != nil {
				return err
			}
		}
	}
}
