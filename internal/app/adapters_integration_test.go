//go:build integration && (darwin || linux)

package app

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

// resolveGitleaks locates the pinned gitleaks: on PATH first, then in
// GOPATH/bin where the pinned tools are installed.
func resolveGitleaks(t *testing.T) string {
	t.Helper()
	output, err := exec.Command("go", "env", "GOPATH").Output()
	if err == nil {
		candidate := filepath.Join(strings.TrimSpace(string(output)), "bin", "gitleaks")
		if _, statErr := os.Stat(candidate); statErr == nil {
			return candidate
		}
	}
	path, err := native.Resolve("gitleaks")
	if err != nil {
		t.Skipf("gitleaks is unavailable: %v", err)
	}
	return path
}

// runIntegrationGate runs one gate through the real native runner and the
// production adapter registry on a synthetic workspace, with the Go
// toolchain exposed on the command PATH like the composition root does.
func runIntegrationGate(t *testing.T, application *App, gate gates.Gate, files map[string][]byte) gates.Result {
	t.Helper()
	manager, root, err := workspace.NewAssessment(t.TempDir(), "")
	if err != nil {
		t.Fatalf("create workspace manager: %v", err)
	}
	executor := &native.Executor{
		Workspaces: manager,
		Scratch:    root,
		Translator: application.translator,
		Policy: native.Policy{
			Trusted: true,
			Warn:    func(string) error { return nil },
			Commands: []native.Command{{
				Program:   gate.Executable,
				Path:      gate.Executable,
				Arguments: gate.Arguments,
			}},
		},
	}
	goPath, err := native.Resolve("go")
	if err != nil {
		t.Skipf("the Go toolchain is unavailable: %v", err)
	}
	w, err := manager.Create(t.Context(), files)
	if err != nil {
		t.Fatalf("create workspace: %v", err)
	}
	defer func() {
		cleanup, cancel := execution.CleanupContext(context.Background())
		defer cancel()
		if err := manager.Release(cleanup, w); err != nil {
			t.Fatalf("release workspace: %v", err)
		}
	}()
	runner := gates.Runner{Executor: executor, Adapters: application.adapters}
	runner.ToolPath = []string{filepath.Dir(goPath)}
	result, err := runner.RunGate(t.Context(), gate, w)
	if err != nil {
		t.Fatalf("run gate %q: %v", gate.Name, err)
	}
	return result
}

// TestAdapterIntegrationGolangCILint runs the pinned golangci-lint on a
// synthetic module with a weak md5 digest and asserts the golangci-lint
// adapter normalizes its JSON report through the real runner.
func TestAdapterIntegrationGolangCILint(t *testing.T) {
	application, err := New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	lintPath := resolveGolangCILint(t)

	gate := gates.Gate{
		Name:        "lint",
		Executable:  lintPath,
		Arguments:   []string{"run", "--output.json.path", "stdout", "--output.text.path", "none"},
		Adapter:     "golangci-lint",
		Findings:    gates.FindingsSource{Stream: "stdout"},
		OutputBytes: 1 << 20,
		Timeout:     300 * time.Second,
		Success:     gates.Criteria{ExitCodes: []int{0}},
		Blocking:    gates.Criteria{ExitCodes: []int{1}},
	}
	files := map[string][]byte{
		"go.mod": []byte("module scanfixture\n\ngo 1.24\n"),
		"lib.go": []byte("package scanfixture\n"),
		"crypto/weak.go": []byte("package crypto\n\nimport \"crypto/md5\"\n\n" +
			"// Digest hashes the password with a weak algorithm.\n" +
			"func Digest(password string) []byte {\n" +
			"\treturn []byte(md5.New().Sum([]byte(password)))\n}\n"),
		".golangci.yml": []byte("version: \"2\"\nlinters:\n  default: none\n  enable:\n    - gosec\n"),
	}

	result := runIntegrationGate(t, application, gate, files)

	if result.Err != nil {
		t.Fatalf("gate error: %v", result.Err)
	}
	if result.ExitCode != 1 {
		t.Fatalf("exit code = %d, want 1 (issues found)", result.ExitCode)
	}
	if !gate.IsBlocking(result) {
		t.Fatalf("result should match the blocking criteria")
	}
	rules := map[string]bool{}
	for _, finding := range result.Findings {
		if finding.File != "crypto/weak.go" {
			t.Errorf("finding file = %q, want crypto/weak.go", finding.File)
		}
		if finding.Rule != "gosec" || finding.Source != lintPath {
			t.Errorf("finding = %+v, want gosec from golangci-lint", finding)
		}
		if finding.Line == 0 {
			t.Errorf("finding without a line: %+v", finding)
		}
		rules[finding.Message] = true
	}
	if len(result.Findings) < 2 || !rules["G501: Blocklisted import crypto/md5: weak cryptographic primitive"] {
		t.Fatalf("findings = %+v, want the pinned G501 and G401 gosec issues", result.Findings)
	}
}

