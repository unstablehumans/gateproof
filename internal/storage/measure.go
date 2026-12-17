package storage

import (
	"fmt"
	"os"
)

func measure(path string, device int64) (int64, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, err
	}
	return measurePinned(path, info, device)
}

func (c *Charge) ObserveCommand(tree string, treeID os.FileInfo, scratch string, scratchID os.FileInfo) error {
	n, err := measurePinned(tree, treeID, c.b.device)
	if err != nil {
		return c.b.Fail(fmt.Errorf("%w: command workspace measurement", ErrLimit))
	}
	extra, err := measurePinned(scratch, scratchID, c.b.device)
	if err != nil || extra > Maximum-n {
		return c.b.Fail(fmt.Errorf("%w: command scratch measurement", ErrLimit))
	}
	return c.update(n + extra)
}

type pinnedDirectory struct {
	path string
	info os.FileInfo
}

// BeginDirectory closes the gap between mkdir and identity registration.
// Only metadata creation holds this lock. Streaming and teardown run outside it.
func (c *Charge) BeginDirectory() func(string, os.FileInfo) {
	if c == nil {
		return func(string, os.FileInfo) {}
	}
	c.b.pinning.Lock()
	return func(path string, id os.FileInfo) {
		if id != nil {
			c.roots = append(c.roots, pinnedDirectory{path, id})
		}
		c.b.pinning.Unlock()
	}
}

// FreezeRoots keeps the last charge while the directories are being removed.
func (c *Charge) FreezeRoots() {
	if c == nil {
		return
	}
	c.b.pinning.Lock()
	c.roots = nil
	c.b.pinning.Unlock()
}

func (c *Charge) measureRoots() (int64, error) {
	var total int64
	for _, root := range c.roots {
		n, err := measurePinned(root.path, root.info, c.b.device)
		if err != nil || n > Maximum-total {
			return 0, ErrLimit
		}
		total += n
	}
	return total, nil
}
