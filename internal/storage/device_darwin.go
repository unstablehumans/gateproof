package storage

import "math"

func syscallDevice(dev int64) int32 {
	if dev < 0 || dev > math.MaxInt32 {
		return -1
	}
	return int32(dev)
}
