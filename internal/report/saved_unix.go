//go:build unix

package report

import "syscall"

// A path may be replaced by a FIFO or a symlink after Lstat.
const savedOpenFlags = syscall.O_NONBLOCK | syscall.O_NOFOLLOW
