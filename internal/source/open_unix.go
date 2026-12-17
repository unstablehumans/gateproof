//go:build unix

package source

import (
	"fmt"
	"os"
	"syscall"
)

// Avoid blocking if a regular file is replaced with a FIFO.
const nonblock = syscall.O_NONBLOCK | syscall.O_NOFOLLOW

func singleLink(_ *os.File, info os.FileInfo) bool {
	stat, ok := info.Sys().(*syscall.Stat_t)
	return ok && stat.Nlink == 1
}

func identity(info os.FileInfo) string {
	s := info.Sys().(*syscall.Stat_t)
	return fmt.Sprintf("%d:%d", s.Dev, s.Ino)
}
