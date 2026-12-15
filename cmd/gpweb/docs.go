//go:build darwin || linux

package main

import (
	"crypto/sha256"
	"encoding/base64"
	"os"
	"regexp"
	"strings"

	"github.com/unstablehumans/gateproof/internal/source"
)

// Only Docusaurus and Pagefind output belongs on the application's origin.
// In particular, an arbitrary JSON policy or script must not be served.
var docTypes = []struct {
	path *regexp.Regexp
	mime string
}{
	{regexp.MustCompile(`^(ru/)?([a-z0-9-]+/index|index|404)\.html$`), "text/html; charset=utf-8"},
	{regexp.MustCompile(`^(ru/)?mark\.svg$`), "image/svg+xml"},
	{regexp.MustCompile(`^(ru/)?assets/images/[a-zA-Z0-9_-]+\.png$`), "image/png"},
	{regexp.MustCompile(`^(ru/)?assets/css/styles\.[a-f0-9]+\.css$`), "text/css; charset=utf-8"},
	{regexp.MustCompile(`^(ru/)?assets/js/[a-zA-Z0-9~_-]+\.[a-f0-9]+\.js$`), "text/javascript; charset=utf-8"},
	{regexp.MustCompile(`^(ru/)?assets/js/[a-zA-Z0-9~_-]+\.[a-f0-9]+\.js\.LICENSE\.txt$`), "text/plain; charset=utf-8"},
	{regexp.MustCompile(`^pagefind/pagefind(-[a-z-]+)?\.js$`), "text/javascript; charset=utf-8"},
	{regexp.MustCompile(`^pagefind/pagefind-[a-z-]+\.css$`), "text/css; charset=utf-8"},
	{regexp.MustCompile(`^pagefind/(pagefind-entry|segments)\.json$`), "application/json"},
	{regexp.MustCompile(`^pagefind/(wasm\.[a-z]+\.pagefind|pagefind\.\w+\.pf_meta|index/\w+\.pf_index|fragment/\w+\.pf_fragment)$`), "application/octet-stream"},
}

func docType(path string) string {
	for _, t := range docTypes {
		if t.path.MatchString(path) {
			return t.mime
		}
	}
	return ""
}

var inlineScript = regexp.MustCompile(`(?s)<script(?: data-rh="true")?>(.*?)</script>`)

// Allow the static theme bootstrap and base URL check by hash. Pagefind
// runs a local worker and compiles WebAssembly in the browser.
func docPolicy(html []byte) (string, error) {
	// Bound the number of hashes in each response header.
	const maxScripts = 8
	scripts := inlineScript.FindAllSubmatch(html, maxScripts+1)
	if len(scripts) > maxScripts {
		return "", source.ErrUnsafe
	}
	policy := shellPolicy + "; style-src 'self' 'unsafe-inline'; img-src 'self' data:; worker-src 'self'; script-src 'self'"
	for _, script := range scripts {
		hash := sha256.Sum256(script[1])
		policy += " 'sha256-" + base64.StdEncoding.EncodeToString(hash[:]) + "'"
	}
	return policy, nil
}

type docBundle struct {
	files   map[string]asset
	entries int
	bytes   int
}

func loadDocs(root *os.Root, files map[string]asset) error {
	docs := docBundle{files: files}
	if err := docs.loadDirectory(root, "docs", "", 0); err != nil {
		return err
	}
	if files["/docs/"].data == nil || files["/docs/ru/"].data == nil {
		return source.ErrUnsafe
	}
	return nil
}

func (b *docBundle) loadDirectory(parent *os.Root, name, prefix string, depth int) error {
	const maxEntries = 1024
	info, err := parent.Lstat(name)
	if err != nil || !info.IsDir() || depth > 3 {
		return source.ErrUnsafe
	}
	dir, err := parent.OpenRoot(name)
	if err != nil {
		return err
	}
	defer func() { _ = dir.Close() }()
	entries, err := names(dir, maxEntries-b.entries+1)
	if err != nil || len(entries) == 0 || len(entries)+b.entries > maxEntries {
		return source.ErrUnsafe
	}
	b.entries += len(entries)
	for _, entry := range entries {
		child, err := dir.Lstat(entry)
		if err != nil {
			return err
		}
		if child.IsDir() {
			if err := b.loadDirectory(dir, entry, prefix+entry+"/", depth+1); err != nil {
				return err
			}
			continue
		}
		path := prefix + entry
		mime := docType(path)
		if mime == "" {
			return source.ErrUnsafe
		}
		data, err := readAsset(dir, entry)
		if err != nil {
			return err
		}
		b.bytes += len(data)
		if b.bytes > 32<<20 {
			return source.ErrUnsafe
		}
		file := asset{data: data, mime: mime}
		if path == "pagefind/pagefind-worker.js" {
			file.policy = shellPolicy + "; script-src 'self' 'wasm-unsafe-eval'"
		} else if strings.HasSuffix(path, ".html") {
			file.policy, err = docPolicy(data)
			if err != nil {
				return err
			}
		}
		b.files["/docs/"+path] = file
		if entry == "index.html" {
			b.files["/docs/"+prefix] = file
		}
	}
	return nil
}
