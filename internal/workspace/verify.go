package workspace

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

// ErrInputChanged indicates that the expected regular file set or bytes differ.
var ErrInputChanged = errors.New("workspace: project inputs changed")

// Verify compares the captured files and disjoint planned additions with
// the current workspace, retaining only path metadata and fixed buffers.
func Verify(ctx context.Context, w *language.Workspace, base domain.Snapshot, added map[string][]byte) error {
	return verify(ctx, w, base.WalkIndependent, added)
}

func verify(ctx context.Context, w *language.Workspace, base fileWalk, added map[string][]byte) error {
	root, err := w.OpenRoot()
	if err != nil {
		return err
	}
	return errors.Join(withWorkspaceRoot(w, root, func() error {
		return verifyInputs(ctx, root, base, added)
	}), root.Close())
}

func verifyInputs(ctx context.Context, root *os.Root, base fileWalk, added map[string][]byte) error {
	var mu sync.Mutex
	expected := make(map[string]os.FileInfo, len(added))
	buffers := sync.Pool{New: func() any { return new([2][chunkSize]byte) }}
	compare := func(name string, size int64, want io.Reader) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == "." || !domain.ValidPath(name) || size < 0 {
			return ErrInputChanged
		}
		// Open and compare each stream once. The checked directory pass below
		// binds every opened inode to its exact, link-free path and rejects extras.
		f, err := root.OpenFile(name, os.O_RDONLY|readFlags, 0)
		if err != nil {
			return fmt.Errorf("verify %q: %w", name, err)
		}
		info, err := f.Stat()
		if err != nil || !info.Mode().IsRegular() || hasMultipleLinks(info) || info.Size() != size {
			return errors.Join(ErrInputChanged, f.Close())
		}
		mu.Lock()
		_, exists := expected[name]
		expected[name] = info
		mu.Unlock()
		if exists {
			return errors.Join(ErrInputChanged, f.Close())
		}
		buf := buffers.Get().(*[2][chunkSize]byte)
		err = compareInput(ctx, want, f, size, buf[0][:], buf[1][:])
		buffers.Put(buf)
		return errors.Join(err, f.Close())
	}
	if err := base(ctx, compare); err != nil {
		return err
	}
	for name, payload := range added {
		if err := compare(name, int64(len(payload)), bytes.NewReader(payload)); err != nil {
			return err
		}
	}
	err := walkDirectory(ctx, root, ".", func(_ *os.Root, _, name string, info os.FileInfo) error {
		if before, ok := expected[name]; !ok || !os.SameFile(before, info) || before.Size() != info.Size() || !before.ModTime().Equal(info.ModTime()) {
			return ErrInputChanged
		}
		delete(expected, name)
		return nil
	})
	if err != nil {
		return err
	}
	if len(expected) != 0 {
		return ErrInputChanged
	}
	return nil
}

func compareInput(ctx context.Context, want, current io.Reader, size int64, wantBuf, currentBuf []byte) error {
	for size > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		chunkSize := min(int64(len(wantBuf)), size)
		wantChunk, currentChunk := wantBuf[:chunkSize], currentBuf[:chunkSize]
		if _, err := io.ReadFull(want, wantChunk); err != nil {
			return err
		}
		if _, err := io.ReadFull(current, currentChunk); err != nil {
			return errors.Join(ErrInputChanged, err)
		}
		if !bytes.Equal(wantChunk, currentChunk) {
			return ErrInputChanged
		}
		size -= chunkSize
	}
	return errors.Join(checkEOF(ctx, want), checkEOF(ctx, current))
}
