//go:build unix

package report

import (
	"os"
	"syscall"
	"testing"
	"time"
)

func TestSavedFileReplacedBeforeOpen(t *testing.T) {
	for _, kind := range []string{"fifo", "symlink"} {
		t.Run(kind, func(t *testing.T) {
			data, err := os.ReadFile("testdata/saved/v1.json")
			if err != nil {
				t.Fatal(err)
			}
			dir, err := os.OpenRoot(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = dir.Close() }()
			path := dir.Name() + "/saved.json"
			if err := dir.WriteFile("saved.json", data, 0600); err != nil {
				t.Fatal(err)
			}
			info, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(path, path+".old"); err != nil {
				t.Fatal(err)
			}
			if kind == "fifo" {
				err = syscall.Mkfifo(path, 0600)
			} else {
				// SameFile alone cannot reject a link back to the original.
				err = os.Symlink(path+".old", path)
			}
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() { _, err := readSaved(path, info); done <- err }()
			select {
			case err := <-done:
				if err == nil {
					t.Fatal("opened replacement")
				}
			case <-time.After(time.Second):
				// Release a blocked reader if the nonblocking flag regresses.
				if kind == "fifo" {
					if f, err := dir.OpenFile("saved.json", os.O_WRONLY|syscall.O_NONBLOCK, 0); err == nil {
						_ = f.Close()
					}
				}
				t.Fatal("blocked while opening replacement")
			}
		})
	}
}
