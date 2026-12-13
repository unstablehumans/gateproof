package gates_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
)

type recordingExecutor struct {
	request execution.Request
	outcome execution.Outcome
	run     func(execution.Request) execution.Outcome
}

func (e *recordingExecutor) Run(_ context.Context, request execution.Request) execution.Outcome {
	e.request = request
	if e.run != nil {
		return e.run(request)
	}
	return e.outcome
}

type recordingAdapter struct {
	stdout, stderr string
	findings       []gates.Finding
	err            error
}

func (a *recordingAdapter) Name() string { return "recording" }
func (a *recordingAdapter) Parse(_ gates.Gate, stdout, stderr string) ([]gates.Finding, error) {
	a.stdout, a.stderr = stdout, stderr
	return a.findings, a.err
}

func testGate(scope string) gates.Gate {
	return gates.Gate{
		Name: "check", Executable: "/approved/tool", Arguments: []string{"", "two words", "$(literal)"},
		Scope: scope, Adapter: "recording", Findings: gates.FindingsSource{Stream: "both"},
		Timeout: 2 * time.Second, OutputBytes: 128,
		Success: gates.Criteria{ExitCodes: []int{0}}, Blocking: gates.Criteria{ExitCodes: []int{2}},
	}
}

func testWorkspace(t *testing.T) *language.Workspace {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0o700); err != nil {
		t.Fatal(err)
	}
	w, err := language.OpenWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestRunnerExecutesGateAndNormalizesBothStreams(t *testing.T) {
	for _, scope := range []string{"", "nested"} {
		t.Run(scope, func(t *testing.T) {
			wantFindings := []gates.Finding{{Rule: "synthetic"}}
			adapter := &recordingAdapter{findings: wantFindings}
			registry, err := gates.NewRegistry(adapter)
			if err != nil {
				t.Fatal(err)
			}
			executor := &recordingExecutor{outcome: execution.Outcome{
				ExitCode: 2, Stdout: "out finding", Stderr: "err finding", Version: "tool v1.2", Duration: 17 * time.Millisecond,
			}}
			runner := gates.Runner{Executor: executor, Adapters: registry}
			gate := testGate(scope)
			result, err := runner.RunGate(context.Background(), gate, testWorkspace(t))
			if err != nil {
				t.Fatal(err)
			}
			if executor.request.Program != gate.Executable || executor.request.Scope != scope || len(executor.request.Arguments) != len(gate.Arguments) {
				t.Fatalf("request = %#v", executor.request)
			}
			for i := range gate.Arguments {
				if executor.request.Arguments[i] != gate.Arguments[i] {
					t.Fatalf("arg[%d] = %q", i, executor.request.Arguments[i])
				}
			}
			if executor.request.Timeout != gate.Timeout || executor.request.OutputBytes != gate.OutputBytes {
				t.Fatalf("limits = %#v", executor.request)
			}
			if adapter.stdout != "out finding" || adapter.stderr != "err finding" {
				t.Fatalf("adapter streams = %q, %q", adapter.stdout, adapter.stderr)
			}
			if result.ExitCode != 2 || result.Stdout != "out finding" || result.Stderr != "err finding" || result.Duration != 17*time.Millisecond || result.Version != "tool v1.2" {
				t.Fatalf("result = %#v", result)
			}
			if !gate.IsBlocking(result) || gate.IsSuccessful(result) {
				t.Fatalf("criteria: result %#v", result)
			}
		})
	}
}

func TestRunnerKeepsUnknownVersionAndDoesNotInferEvidenceFromExit(t *testing.T) {
	adapter := &recordingAdapter{}
	registry, _ := gates.NewRegistry(adapter)
	executor := &recordingExecutor{outcome: execution.Outcome{ExitCode: 2, Duration: time.Millisecond}}
	runner := gates.Runner{Executor: executor, Adapters: registry}
	result, err := runner.RunGate(context.Background(), testGate("."), testWorkspace(t))
	if err != nil {
		t.Fatal(err)
	}
	if result.Version != "" {
		t.Fatalf("unknown version = %q", result.Version)
	}
	if len(result.Findings) != 0 {
		t.Fatalf("exit code created findings: %#v", result.Findings)
	}
}

func TestRunnerRelativizesAbsoluteFindingPaths(t *testing.T) {
	workspace := testWorkspace(t)
	root := workspace.Root()
	adapter := &recordingAdapter{findings: []gates.Finding{
		{File: filepath.Join(root, "defect.go"), Line: 1, Message: "inside"},
		{File: filepath.Join(filepath.Dir(root), "elsewhere.go"), Line: 2, Message: "outside"},
		{File: "relative.go", Line: 3, Message: "relative"},
	}}
	registry, err := gates.NewRegistry(adapter)
	if err != nil {
		t.Fatal(err)
	}
	executor := &recordingExecutor{outcome: execution.Outcome{ExitCode: 1, Stdout: "finding"}}
	runner := gates.Runner{Executor: executor, Adapters: registry}
	result, err := runner.RunGate(context.Background(), testGate(""), workspace)
	if err != nil {
		t.Fatal(err)
	}
	wantFiles := []string{"defect.go", filepath.Join(filepath.Dir(root), "elsewhere.go"), "relative.go"}
	if len(result.Findings) != len(wantFiles) {
		t.Fatalf("findings = %+v, want %d entries", result.Findings, len(wantFiles))
	}
	for i, want := range wantFiles {
		if result.Findings[i].File != want {
			t.Errorf("finding[%d].File = %q, want %q", i, result.Findings[i].File, want)
		}
	}
}

