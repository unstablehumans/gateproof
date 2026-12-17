package workspace

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/storage"
)

func TestOneSlotTransfer(t *testing.T) {
	parent := t.TempDir()
	m, err := New(parent, "")
	if err != nil {
		t.Fatal(err)
	}
	b, err := storage.New(parent, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	m.Bind(b)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	w, err := m.Create(ctx, map[string][]byte{"file": []byte("clean")})
	if err != nil {
		t.Fatal(err)
	}
	old := w.Root()
	command, restore, err := m.Transfer(ctx, w)
	if err != nil {
		t.Fatal(err)
	}
	if command.Root() != old || w.Root() != "" {
		t.Fatal("not exclusive")
	}
	if err = command.WriteFile("file", []byte("edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = restore(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(old); !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	if data, e := w.ReadFile("file"); e != nil || string(data) != "clean" {
		t.Fatal(e)
	}
	if err = w.WriteFile("file", []byte("drift"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = m.Transfer(ctx, w); err == nil {
		t.Fatal("accepted drift")
	}
	if err = m.Release(ctx, w); err != nil {
		t.Fatal(err)
	}
	if err = m.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestPoolRetiresFailedDisposal(t *testing.T) {
	parent := t.TempDir()
	b, err := storage.New(parent, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	m, _, err := NewBoundAssessment(parent, "", b)
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	l := m.lookup(w)
	original := m.remove
	m.remove = func(string, os.FileInfo) error { return errors.New("synthetic") }
	if err = m.Release(t.Context(), w); err == nil {
		t.Fatal("missing failure")
	}
	if _, err = m.Create(t.Context(), nil); !errors.Is(err, storage.ErrLimit) {
		t.Fatal(err)
	}
	m.remove = original
	if err = m.Release(t.Context(), w); err != nil {
		t.Fatal(err)
	}
	if l.charge.Size() == 0 {
		t.Fatal("retired charge was recycled")
	}
	if err = m.Close(); err != nil {
		t.Fatal(err)
	}
}
func TestPoolSlowRemoval(t *testing.T) {
	parent := t.TempDir()
	b, err := storage.New(parent, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	m, _, err := NewBoundAssessment(parent, "", b)
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	original := m.remove
	start, finish := make(chan struct{}), make(chan struct{})
	m.remove = func(path string, id os.FileInfo) error { close(start); <-finish; return original(path, id) }
	done := make(chan error, 1)
	go func() { done <- m.Release(t.Context(), w) }()
	<-start
	if b.Capacity(1) != 0 {
		t.Fatal("slot released before removal")
	}
	close(finish)
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	m.remove = original
	if b.Capacity(1) != 1 {
		t.Fatal("slot leaked")
	}
	if err = m.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestTransferPreservesOperationalCause(t *testing.T) {
	parent := t.TempDir()
	b, err := storage.New(parent, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	m, _, err := NewBoundAssessment(parent, "", b)
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancelCause(t.Context())
	defer cancel(nil)
	_, restore, err := m.Transfer(ctx, w)
	if err != nil {
		t.Fatal(err)
	}
	cause := errors.New("output overflow")
	cancel(cause)
	if err = restore(t.Context()); !errors.Is(err, cause) || errors.Is(err, context.Canceled) {
		t.Fatalf("lost operational cause: %v", err)
	}
	if w.Root() != "" {
		t.Fatal("failed handoff restored access")
	}
	if err = m.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestAssessmentInSharedTempParent(t *testing.T) {
	parent := t.TempDir()
	checkout := filepath.Join(parent, "checkout")
	if err := os.Mkdir(checkout, 0700); err != nil {
		t.Fatal(err)
	}
	b, err := storage.New(parent, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	m, dir, err := NewBoundAssessment(parent, checkout, b)
	if err != nil {
		t.Fatal(err)
	}
	if CheckCache(checkout, dir) != nil {
		t.Fatal(dir)
	}
	if err = m.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(checkout); err != nil {
		t.Fatal(err)
	}
	if _, _, err = NewBoundAssessment(checkout, checkout, b); !errors.Is(err, ErrStorage) {
		t.Fatal(err)
	}
}
