//go:build unix

package source_test

import (
	"os"
	"syscall"
	"testing"

	"github.com/unstablehumans/gateproof/internal/source"
)

func TestFIFOExcluded(t *testing.T) {
	dir := t.TempDir()
	if err := syscall.Mkfifo(dir+"/pipe", 0600); err != nil {
		t.Fatal(err)
	}
	got, err := (source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}).Capture(t.Context())
	t.Cleanup(func() {
		if e := got.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil || len(source.FixtureFiles(t, got)) != 0 {
		t.Fatal(got, err)
	}
}

func TestHardLinkedCredentialExcluded(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, ".env", "gp-synthetic")
	if err := os.Link(dir+"/.env", dir+"/selected.go"); err != nil {
		t.Fatal(err)
	}
	snap, err := (source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}).Capture(t.Context())
	t.Cleanup(func() {
		if e := snap.Close(); e != nil {
			t.Error(e)
		}
	})
	if err == nil && len(source.FixtureFiles(t, snap)) != 0 {
		t.Fatal("captured a hard-linked credential")
	}
}