func TestRunnerDoesNotNormalizeIncompleteExecution(t *testing.T) {
	parseErr := errors.New("must not parse")
	adapter := &recordingAdapter{err: parseErr}
	registry, _ := gates.NewRegistry(adapter)
	executor := &recordingExecutor{outcome: execution.Outcome{Stdout: "finding", Err: execution.ErrStart}}
	runner := gates.Runner{Executor: executor, Adapters: registry}
	result, err := runner.RunGate(context.Background(), testGate(""), testWorkspace(t))
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(result.Err, execution.ErrStart) || result.Completed() {
		t.Fatalf("result = %#v", result)
	}
	if adapter.stdout != "" {
		t.Fatalf("adapter received incomplete output %q", adapter.stdout)
	}
}

func TestRunnerMapsExecutionAndAdapterFailuresToIncompleteResults(t *testing.T) {
	cases := []struct {
		name, reason string
		err          error
		also         error
	}{
		{name: "start", reason: "execution", err: execution.ErrStart},
		{name: "timeout", reason: "timeout", err: execution.ErrTimeout},
		{name: "overflow", reason: "overflow", err: execution.ErrOverflow},
		{name: "signal", reason: "signal", err: execution.ErrSignal},
		{name: "capture", reason: "execution", err: execution.ErrCapture},
		{name: "cleanup and signal", reason: "signal", err: execution.ErrSignal, also: execution.ErrCleanup},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			adapter := &recordingAdapter{}
			registry, _ := gates.NewRegistry(adapter)
			executionErr := fmt.Errorf("secret argument: %w", tc.err)
			if tc.also != nil {
				executionErr = errors.Join(executionErr, tc.also)
			}
			executor := &recordingExecutor{outcome: execution.Outcome{Stdout: "synthetic finding", Err: executionErr}}
			result, err := (gates.Runner{Executor: executor, Adapters: registry}).RunGate(context.Background(), testGate(""), testWorkspace(t))
			if err != nil {
				t.Fatal(err)
			}
			if !errors.Is(result.Err, tc.err) || (tc.also != nil && !errors.Is(result.Err, tc.also)) || result.Completed() || result.TerminationReason != tc.reason {
				t.Fatalf("result = %#v", result)
			}
			if adapter.stdout != "" || len(result.Findings) != 0 {
				t.Fatalf("incomplete output normalized: %#v", result)
			}
			if strings.Contains(result.Err.Error(), "secret") || strings.Contains(result.Err.Error(), "check") {
				t.Fatalf("unsafe error: %v", result.Err)
			}
		})
	}

	parseFailure := &recordingAdapter{err: errors.New("synthetic parser detail")}
	registry, _ := gates.NewRegistry(parseFailure)
	executor := &recordingExecutor{outcome: execution.Outcome{ExitCode: 0, Stdout: "finding"}}
	result, err := (gates.Runner{Executor: executor, Adapters: registry}).RunGate(context.Background(), testGate(""), testWorkspace(t))
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(result.Err, gates.ErrAdapter) || result.Completed() || result.TerminationReason != "adapter" || len(result.Findings) != 0 {
		t.Fatalf("adapter failure result = %#v", result)
	}
	if strings.Contains(result.Err.Error(), "synthetic parser detail") {
		t.Fatalf("adapter detail leaked: %v", result.Err)
	}
}

func TestControlledGateHelperProcess(t *testing.T) {
	if len(os.Args) < 3 || os.Args[2] != "--" {
		return
	}
	encoded, _ := json.Marshal(os.Args[3:])
	_, _ = os.Stdout.Write(encoded)
	_, _ = fmt.Fprint(os.Stderr, "controlled stderr")
	os.Exit(0)
}

func TestRunnerPreservesArgumentsThroughControlledProcess(t *testing.T) {
	adapter := &recordingAdapter{}
	registry, _ := gates.NewRegistry(adapter)
	gate := testGate("nested")
	want := gate.Arguments
	gate.Arguments = append([]string{"-test.run=^TestControlledGateHelperProcess$", "--"}, want...)
	gate.Timeout = 10 * time.Second
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	executor := &native.Executor{Scratch: t.TempDir(), Translator: tr, Policy: native.Policy{Trusted: true, Warn: func(string) error { return nil }, Commands: []native.Command{{Program: gate.Executable, Path: executable, Arguments: gate.Arguments}}}}
	result, err := (gates.Runner{Executor: executor, Adapters: registry}).RunGate(t.Context(), gate, testWorkspace(t))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	if err := json.Unmarshal([]byte(adapter.stdout), &got); err != nil {
		t.Fatalf("helper stdout %q: %v", adapter.stdout, err)
	}
	if len(got) != len(want) {
		t.Fatalf("helper args = %#v", got)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("helper arg[%d] = %q, want %q", i, got[i], want[i])
		}
	}
	if adapter.stderr != "controlled stderr" || result.Stderr != "controlled stderr" {
		t.Fatalf("stderr = %q / %q", adapter.stderr, result.Stderr)
	}
}

