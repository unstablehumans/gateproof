package storage

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestObservationRejectsReplacedCommandRoot(t *testing.T) {
	parent := t.TempDir()
	b, e := New(parent, 1, 0)
	if e != nil {
		t.Fatal(e)
	}
	dir := filepath.Join(parent, "scratch")
	if e = os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	info, e := os.Lstat(dir)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Rename(dir, dir+".old"); e != nil {
		t.Fatal(e)
	}
	if e = os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e = measurePinned(dir, info, b.device); !errors.Is(e, ErrLimit) {
		t.Fatal("accepted substituted scratch", e)
	}
}

func TestSamplingTemporaryDirectoryChurn(t *testing.T) {
	parent := t.TempDir()
	b, err := New(parent, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	c := b.NewCharge()
	done := make(chan error, 1)
	go func() {
		for range 200 {
			d, e := os.MkdirTemp(parent, "build-")
			if e != nil {
				done <- e
				return
			}
			if e = os.Mkdir(filepath.Join(d, "pkg"), 0700); e != nil {
				done <- e
				return
			}
			if e = os.RemoveAll(d); e != nil {
				done <- e
				return
			}
		}
		done <- nil
	}()
	for {
		select {
		case e := <-done:
			if e != nil {
				t.Fatal(e)
			}
			return
		default:
			if err = c.Observe(parent); err != nil {
				t.Log("writer result", <-done)
				t.Fatal(err)
			}
		}
	}
}
