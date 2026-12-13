package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestScanSourceCapturesSourcesWithoutSensitiveStores(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		".gateproof.yaml": "version: 1\n",
		"lib.go":          "package x\n",
		".env":            "TOKEN=short\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	snapshot, err := scanSource(dir).Capture(context.Background())
	if err != nil {
		t.Fatalf("Capture failed: %v", err)
	}
	if _, ok := snapshot.Files["lib.go"]; !ok {
		t.Errorf("snapshot misses lib.go: %v", snapshot.Files)
	}
	if _, ok := snapshot.Files[".env"]; ok {
		t.Error("snapshot captured the sensitive .env store")
	}
	if _, ok := snapshot.Files[".gateproof.yaml"]; !ok {
		t.Error("snapshot misses the root configuration")
	}
}
