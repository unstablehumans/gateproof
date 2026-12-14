//go:build darwin || linux

package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

func bundle(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"index.html", "assets/index-Abc_1234.js", "assets/index-def-1234.css"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name+` "/assets/index-Abc_1234.js" "/assets/index-def-1234.css"`), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestApplication(t *testing.T) {
	p := policy{Address: "127.0.0.1:8080"}
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(418) })
	if handler, err := application(p, api); err != nil || handler == nil {
		t.Fatal(err)
	} else {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest("GET", "http://"+p.Address+"/", nil))
		if w.Code != 418 {
			t.Fatal("expected API only")
		}
	}
	p.Assets = bundle(t)
	h, err := application(p, api)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.RemoveAll(p.Assets); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path, mime string
		code       int
	}{
		{"/", "text/html", 200}, {"/index.html", "text/html", 200}, {"/assets/index-Abc_1234.js", "text/javascript", 200}, {"/assets/index-def-1234.css", "text/css", 200},
		{"/api/v1/session", "", 418}, {"/api/unknown", "", 418}, {"/.env", "", 404}, {"/assets/", "", 404}, {"/assets/../index.html", "", 404}, {"/%69ndex.html", "", 404},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "http://"+p.Address+tc.path, nil))
		if w.Code != tc.code || !strings.HasPrefix(w.Header().Get("Content-Type"), tc.mime) {
			t.Fatalf("%s %d %v", tc.path, w.Code, w.Header())
		}
		if w.Code == 200 && (w.Body.Len() == 0 || w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("X-Content-Type-Options") != "nosniff" || !strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors 'none'")) {
			t.Fatal(w.Header())
		}
	}
	for _, r := range []*http.Request{httptest.NewRequest("GET", "http://other/", nil), httptest.NewRequest("POST", "http://"+p.Address+"/", nil)} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code < 400 {
			t.Fatal(w.Code)
		}
	}
}

func TestRejectUnsafeAssets(t *testing.T) {
	for _, kind := range []string{"relative", "missing", "missing-js", "wrong-hash", "extra", "mock", "link", "hardlink", "directory", "root", "oversize", "empty", "fifo"} {
		t.Run(kind, func(t *testing.T) {
			dir := bundle(t)
			index := filepath.Join(dir, "index.html")
			var err error
			switch kind {
			case "relative":
				dir = "."
			case "missing":
				err = os.Remove(index)
			case "missing-js":
				err = os.Remove(filepath.Join(dir, "assets/index-Abc_1234.js"))
			case "wrong-hash":
				err = os.Rename(filepath.Join(dir, "assets/index-Abc_1234.js"), filepath.Join(dir, "assets/index-Abc_1235.js"))
			case "extra":
				err = os.WriteFile(filepath.Join(dir, ".env"), []byte("private"), 0600)
			case "mock":
				err = os.WriteFile(filepath.Join(dir, "assets/mock.js"), []byte("mock"), 0600)
			case "link", "directory", "root", "hardlink", "fifo":
				target := index
				if kind == "directory" {
					target = filepath.Join(dir, "assets")
				}
				if kind == "root" {
					target = dir
				}
				original := filepath.Join(t.TempDir(), "original")
				if err = os.Rename(target, original); err != nil {
					t.Fatal(err)
				}
				switch kind {
				case "hardlink":
					err = os.Link(original, target)
				case "fifo":
					err = syscall.Mkfifo(target, 0600)
				default:
					err = os.Symlink(original, target)
				}
			case "oversize":
				err = os.Truncate(index, 16<<20)
			case "empty":
				err = os.Truncate(index, 0)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = application(policy{Assets: dir}, http.NotFoundHandler()); err == nil {
				t.Fatal("accepted unsafe assets")
			}
		})
	}
}
