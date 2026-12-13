package gates_test

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Pinned tool-output fixtures live in testdata/ and anchor the adapter
// tests to the real formats. Provenance:
//
//   - golangci-lint-2.16.0-issues.json: stdout of `golangci-lint run
//     --output.json.path stdout --output.text.path none` (gosec enabled)
//     against a module whose crypto subpackage hashes passwords with md5.
//     The tool appends a human summary after the JSON document, so the
//     fixture pins that real trailing-chatter shape.
//   - golangci-lint-2.16.0-clean.json: the same command against a clean
//     module; an empty Issues list plus the zero-issues summary.
//   - gitleaks-8.30.1-report.json: `gitleaks detect --source . --no-git
//     --report-format json --report-path <file>` against a synthetic
//     GitHub token in .env, deliberately captured WITHOUT --redact so the
//     report carries secret material the adapter must never copy.
//   - gotest-failing-subpackage.json: `go test -json ./crypto/ ./cleanpkg/`
//     (go1.26.0 test2json) where the crypto subpackage test fails.
//   - gotest-build-failure.json: `go test -json ./broken/` with a
//     package-level compile error.
//   - gotest-clean.json: `go test -json ./cleanpkg/` passing.
//   - gotest-race.json: `go test -json -race ./...` with a data race;
//     stack frames carry absolute host paths (no -trimpath).
//   - gotest-race-trimpath.json: the same race run with -trimpath; stack
//     frames carry module-relative import paths.
//   - govet-1.26.0-stderr.txt: stderr of `go vet ./...` on a module whose
//     internal/gateproof/qlt001 subpackage contains an unreachable
//     statement; go vet integration coverage flows through the text
//     adapter.

// loadFixture reads one pinned fixture from testdata/.
func loadFixture(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name)) //nolint:gosec // G304: pinned fixture path inside testdata
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	if len(data) == 0 {
		t.Fatalf("fixture %s is empty", name)
	}
	return string(data)
}

// TestFixturesLoad smoke-loads every pinned fixture in its documented
// format: golangci-lint and gitleaks fixtures start with a JSON document,
// test2json streams are a sequence of JSON object lines.
func TestFixturesLoad(t *testing.T) {
	fixtures := []string{
		"golangci-lint-2.16.0-issues.json",
		"golangci-lint-2.16.0-clean.json",
		"gitleaks-8.30.1-report.json",
		"gotest-failing-subpackage.json",
		"gotest-build-failure.json",
		"gotest-clean.json",
		"gotest-race.json",
		"gotest-race-trimpath.json",
		"govet-1.26.0-stderr.txt",
	}
	for _, name := range fixtures {
		t.Run(name, func(t *testing.T) {
			data := loadFixture(t, name)
			switch {
			case strings.HasPrefix(name, "golangci-lint"), strings.HasPrefix(name, "gitleaks"):
				var value any
				if err := json.NewDecoder(strings.NewReader(data)).Decode(&value); err != nil {
					t.Fatalf("fixture %s does not start with a JSON document: %v", name, err)
				}
			case strings.HasPrefix(name, "gotest"):
				scanner := bufio.NewScanner(strings.NewReader(data))
				for scanner.Scan() {
					line := scanner.Bytes()
					if len(bytes.TrimSpace(line)) == 0 {
						continue
					}
					var event map[string]any
					if err := json.Unmarshal(line, &event); err != nil {
						t.Fatalf("fixture %s has a non-JSON event line %q: %v", name, line, err)
					}
				}
				if err := scanner.Err(); err != nil {
					t.Fatalf("fixture %s: %v", name, err)
				}
			case strings.HasPrefix(name, "govet"):
				// Plain diagnostic text; the adapter test asserts its
				// normalized content.
			default:
				t.Fatalf("fixture %s has no documented format", name)
			}
		})
	}
}
