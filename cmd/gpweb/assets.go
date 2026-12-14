//go:build darwin || linux

package main

import (
	"bytes"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"

	"github.com/unstablehumans/gateproof/internal/source"
)

type asset struct {
	data []byte
	mime string
}

func readAsset(dir *os.Root, name string) ([]byte, error) {
	const maxSize = 4 << 20
	info, err := dir.Lstat(name)
	if err != nil || !info.Mode().IsRegular() || info.Sys().(*syscall.Stat_t).Nlink != 1 || info.Size() < 1 || info.Size() > maxSize {
		return nil, source.ErrUnsafe
	}
	file, err := dir.OpenFile(name, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()
	if err != nil || !os.SameFile(info, opened) || opened.Sys().(*syscall.Stat_t).Nlink != 1 {
		return nil, source.ErrUnsafe
	}
	data, err := io.ReadAll(io.LimitReader(file, maxSize+1))
	if err != nil || int64(len(data)) != info.Size() {
		return nil, source.ErrUnsafe
	}
	return data, nil
}

// loadBundle snapshots the trusted Vite output once, before accepting requests.
// Limit both directory enumeration and reads. No request reaches the filesystem.
func loadBundle(path string) (map[string]asset, error) {
	info, err := os.Lstat(filepath.Clean(path))
	if !filepath.IsAbs(path) || err != nil || !info.IsDir() {
		return nil, source.ErrUnsafe
	}
	root, err := os.OpenRoot(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	top, err := names(root)
	if err != nil || len(top) != 2 {
		return nil, source.ErrUnsafe
	}
	index, err := readAsset(root, "index.html")
	if err != nil {
		return nil, err
	}
	files := map[string]asset{"/": {index, "text/html; charset=utf-8"}}
	files["/index.html"] = files["/"]
	sub, err := root.Lstat("assets")
	if err != nil || !sub.IsDir() {
		return nil, source.ErrUnsafe
	}
	dir, err := root.OpenRoot("assets")
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()
	entries, err := names(dir)
	if err != nil || len(entries) != 2 {
		return nil, source.ErrUnsafe
	}
	allowed := map[string]string{".js": "text/javascript; charset=utf-8", ".css": "text/css; charset=utf-8"}
	pattern := regexp.MustCompile(`^index-[A-Za-z0-9_-]{8}\.(js|css)$`)
	for _, name := range entries {
		path := "/assets/" + name
		ext := filepath.Ext(name)
		if !pattern.MatchString(name) || allowed[ext] == "" || !bytes.Contains(index, []byte(`"`+path+`"`)) {
			return nil, source.ErrUnsafe
		}
		data, err := readAsset(dir, name)
		if err != nil {
			return nil, err
		}
		files[path] = asset{data, allowed[ext]}
		delete(allowed, ext)
	}
	return files, nil
}

func names(root *os.Root) ([]string, error) {
	dir, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	defer func() { _ = dir.Close() }()
	return dir.Readdirnames(3)
}

func application(p policy, api http.Handler) (http.Handler, error) {
	if p.Assets == "" {
		return api, nil
	}
	files, err := loadBundle(p.Assets)
	if err != nil {
		return nil, err
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			api.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; object-src 'none'; form-action 'none'")
		if r.Host != p.Address {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		if r.Method != "GET" && r.Method != "HEAD" {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		file, ok := files[r.URL.EscapedPath()]
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", file.mime)
		if r.Method == "GET" {
			_, _ = w.Write(file.data)
		}
	}), nil
}