// TestAdapterIntegrationGitleaks runs the pinned gitleaks on a synthetic
// workspace with a synthetic GitHub token and asserts the gitleaks
// adapter normalizes the report file through the real runner while
// dropping the matched secret material.
func TestAdapterIntegrationGitleaks(t *testing.T) {
	application, err := New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	leaksPath := resolveGitleaks(t)

	gate := gates.Gate{
		Name:       "leaks",
		Executable: leaksPath,
		Arguments: []string{
			"detect", "--source", ".", "--no-git",
			"--report-format", "json", "--report-path", "report.json",
		},
		Adapter:     "gitleaks",
		Findings:    gates.FindingsSource{File: "report.json"},
		OutputBytes: 1 << 20,
		Timeout:     120 * time.Second,
		Success:     gates.Criteria{ExitCodes: []int{0}},
		Blocking:    gates.Criteria{ExitCodes: []int{1}},
	}
	files := map[string][]byte{
		// The token is synthetic input for the pinned gitleaks, never a
		// real credential.
		".env": []byte("APP_NAME=demo\nGITHUB_TOKEN=ghp_0123456789abcdefghij0123456789ABCDEF\n"), // gitleaks:allow
	}

	result := runIntegrationGate(t, application, gate, files)

	if result.Err != nil {
		t.Fatalf("gate error: %v", result.Err)
	}
	if result.ExitCode != 1 {
		t.Fatalf("exit code = %d, want 1 (leaks found)", result.ExitCode)
	}
	if !gate.IsBlocking(result) {
		t.Fatalf("result should match the blocking criteria")
	}
	if len(result.Findings) == 0 {
		t.Fatalf("findings = none, want the synthetic token leak")
	}
	for _, finding := range result.Findings {
		if finding.File != ".env" || finding.Line != 2 {
			t.Errorf("finding = %+v, want .env line 2", finding)
		}
		if finding.Rule == "" || finding.Message == "" {
			t.Errorf("finding without rule or message: %+v", finding)
		}
		if strings.Contains(finding.File+finding.Rule+finding.Message, "ghp_0123456789") {
			t.Errorf("finding carries secret material: %+v", finding)
		}
	}
}

var _ = language.Target{}

func TestAdapterIntegrationSARIF(t *testing.T) {
	application, err := New()
	if err != nil {
		t.Fatal(err)
	}
	gate := gates.Gate{
		Name: "lint", Executable: resolveGolangCILint(t),
		Arguments: []string{"run", "--no-config", "--output.sarif.path", "findings.sarif", "--show-stats=false", "--output.text.path", "none"},
		Adapter:   "sarif", Findings: gates.FindingsSource{File: "findings.sarif"},
		OutputBytes: 1 << 20, Timeout: 300 * time.Second,
		Success: gates.Criteria{ExitCodes: []int{0}}, Blocking: gates.Criteria{ExitCodes: []int{1}},
	}
	files := map[string][]byte{
		"go.mod":    []byte("module example.test/fixture\n\ngo 1.24\n"),
		"sample.go": []byte("package sample\nfunc Value() int {return 1;return 2}\n"),
	}
	for _, destination := range []string{"findings.sarif", "stdout"} {
		t.Run(destination, func(t *testing.T) {
			if destination == "stdout" {
				gate.Arguments[3] = "stdout"
				gate.Findings = gates.FindingsSource{Stream: "stdout"}
			}
			result := runIntegrationGate(t, application, gate, files)
			if result.Err != nil || !gate.IsBlocking(result) || len(result.Findings) == 0 || result.Findings[0].File != "sample.go" || result.Findings[0].Line != 2 {
				t.Fatal(result.Err, result.ExitCode, result.Findings)
			}
		})
	}
}
