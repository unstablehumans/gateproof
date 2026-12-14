package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/report"
)

func TestBoundSelection(t *testing.T) {
	dir := t.TempDir()
	const doc = `version: 1
locale: ru
selection: {profile: custom, include: {ids: [QLT-001]}}
gates:
  - {name: "probe\nforged", executable: go, args: [version], adapter: text, timeout: 10s, findings: stdout, success: {exit_codes: [1]}, blocking: {exit_codes: [0]}}
`
	for name, content := range map[string]string{"go.mod": "module example.org/project\n\ngo 1.24\n", ".gateproof.yaml": doc} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
	}
	args := []string{"scan", dir, "--format", "json", "--min-prevention-rate", "66.67"}
	for _, tt := range []struct {
		options []string
		want    string
	}{
		{nil, "QLT-001"},
		{[]string{"--profile", "custom", "--include-category", "TLS", "--include-id", "LEAK-002", "--include-id", "TLS-001", "--exclude-id", "TLS-002"}, "LEAK-002,TLS-001,TLS-003"},
	} {
		var out, diag strings.Builder
		if code := execute(append(args, tt.options...), nil, &out, &diag); code != 3 {
			t.Fatalf("code=%d diag=%s", code, diag.String())
		}
		var r report.Report
		if err := json.Unmarshal([]byte(out.String()), &r); err != nil {
			t.Fatal(err)
		}
		var ids []string
		for _, sc := range r.Selection.Inventory {
			ids = append(ids, sc.ID)
		}
		if strings.Join(ids, ",") != tt.want || r.Project.Kind != "local" || r.Threshold == nil || r.Threshold.Confirmed || !strings.Contains(diag.String(), "прокси") || strings.Contains(diag.String(), "\nforged") {
			t.Errorf("ids %v, threshold %v, diagnostic %q", ids, r.Threshold, diag.String())
		}
	}
	for _, args := range [][]string{{"--profile", "custom"}, {"--include-id", "CONC-001"}, {"--exclude-id", "bad"}, {"--min-prevention-rate", "-1"}, {"--ref", "main"}, {"--trust-remote"}, {"--trust-remote=false"}, {"--timeout=0"}, {"--min-prevention-rate", "NaN"}} {
		var out, diag strings.Builder
		if code := execute(append([]string{"scan", dir}, args...), nil, &out, &diag); code != 2 || strings.Contains(diag.String(), "прокси") {
			t.Errorf("args %v: %d %q", args, code, diag.String())
		}
	}
}

func TestRemoteGuard(t *testing.T) {
	for _, args := range [][]string{{"https://private-mark.example/repo"}, {"--trust-remote", "file:///private-mark"}, {"--trust-remote", "https://private-mark@example.org/repo"}, {"--trust-remote", "https://127.0.0.1/private-mark"}} {
		var out, diag strings.Builder
		if code := execute(append([]string{"scan"}, args...), nil, &out, &diag); code != 2 || out.Len() != 0 || strings.Contains(diag.String(), "private-mark") {
			t.Errorf("%v status=%d diag=%q", args, code, diag.String())
		}
	}
}

func TestAmbiguousTargetNamesAndMissingGates(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"go.mod", "nested/go.mod"} {
		if err := os.WriteFile(filepath.Join(root, file), []byte("module example.org/demo\n\ngo 1.24\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, ".gateproof.yaml"), []byte("version: 1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		extra []string
		want  string
	}{{nil, "go:nested"}, {[]string{"--target=go:."}, "gate"}} {
		var diag strings.Builder
		code := execute(append([]string{"scan", root}, tt.extra...), nil, io.Discard, &diag)
		if code != 2 || !strings.Contains(diag.String(), tt.want) || strings.Contains(diag.String(), "Native commands") {
			t.Errorf("status=%d error=%q", code, diag.String())
		}
	}
}
