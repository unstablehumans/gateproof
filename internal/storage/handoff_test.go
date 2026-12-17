package storage

import (
	"errors"
	"testing"
)

func TestHandoff(t *testing.T) {
	dir := t.TempDir()
	b, err := New(dir, 2, 512<<20)
	if err != nil {
		t.Fatal(err)
	}
	c := b.NewCharge()
	if err = c.Add(96 << 20); err != nil {
		t.Fatal(err)
	}
	h, err := b.Freeze()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = b.Freeze(); err == nil {
		t.Fatal("duplicate handoff")
	}
	child, err := Resume(dir, 2, h)
	if err != nil {
		t.Fatal(err)
	}
	if err = child.ReserveCaches(); err != nil {
		t.Fatal(err)
	}
	if child.Capacity(Growth) != 1 {
		t.Fatal("snapshot charge lost or duplicated")
	}
	h.Margin = 0
	if _, err = Resume(dir, 2, h); !errors.Is(err, ErrLimit) {
		t.Fatal(err)
	}
}
