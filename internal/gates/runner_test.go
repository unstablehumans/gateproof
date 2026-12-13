package gates_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
)

type recordingExecutor struct {
	request execution.Request
	outcome execution.Outcome
}

func (e *recordingExecutor) Run(_ context.Context, request execution.Request) execution.Outcome {
	e.request = request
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
	if _, err := fs.Stat(testWorkspace(t).FS(), "missing"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("fixture check: %v", err)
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
