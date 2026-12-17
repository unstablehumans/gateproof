package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/storage"
)

func TestScanBudgetBeforeAcquisition(t *testing.T) {
	parent, checkout, cache := t.TempDir(), t.TempDir(), t.TempDir()
	t.Setenv("TMPDIR", parent)
	t.Setenv("GOCACHE", cache)
	t.Setenv("GOMODCACHE", t.TempDir())
	for _, dir := range []string{checkout, cache} {
		if err := os.WriteFile(filepath.Join(dir, "marker"), []byte("trusted fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{{checkout}, {"--trust-remote", "https://git.example.test/team/project.git"}} {
		for locale, diagnostic := range map[string]string{"en": "Free space", "ru": "Освободите место"} {
			b, err := storage.New(parent, 1, storage.Margin+1)
			if err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			err = executeScan(t, storage.WithBudget(t.Context(), b), &out, &stderr, append([]string{"scan", "--locale", locale, "--format", "json"}, args...)...)
			var doc struct {
				State      string
				Incomplete bool
			}
			if exitCodeOf(t, err) != 4 || json.Unmarshal(out.Bytes(), &doc) != nil || doc.State != "FAILED" || !doc.Incomplete || !strings.Contains(stderr.String(), diagnostic) || strings.Contains(out.String()+stderr.String(), parent) {
				t.Fatalf("out=%s stderr=%s err=%v", out.String(), stderr.String(), err)
			}
		}
	}
	for _, dir := range []string{checkout, cache} {
		data, err := fs.ReadFile(os.DirFS(dir), "marker")
		if err != nil || string(data) != "trusted fixture" {
			t.Fatal(err)
		}
	}
	if entries, e := os.ReadDir(parent); e != nil || len(entries) != 0 {
		t.Fatal(entries, e)
	}
}
