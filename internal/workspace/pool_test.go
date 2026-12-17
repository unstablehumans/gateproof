package workspace

import (
	"context"
	"errors"
	"github.com/unstablehumans/gateproof/internal/storage"
	"os"
	"testing"
	"time"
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
