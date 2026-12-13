//go:build unix

package source

import (
	"os"
	"syscall"
)

// Avoid blocking if a regular file is replaced with a FIFO.
const nonblock = syscall.O_NONBLOCK | syscall.O_NOFOLLOW

func singleLink(_ *os.File, info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Nlink == 1
}
