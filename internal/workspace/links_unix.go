//go:build linux || darwin

package workspace

import (
	"os"
	"syscall"
)

const readFlags = syscall.O_NOFOLLOW | syscall.O_NONBLOCK

func hasMultipleLinks(info os.FileInfo) bool {
	st, ok := info.Sys().(*syscall.Stat_t)
	return !ok || st.Nlink != 1
}
