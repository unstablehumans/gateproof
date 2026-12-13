//go:build !unix && !windows

package source

import "os"

const nonblock = 0

func singleLink(*os.File, os.FileInfo) bool { return false }
