//go:build linux || darwin

package storage

import (
	"math"
	"os"
	"syscall"
)

func volume(path string) (int64, int64, int64) {
	var fs syscall.Statfs_t
	var st syscall.Stat_t
	if syscall.Statfs(path, &fs) != nil || syscall.Stat(path, &st) != nil || fs.Bsize <= 0 || uint64(fs.Bavail) > math.MaxInt64/uint64(fs.Bsize) {
		return -1, -1, -1
	}
	return int64(fs.Bavail) * int64(fs.Bsize), int64(fs.Bsize), int64(st.Dev) //nolint:gosec // Both factors are bounded by the division above.
}
func allocated(info os.FileInfo, dev int64) int64 {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok || st.Dev != syscallDevice(dev) || st.Blocks < 0 || st.Blocks > math.MaxInt64/512 {
		return -1
	}
	return st.Blocks * 512
}
