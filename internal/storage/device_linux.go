package storage

func syscallDevice(dev int64) uint64 {
	if dev < 0 {
		return 0
	}
	return uint64(dev)
}
