//go:build !linux && !darwin

package storage

import "os"

func volume(string) (int64, int64, int64)                     { return -1, -1, -1 }
func allocated(os.FileInfo, int64) int64                      { return -1 }
func measurePinned(string, os.FileInfo, int64) (int64, error) { return 0, ErrLimit }