func TestRunnerRoutesOnlyDeclaredStreamAndRetainsRawStreams(t *testing.T) {
	for _, source := range []struct {
		name, wantOut, wantErr string
	}{
		{name: "stdout", wantOut: "selected stdout"},
		{name: "stderr", wantErr: "selected stderr"},
		{name: "both", wantOut: "selected stdout", wantErr: "selected stderr"},
	} {
		t.Run(source.name, func(t *testing.T) {
			adapter := &recordingAdapter{}
			registry, _ := gates.NewRegistry(adapter)
			executor := &recordingExecutor{outcome: execution.Outcome{
				ExitCode: 0, Stdout: "selected stdout", Stderr: "selected stderr",
			}}
			gate := testGate("")
			gate.Findings.Stream = source.name
			result, err := (gates.Runner{Executor: executor, Adapters: registry}).RunGate(
				context.Background(), gate, testWorkspace(t),
			)
			if err != nil {
				t.Fatal(err)
			}
			if adapter.stdout != source.wantOut || adapter.stderr != source.wantErr {
				t.Fatalf("adapter got %q, %q; want %q, %q", adapter.stdout, adapter.stderr, source.wantOut, source.wantErr)
			}
			if result.Stdout != "selected stdout" || result.Stderr != "selected stderr" {
				t.Fatalf("raw streams not retained: %#v", result)
			}
		})
	}
}

func TestRunnerReadsOnlyNewContainedRegularReportWithinRemainingBudget(t *testing.T) {
	for _, tc := range []struct {
		name        string
		streams     string
		report      string
		link        bool
		directory   bool
		preexisting bool
		limit       int64
		wantErr     error
		wantInput   string
	}{
		{name: "new report", streams: "console", report: "report data", limit: 32, wantInput: "report data"},
		{name: "combined overflow", streams: "123456", report: "12345", limit: 10, wantErr: execution.ErrOverflow},
		{name: "missing report", streams: "", wantErr: fs.ErrNotExist},
		{name: "stale report", report: "stale", preexisting: true, wantErr: fs.ErrExist},
		{name: "linked report", link: true, wantErr: fs.ErrPermission},
		{name: "non-regular report", directory: true, wantErr: fs.ErrInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			workspace := testWorkspace(t)
			if tc.preexisting {
				if err := workspace.WriteFile("nested/report.json", []byte(tc.report), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			outside := filepath.Join(t.TempDir(), "outside")
			if tc.link {
				if err := os.WriteFile(outside, []byte("secret"), 0o600); err != nil {
					t.Fatal(err)
				}
				if err := os.Symlink(outside, filepath.Join(workspace.Root(), "nested", "report.json")); err != nil {
					t.Fatal(err)
				}
			}
			adapter := &recordingAdapter{}
			registry, _ := gates.NewRegistry(adapter)
			executor := &recordingExecutor{run: func(request execution.Request) execution.Outcome {
				if tc.preexisting || tc.link {
					t.Fatal("unsafe report launched")
				}
				if tc.directory {
					if err := os.Mkdir(filepath.Join(request.Workspace.Root(), "nested", "report.json"), 0o700); err != nil {
						t.Fatal(err)
					}
				}
				if tc.report != "" {
					if err := os.WriteFile(filepath.Join(request.Workspace.Root(), "nested", "report.json"), []byte(tc.report), 0o600); err != nil {
						t.Fatal(err)
					}
				}
				return execution.Outcome{ExitCode: 0, Stdout: tc.streams}
			}}
			gate := testGate("nested")
			gate.Findings = gates.FindingsSource{File: "report.json"}
			gate.OutputBytes = tc.limit
			if gate.OutputBytes == 0 {
				gate.OutputBytes = 10
			}
			result, err := (gates.Runner{Executor: executor, Adapters: registry}).RunGate(context.Background(), gate, workspace)
			if err != nil {
				t.Fatal(err)
			}
			if tc.wantErr != nil && !errors.Is(result.Err, tc.wantErr) {
				t.Fatalf("error = %v, want %v", result.Err, tc.wantErr)
			}
			if tc.wantErr == nil && result.Err != nil {
				t.Fatalf("unexpected error: %v", result.Err)
			}
			if tc.wantInput != "" && adapter.stdout != tc.wantInput {
				t.Fatalf("adapter input = %q", adapter.stdout)
			}
			if tc.wantErr != nil && adapter.stdout != "" {
				t.Fatalf("adapter received incomplete report: %q", adapter.stdout)
			}
			if result.Stdout != tc.streams {
				t.Fatalf("console stream not retained: %q", result.Stdout)
			}
		})
	}
}
