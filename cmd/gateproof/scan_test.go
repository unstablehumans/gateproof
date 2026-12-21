package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/report"
)

// TestScanHelperGate is the controlled gate binary for the exit-code
// end-to-end test: it fails the baseline deliberately.
func TestScanHelperGate(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	os.Exit(1)
}

// TestScanExits3OnBaselineFailure drives exit code 3 through the command:
// a gate that fails the baseline stops the assessment before mutations.
func TestScanExits3OnBaselineFailure(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	config := "version: 1\ngates:\n" +
		"  - {name: gate, executable: " + bin + ", args: ['-test.run=^TestScanHelperGate$', '--', 'fail'], " +
		"adapter: text, timeout: 30s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"
	for name, content := range map[string]string{
		"go.mod":          "module scanfixture\n\ngo 1.24\n",
		"lib.go":          "package scanfixture\n",
		".gateproof.yaml": config,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var stdout strings.Builder
	err = executeScan(t, context.Background(), &stdout, io.Discard, "scan", dir)
	if code := exitCodeOf(t, err); code != 3 {
		t.Fatalf("exit code = %d, want 3 (stdout: %s)", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "State: BASELINE_FAILED") {
		t.Errorf("report does not record the baseline failure:\n%s", stdout.String())
	}
	stdout.Reset()
	err = executeScan(t, context.Background(), &stdout, io.Discard, "scan", dir, "--format", "json")
	var doc struct {
		Usage map[string]struct {
			Peak int64 `json:"peak_bytes"`
		} `json:"resource_usage"`
	}
	if exitCodeOf(t, err) != 3 || json.Unmarshal([]byte(stdout.String()), &doc) != nil || doc.Usage["memory"].Peak <= 0 || doc.Usage["disk"].Peak <= 0 {
		t.Fatalf("missing CLI peaks: %v %v", doc, err)
	}
}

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
	t.Cleanup(func() {
		if err := snapshot.Close(); err != nil {
			t.Error(err)
		}
	})
	files := map[string]bool{}
	if err = snapshot.Walk(t.Context(), func(name string, _ int64, r io.Reader) error {
		files[name] = true
		_, e := io.Copy(io.Discard, r)
		return e
	}); err != nil {
		t.Fatal(err)
	}
	if _, ok := files["lib.go"]; !ok {
		t.Errorf("snapshot misses lib.go: %v", files)
	}
	if _, ok := files[".env"]; ok {
		t.Error("snapshot captured the sensitive .env store")
	}
	if _, ok := files[".gateproof.yaml"]; !ok {
		t.Error("snapshot misses the root configuration")
	}
}

func executeScan(t *testing.T, ctx context.Context, stdout, stderr io.Writer, args ...string) error {
	t.Helper()
	// Keep fixture scans hermetic: internal Go operations resolve these
	// caller locations instead of the developer's real caches. An explicit
	// value from the test wins, which the network-gated scan relies on.
	if os.Getenv("GOMODCACHE") == "" {
		t.Setenv("GOMODCACHE", t.TempDir())
	}
	if os.Getenv("GOCACHE") == "" {
		t.Setenv("GOCACHE", t.TempDir())
	}
	root := newRootCommand()
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	return root.ExecuteContext(ctx)
}

func exitCodeOf(t *testing.T, err error) int {
	t.Helper()
	var exit exitError
	if !errors.As(err, &exit) {
		t.Fatalf("error %v is not an exit error", err)
	}
	return exit.code
}

func TestScanRejectsInvalidInvocations(t *testing.T) {
	dir := t.TempDir()

	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{name: "missing path", args: []string{"scan", filepath.Join(dir, "absent"), "--locale", "ru"},
			wantStderr: "Ожидается существующий каталог проекта"},
		{name: "invalid format", args: []string{"scan", "--format", "yaml", dir}},
		{name: "invalid locale", args: []string{"scan", "--locale", "fr", dir}},
		{name: "invalid threshold", args: []string{"scan", "--min-prevention-rate", "150", dir}},
		{name: "missing default configuration", args: []string{"scan", dir}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr strings.Builder
			err := executeScan(t, context.Background(), io.Discard, &stderr, tt.args...)
			if code := exitCodeOf(t, err); code != 2 {
				t.Errorf("exit code = %d, want 2 (stderr: %s)", code, stderr.String())
			}
			if tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr %q does not contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

// TestScanRejectsInvalidParallelValues pins the --parallel bounds: values
// outside 1-32 or non-numeric values exit 2 with the localized usage
// diagnostic before capture.
func TestScanRejectsInvalidParallelValues(t *testing.T) {
	dir := t.TempDir()

	tests := []struct {
		name       string
		parallel   string
		locale     string
		wantStderr string
	}{
		{name: "zero", parallel: "0"},
		{name: "negative", parallel: "-2"},
		{name: "above the limit", parallel: "33"},
		{name: "not a number", parallel: "abc"},
		{name: "localized diagnostic", parallel: "0", locale: "ru",
			wantStderr: "Неверная команда, аргументы или параметры"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := []string{"scan", "--parallel", tt.parallel}
			if tt.locale != "" {
				args = append(args, "--locale", tt.locale)
			}
			args = append(args, dir)
			var stderr strings.Builder
			err := executeScan(t, context.Background(), io.Discard, &stderr, args...)
			if code := exitCodeOf(t, err); code != 2 {
				t.Errorf("exit code = %d, want 2 (stderr: %s)", code, stderr.String())
			}
			if tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr %q does not contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

// TestScanCapturesSecretShapedContent pins the documented selection
// boundary end to end: a file with credential-shaped contents is captured
// as project material, the assessment completes, and the value stays out of
// the report output (gate output does not echo file contents).
// TestScanExplainsPreparationFailure drives the FAILED-state diagnostic
// path: an unresolvable gate executable fails preparation with a named
// error on stderr and exit 4.
func TestScanExplainsPreparationFailure(t *testing.T) {
	dir := t.TempDir()
	// Executables are resolved only after a target has been bound.
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module demo\n\ngo 1.24\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"),
		[]byte("version: 1\ngates:\n  - {name: lint, executable: absent-tool, args: ['run'], adapter: text, timeout: 60s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr strings.Builder
	err := executeScan(t, context.Background(), &stdout, &stderr, "scan", "--config", filepath.Join(dir, ".gateproof.yaml"), dir)
	if code := exitCodeOf(t, err); code != 4 {
		t.Fatalf("exit code = %d, want 4 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "lint") || !strings.Contains(stderr.String(), "absent-tool") {
		t.Errorf("diagnostic does not name the gate and executable:\n%s", stderr.String())
	}
}

func TestScanPrintsLocalizedConfigDiagnostic(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"), []byte("version: 9\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stderr strings.Builder
	err := executeScan(t, context.Background(), io.Discard, &stderr,
		"scan", "--locale", "ru", dir)
	if code := exitCodeOf(t, err); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "Ожидается версия конфигурации 1") {
		t.Errorf("diagnostic is not localized in Russian: %s", stderr.String())
	}
}

func TestScanCancelledContextExits130(t *testing.T) {
	dir := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	config := "version: 1\ngates:\n" +
		"  - {name: gate, executable: " + bin + ", args: ['unused'], " +
		"adapter: text, timeout: 30s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"
	if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module scanfixture\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var stderr strings.Builder
	err = executeScan(t, ctx, io.Discard, &stderr, "scan", dir)
	if code := exitCodeOf(t, err); code != 130 {
		t.Fatalf("exit code = %d, want 130 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "CANCELLED") {
		t.Errorf("progress does not report the cancelled state:\n%s", stderr.String())
	}
}

// scanFixtureDir writes a real Go fixture with a go vet gate and returns
// its path.

func TestScanProjectLabelRoundTrip(t *testing.T) {
	if filepath.Separator == '\\' {
		t.Skip("backslash is a path separator")
	}
	dir := filepath.Join(t.TempDir(), `demo\name`)
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	writeConfig(t, filepath.Join(dir, ".gateproof.yaml"), "version: 1\n")
	var stdout strings.Builder
	err := executeScan(t, t.Context(), &stdout, io.Discard, "scan", dir, "--format=json")
	if code := exitCodeOf(t, err); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	saved, err := report.ReadFile(replayFile(t, []byte(stdout.String())))
	if err != nil || saved.Project.Name != "name" {
		t.Fatalf("project label = %q, err = %v", saved.Project.Name, err)
	}
}

func TestScanCancelledBeforeCaptureRetainsOverrides(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var stdout strings.Builder
	err := executeScan(t, ctx, &stdout, io.Discard, "scan", t.TempDir(), "--locale=ru", "--format=json")
	if code := exitCodeOf(t, err); code != 130 {
		t.Fatalf("exit code = %d, want 130", code)
	}
	file := replayFile(t, []byte(stdout.String()))
	saved, err := report.ReadFile(file)
	if err != nil || saved.Selection.Locale != "ru" || saved.Selection.Format != "json" {
		t.Fatalf("selection = %+v, err = %v", saved.Selection, err)
	}
	requireText(t, runCLI(t, 0, "report", file), "Оценка", "CANCELLED")
}

func TestScanInvalidOverrideUsesConfiguredLocale(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, filepath.Join(dir, ".gateproof.yaml"), "version: 1\nlocale: ru\n")
	requireText(t, runCLI(t, 2, "scan", dir, "--include-id", "bad"), "Неизвестный идентификатор сценария")
}

func TestScanNoSupportedTargets(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, filepath.Join(dir, ".gateproof.yaml"), "version: 1\n")
	for _, tc := range []struct{ locale, want string }{
		{"en", "No supported targets"},
		{"ru", "Поддерживаемые цели не найдены"},
	} {
		t.Run(tc.locale, func(t *testing.T) {
			var stderr strings.Builder
			err := executeScan(t, t.Context(), io.Discard, &stderr, "scan", dir, "--locale", tc.locale)
			if code := exitCodeOf(t, err); code != 2 || !strings.Contains(stderr.String(), tc.want) || strings.Contains(stderr.String(), "--target") {
				t.Fatalf("exit code = %d, diagnostic = %q", code, stderr.String())
			}
		})
	}
}

func TestScanHTML(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, filepath.Join(dir, "go.mod"), "module example.org/check\n\ngo 1.24\n")
	const config = `version: 1
locale: ru
report: {format: json}
selection: {profile: custom, include: {ids: [QLT-001]}}
gates:
  - {name: "</script><img>", executable: go, args: [version, private-marker], adapter: text, timeout: 10s, findings: stdout, success: {exit_codes: [42]}, blocking: {exit_codes: [1]}}
`
	path := filepath.Join(dir, ".gateproof.yaml")
	writeConfig(t, path, config)
	var out, diag strings.Builder
	const minimum = "91.000000000000000001"
	if code := execute([]string{"scan", dir, "--format=html", "--min-prevention-rate", minimum}, nil, &out, &diag); code != 3 {
		t.Fatalf("exit %d: %s", code, diag.String())
	}
	doc := out.String()
	if !strings.HasPrefix(doc, "<!doctype html>") || !strings.HasSuffix(doc, "</html>\n") || !strings.Contains(diag.String(), "прокси") ||
		strings.Contains(doc, "прокси") || strings.Contains(doc, "private-marker") || strings.Contains(doc, "</script><img>") {
		t.Fatalf("invalid document or streams, stderr = %q", diag.String())
	}
	saved, err := report.ReadFile(replayFile(t, []byte(htmlPayload(t, doc))))
	if err != nil || saved.Selection.Format != "html" || saved.Selection.Locale != "ru" || saved.State.String() != "BASELINE_FAILED" || saved.Threshold == nil || saved.Threshold.Minimum.String() != minimum || saved.Baseline[0].Name != "</script><img>" {
		t.Fatalf("HTML payload: %v, %+v", err, saved)
	}
	writeConfig(t, path, strings.Replace(config, "format: json", "format: html", 1))
	out.Reset()
	if code := execute([]string{"scan", dir}, nil, &out, io.Discard); code != 2 || out.Len() != 0 {
		t.Fatalf("YAML html: exit %d, %d bytes", code, out.Len())
	}
}

func htmlPayload(t *testing.T, doc string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, `<script type="application/json" id="report">`)
	data, _, end := strings.Cut(rest, "</script>")
	if !ok || !end {
		t.Fatal("missing report data block")
	}
	return data
}

func TestScanHTMLCancelledBeforeCapture(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out strings.Builder
	err := executeScan(t, ctx, &out, io.Discard, "scan", t.TempDir(), "--format=html", "--locale=ru")
	if code := exitCodeOf(t, err); code != 130 {
		t.Fatalf("exit %d", code)
	}
	requireText(t, htmlPayload(t, out.String()), `"state":"CANCELLED"`, `"format":"html"`, `"locale":"ru"`)
}

func TestHTMLFormatHelp(t *testing.T) {
	for _, locale := range []string{"en", "ru"} {
		t.Run(locale, func(t *testing.T) {
			requireText(t, runCLI(t, 0, "help", "scan", "--locale", locale), "terminal, json, html")
			if strings.Contains(runCLI(t, 0, "help", "report", "--locale", locale), "html") {
				t.Error("HTML offered for report")
			}
		})
	}
}

func TestScopedScanDiagnostics(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, ".gateproof.yaml")
	doc := "version: 1\nsource: {include: [synthetic-private]}\ngates: [{name: gate, executable: unused, adapter: text, timeout: 1m, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}]\n"
	if err := os.WriteFile(file, []byte(doc), 0600); err != nil {
		t.Fatal(err)
	}
	if err := executeScan(t, t.Context(), io.Discard, io.Discard, "validate", "--config", file); err != nil {
		t.Fatal(err)
	}
	for _, locale := range []string{"en", "ru"} {
		var out, diagnostic strings.Builder
		err := executeScan(t, t.Context(), &out, &diagnostic, "scan", "--locale", locale, "--format", "json", dir)
		if exitCodeOf(t, err) != 2 || out.Len() != 0 || !strings.Contains(diagnostic.String(), "source.include[0]") || strings.Contains(diagnostic.String(), "synthetic-private") {
			t.Fatal(err, out.String(), diagnostic.String())
		}
	}
}

func TestScanPathInvocation(t *testing.T) {
	requireText(t, runCLI(t, 0, "scan", "--help"), "--target-path", "relative directory")
	requireText(t, runCLI(t, 0, "scan", "--help", "--locale=ru"), "--target-path", "относительный путь")
	for _, args := range [][]string{{"--target="}, {"--target-path="}, {"--target", "api", "--target-path", "service1"}} {
		requireText(t, runCLI(t, 2, append([]string{"scan"}, args...)...), "--target", "--target-path")
	}
	requireText(t, runCLI(t, 2, "scan", "--target-path", "api", "https://code.example/project.git"), "--trust-remote")
	dir := t.TempDir()
	writeConfig(t, filepath.Join(dir, "go.mod"), "module example.org/project\n\ngo 1.24\n")
	writeConfig(t, filepath.Join(dir, ".gateproof.yaml"), "version: 1\nallow_custom_targets: false\ntarget_gates: ["+staticGate+"]\n")
	if err := os.Mkdir(filepath.Join(dir, "api"), 0700); err != nil {
		t.Fatal(err)
	}
	writeConfig(t, filepath.Join(dir, "api", "lib.go"), "package api\n")
	requireText(t, runCLI(t, 2, "scan", dir, "--target-path", "api"), "--target-path", "--target ID")
	requireText(t, runCLI(t, 2, "scan", dir, "--target-path", "../PRIVATE", "--locale=ru"), "--target-path", "путь")
}

func TestScanPreviewEscapesFieldsInOrder(t *testing.T) {
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	p := app.ScanPreview{Locale: "en", ID: "api\n", Language: "go", Directory: "api", ProjectRoot: ".", Manifest: "go.mod", Gates: []app.GateDirectory{
		{Name: "repo", Directory: "."},
		{Name: "common\x1b", Directory: "api"},
		{Name: "named", Directory: "api/cmd"},
	}}
	if err := printScanPreview(&out, tr, p); err != nil {
		t.Fatal(err)
	}
	const want = "Target api� (go) → api\nProject root .\nManifest go.mod\nGate repo → .\nGate common� → api\nGate named → api/cmd\n"
	if out.String() != want {
		t.Fatalf("preview = %q, want %q", out.String(), want)
	}
}
