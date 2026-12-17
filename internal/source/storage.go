package source

import (
	"errors"
	"math"
	"os"

	"github.com/unstablehumans/gateproof/internal/storage"
)

// diskError preserves the resource classification without leaking private paths.
func diskError(b *storage.Budget, err, fallback error) error {
	if errors.Is(b.Fail(err), storage.ErrLimit) {
		return storage.ErrLimit
	}
	return fallback
}

func reserveExtent(b *storage.Budget, c *storage.Charge, offset, size int64) error {
	if c == nil {
		return nil
	}
	if size < 0 || size > math.MaxInt64-offset {
		return storage.ErrLimit
	}
	before, err := b.Estimate(offset)
	if err != nil {
		return err
	}
	after, err := b.Estimate(offset + size)
	if err != nil {
		return err
	}
	if before == after {
		return nil
	}
	return c.Add(after - before)
}

type extentWriter struct {
	budget *storage.Budget
	charge *storage.Charge
	file   *os.File
	offset int64
}

func (w *extentWriter) Write(data []byte) (int, error) {
	if err := reserveExtent(w.budget, w.charge, w.offset, int64(len(data))); err != nil {
		return 0, err
	}
	n, err := w.file.Write(data)
	w.offset += int64(n)
	if err != nil {
		return n, diskError(w.budget, err, ErrRead)
	}
	return n, nil
}
