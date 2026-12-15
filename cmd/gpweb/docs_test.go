//go:build darwin || linux

package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withDocs(t *testing.T) string {
	t.Helper()
	dir := bundle(t)
	for _, name := range []string{
		"index.html", "ru/index.html", "ru/assessment/index.html",
		"assets/js/main.01234567.js", "assets/images/demo-12345678.png",
		"pagefind/segments.json", "pagefind/pagefind-worker.js",
		"pagefind/index/en_0123456.pf_index", "pagefind/wasm.en.pagefind",
	} {
		file := filepath.Join(dir, "docs", name)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestDocumentationSnapshot(t *testing.T) {
	p := policy{Assets: withDocs(t), Address: "127.0.0.1:8080"}
	h, err := application(p, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(418) }))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.RemoveAll(p.Assets); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, mime, body string }{
		{"/docs/", "text/html", "index.html"},
		{"/docs/ru/assessment/?interface=web", "text/html", "ru/assessment/index.html"},
		{"/docs/assets/js/main.01234567.js", "text/javascript", "assets/js/main.01234567.js"},
		{"/docs/assets/images/demo-12345678.png", "image/png", "assets/images/demo-12345678.png"},
		{"/docs/pagefind/segments.json", "application/json", "pagefind/segments.json"},
		{"/docs/pagefind/index/en_0123456.pf_index", "application/octet-stream", "pagefind/index/en_0123456.pf_index"},
	} {
		for _, method := range []string{"HEAD", "GET"} {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest(method, "http://"+p.Address+tc.path, nil))
			if w.Code != 200 || !strings.HasPrefix(w.Header().Get("Content-Type"), tc.mime) || w.Header().Get("X-Content-Type-Options") != "nosniff" ||
				(method == "GET" && w.Body.String() != tc.body) || (method == "HEAD" && w.Body.Len() != 0) {
				t.Fatalf("%s %s: %d %v %q", method, tc.path, w.Code, w.Header(), w.Body)
			}
		}
	}
	for _, tc := range []struct {
		method, path string
		code         int
	}{
		{"GET", "/docs/../index.html", 404},
		{"GET", "/docs/%72u/", 404},
		{"GET", "/docs//", 404},
		{"GET", "/docs/pagefind/", 404},
		{"GET", "/docs/missing/", 404},
		{"GET", "/api/docs/", 418},
		{"POST", "/docs/", 405},
		{"GET", "/", 200},
	} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(tc.method, "http://"+p.Address+tc.path, nil))
		if w.Code != tc.code || strings.Contains(w.Header().Get("Content-Security-Policy"), "unsafe") {
			t.Fatalf("%s %d %v", tc.path, w.Code, w.Header())
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://other/docs/", nil))
	if w.Code != 403 {
		t.Fatal(w.Code)
	}
}

func TestRejectUnsafeDocs(t *testing.T) {
	for _, kind := range []string{
		"root-link", "directory-link", "file-link", "hard-link", "extra-root", "dotfile",
		"mock.js", "notes.json", "missing-translation", "deep", "many", "large", "total", "script-flood",
	} {
		t.Run(kind, func(t *testing.T) {
			dir := withDocs(t)
			docs := filepath.Join(dir, "docs")
			index := filepath.Join(docs, "index.html")
			var err error
			switch kind {
			case "root-link":
				tmp := filepath.Join(t.TempDir(), "original")
				if err = os.Rename(docs, tmp); err == nil {
					err = os.Symlink(tmp, docs)
				}
			case "directory-link":
				err = os.Symlink("ru", filepath.Join(docs, "link"))
			case "file-link":
				err = os.Symlink("index.html", filepath.Join(docs, "404.html"))
			case "script-flood":
				err = os.WriteFile(index, []byte(strings.Repeat("<script>1</script>", 100)), 0600)
			case "hard-link":
				err = os.Link(index, filepath.Join(docs, "404.html"))
			case "extra-root":
				err = os.Mkdir(filepath.Join(dir, "other"), 0700)
			case "dotfile":
				err = os.WriteFile(filepath.Join(docs, ".env"), []byte("private"), 0600)
			case "missing-translation":
				err = os.Remove(filepath.Join(docs, "ru/index.html"))
			case "deep":
				err = os.MkdirAll(filepath.Join(docs, strings.Repeat("a/", 10)), 0700)
			case "many":
				for i := 0; i < 1025; i++ {
					if err = os.Mkdir(filepath.Join(docs, fmt.Sprint(i)), 0700); err != nil {
						break
					}
				}
			case "large":
				err = os.Truncate(index, 5<<20)
			case "total":
				for i := 0; i < 9; i++ {
					file := filepath.Join(docs, "assets", "images", fmt.Sprintf("demo-%08d.png", i))
					if err = os.WriteFile(file, nil, 0600); err != nil {
						break
					}
					if err = os.Truncate(file, 4<<20); err != nil {
						break
					}
				}
			default:
				err = os.WriteFile(filepath.Join(docs, kind), []byte("unexpected"), 0600)
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err = application(policy{Assets: dir}, http.NotFoundHandler()); err == nil {
				t.Fatal("accepted unsafe documentation")
			}
		})
	}
}

func TestPagefindWorkerPolicy(t *testing.T) {
	p := policy{Assets: withDocs(t), Address: "127.0.0.1:8080"}
	h, err := application(p, http.NotFoundHandler())
	if err != nil {
		t.Fatal(err)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "http://"+p.Address+"/docs/pagefind/pagefind-worker.js", nil))
	policy := w.Header().Get("Content-Security-Policy")
	if w.Code != 200 || !strings.Contains(policy, "'wasm-unsafe-eval'") || strings.Contains(policy, "'unsafe-eval'") {
		t.Fatal(w.Code, policy)
	}
}
