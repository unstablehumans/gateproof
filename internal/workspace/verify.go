package workspace

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

// ErrInputChanged indicates that the expected regular file set or bytes differ.
var ErrInputChanged = errors.New("workspace: project inputs changed")

// Verify compares the captured files and disjoint planned additions with
// the current workspace, retaining only path metadata and fixed buffers.
func Verify(ctx context.Context, w *language.Workspace, base domain.Snapshot, added map[string][]byte) error {
	return verify(ctx, w, base.Walk, added)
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
	expected := make(map[string]struct{}, len(added))
	wantBuf, currentBuf := make([]byte, chunkSize), make([]byte, chunkSize)
	compare := func(name string, size int64, want io.Reader) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if name == "." || !domain.ValidPath(name) || size < 0 {
			return ErrInputChanged
		}
		if _, exists := expected[name]; exists {
			return ErrInputChanged
		}
		expected[name] = struct{}{}
		err := withPathInput(root, name, func(current io.Reader) error {
			return compareInput(ctx, want, current, size, wantBuf, currentBuf)
		})
		if err != nil {
			return fmt.Errorf("verify %q: %w", name, err)
		}
		return nil
	}
	if err := base(ctx, compare); err != nil {
		return err
	}
	for name, payload := range added {
		if err := compare(name, int64(len(payload)), bytes.NewReader(payload)); err != nil {
			return err
		}
	}
	err := walkDirectory(ctx, root, ".", func(_ *os.Root, _, name string, _ os.FileInfo) error {
		if _, ok := expected[name]; !ok {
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
