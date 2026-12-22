package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestReplace(t *testing.T) {
	for _, kind := range []string{"success", "locked", "staging", "stale", "cancel", "http", "missing", "duplicate", "truncated", "bad", "changed", "symlink", "hardlink", "other", "readonly", "root", "foreign", "rename"} {
		t.Run(kind, func(t *testing.T) {
			if os.Geteuid() == 0 && kind != "root" && kind != "foreign" && kind != "other" {
				t.Skip("exercising replacement requires an unprivileged user")
			}
			home := t.TempDir()
			dir := filepath.Join(home, ".local", "bin")
			dest := filepath.Join(dir, "gateproof")
			must := func(err error) {
				t.Helper()
				if err != nil {
					t.Fatal(err)
				}
			}
			must(os.MkdirAll(dir, 0700))
			root, err := os.OpenRoot(dir)
			must(err)
			defer func() { must(root.Close()) }()
			if kind == "staging" {
				defer func() { must(root.Chmod(".", 0700)) }()
			}
			must(root.WriteFile("gateproof", []byte("old"), 0600))
			must(root.Chmod("gateproof", 0700))
			running, err := root.Stat("gateproof")
			must(err)
			uid := os.Geteuid()
			exe := dest
			rename := (*os.Root).Rename
			switch kind {
			case "locked":
				lock, err := root.Open(".")
				must(err)
				defer func() { must(lock.Close()) }()
				must(unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB))
			case "stale":
				// The path can remain identical on macOS after another update
				// replaced the running binary while GitHub discovery was in flight.
				must(os.Rename(dest, filepath.Join(home, "original")))
				must(root.WriteFile("gateproof", []byte("other"), 0600))
				must(root.Chmod("gateproof", 0700))
			case "root":
				uid = 0
			case "foreign":
				uid++
			case "other":
				exe = "/other/gateproof"
			case "readonly":
				must(root.Chmod("gateproof", 0500))
			case "hardlink":
				must(os.Link(dest, filepath.Join(home, "linked")))
			case "symlink":
				must(os.Rename(dest, filepath.Join(home, "linked")))
				must(os.Symlink(filepath.Join(home, "linked"), dest))
			case "rename":
				rename = func(*os.Root, string, string) error { return os.ErrPermission }
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			asset := "gateproof_" + runtime.GOOS + "_" + runtime.GOARCH
			entry := fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte("new")), asset)
			client := &http.Client{Transport: fixtureTransport(func(r *http.Request) (*http.Response, error) {
				if kind == "stale" || kind == "locked" {
					t.Fatal("stale process requested an asset")
				}
				if kind == "http" {
					resp := response("")
					resp.StatusCode = 404
					return resp, nil
				}
				if strings.HasSuffix(r.URL.Path, "/SHA256SUMS") {
					switch kind {
					case "staging":
						// Revoke write access between the initial checks and O_EXCL.
						must(root.Chmod(".", 0500))
					case "missing":
						return response(""), nil
					case "duplicate":
						return response(entry + entry), nil
					case "bad":
						return response("bad  " + asset), nil
					}
					return response(entry), nil
				}
				if kind == "staging" {
					t.Fatal("download started despite staging failure")
				}
				if r.URL.String() != "https://github.com/unstablehumans/gateproof/releases/download/v1.0.1/"+asset {
					t.Fatal(r.URL)
				}
				switch kind {
				case "cancel":
					cancel()
				case "truncated":
					return response("ne"), nil
				case "changed":
					must(os.Rename(dest, filepath.Join(home, "original")))
					must(root.WriteFile("gateproof", []byte("other"), 0600))
				}
				return response("new"), nil
			})}
			inst := installation{home, exe, uid, running}
			err = inst.replace(ctx, client, "v1.0.1", rename)
			if (err == nil) != (kind == "success") {
				t.Fatalf("unexpected result %v", err)
			}
			want := "old"
			switch kind {
			case "success":
				want = "new"
			case "changed", "stale":
				want = "other"
			}
			if kind == "symlink" {
				target, err := os.Readlink(dest)
				must(err)
				if target != filepath.Join(home, "linked") {
					t.Fatal(target)
				}
				return
			}
			got, err := root.ReadFile("gateproof")
			must(err)
			if string(got) != want {
				t.Fatal(string(got))
			}
			files, err := os.ReadDir(dir)
			must(err)
			if len(files) != 1 {
				t.Fatal(files)
			}
		})
	}
}
