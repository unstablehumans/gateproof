// Package lease coordinates access to private assessment storage.
package lease

import (
	"context"
	"errors"
	"os"
	"time"
)

// Own takes a nonblocking exclusive lease on an opened directory.
func Own(dir string) (*os.File, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	file, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	if err = lock(file); err != nil {
		_ = file.Close()
		return nil, err
	}
	return file, nil
}

// Wait drains inherited lease holders before removal.
func Wait(ctx context.Context, dir string) (*os.File, error) {
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		f, err := Own(dir)
		if !errors.Is(err, errLeaseHeld) {
			return f, err
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-tick.C:
		}
	}
}

var errLeaseHeld = errors.New("lease: directory held")
