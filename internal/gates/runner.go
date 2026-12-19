package gates

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"path/filepath"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/storage"
	copies "github.com/unstablehumans/gateproof/internal/workspace"
)

// Runner executes a configured gate through the shared supervised executor
// and normalizes only the findings input declared by that gate. ToolPath
// lists host tool directories the composition exposes on every gate's
// PATH, e.g. the Go toolchain directory, so gates that shell out to
// declared language tools find them.
type Runner struct {
	Executor execution.Executor
	Adapters *Registry
	ToolPath []string
}

// RunGate runs one gate. Execution and normalization failures are stored in
// Result so callers can retain the captured streams and distinguish an
// incomplete run from a completed nonzero exit.
func (r Runner) RunGate(ctx context.Context, gate Gate, workspace *language.Workspace) (Result, error) {
	result := Result{Gate: gate.Name}
	if r.Executor == nil {
		result.Err = errors.New("gates: executor unavailable")
		result.TerminationReason = "execution"
		return result, nil
	}
	if workspace == nil {
		result.Err = errors.New("gates: workspace unavailable")
		result.TerminationReason = "execution"
		return result, nil
	}
	if gate.Findings.File != "" {
		file, err := gateOutputPath(gate.Scope, gate.Findings.File)
		if err != nil {
			result.Err = safeFindingsError(err)
			result.TerminationReason = "findings"
			return result, nil
		}
		if err := rejectLinks(workspace, file); err != nil {
			result.Err = safeFindingsError(err)
			result.TerminationReason = "findings"
			return result, nil
		}
		exists, err := workspace.Exists(file)
		if err != nil || exists {
			if err == nil {
				err = fs.ErrExist
			}
			result.Err = safeFindingsError(err)
			result.TerminationReason = "findings"
			return result, nil
		}
	}

	outcome := r.Executor.Run(ctx, execution.Request{
		Observe: gate.Observe, Program: gate.Executable, Arguments: append([]string(nil), gate.Arguments...),
		Scope: gate.Scope, Workspace: workspace, Timeout: gate.Timeout,
		OutputBytes: gate.OutputBytes, ToolPath: slices.Clone(r.ToolPath),
	})
	result.ExitCode, result.Stdout, result.Stderr = outcome.ExitCode, outcome.Stdout, outcome.Stderr
	result.Duration, result.Version = outcome.Duration, outcome.Version
	if outcome.Err != nil {
		result.Err = safeExecutionError(outcome.Err)
		result.TerminationReason = terminationReason(outcome.Err)
		result.TimedOut = errors.Is(outcome.Err, execution.ErrTimeout)
		return result, nil
	}
	if gate.OutputBytes > 0 && int64(len(outcome.Stdout)+len(outcome.Stderr)) > gate.OutputBytes {
		result.Err = fmt.Errorf("gates: %w", execution.ErrOverflow)
		result.TerminationReason = "overflow"
		return result, nil
	}

	stdout, stderr := "", ""
	if gate.Findings.File != "" {
		file, _ := gateOutputPath(gate.Scope, gate.Findings.File)
		remaining := gate.OutputBytes - int64(len(outcome.Stdout)+len(outcome.Stderr))
		data, err := readNewReport(workspace, file, remaining)
		if err != nil {
			result.Err = safeFindingsError(err)
			if errors.Is(err, execution.ErrOverflow) {
				result.TerminationReason = "overflow"
			} else {
				result.TerminationReason = "findings"
			}
			return result, nil
		}
		stdout = string(data)
	} else {
		switch gate.Findings.Stream {
		case "stdout":
			stdout = outcome.Stdout
		case "stderr":
			stderr = outcome.Stderr
		case "both":
			stdout, stderr = outcome.Stdout, outcome.Stderr
		default:
			result.Err = errors.New("gates: unsupported findings stream")
			result.TerminationReason = "findings"
			return result, nil
		}
	}
	if r.Adapters == nil {
		result.Err = errors.New("gates: adapter registry unavailable")
		result.TerminationReason = "adapter"
		return result, nil
	}
	adapter, err := r.Adapters.Get(gate.Adapter)
	if err != nil {
		result.Err = ErrUnknownAdapter
		result.TerminationReason = "adapter"
		return result, nil
	}
	findings, err := adapter.Parse(gate, stdout, stderr)
	if err != nil {
		result.Err = ErrAdapter
		result.TerminationReason = "adapter"
		return result, nil
	}
	result.Findings = relativizeFindings(workspace, findings)
	return result, nil
}

// relativizeFindings makes absolute finding locations inside the workspace
// workspace-relative so evidence matching can compare them with scenario
// paths. Locations outside the workspace are preserved unchanged.
func relativizeFindings(workspace *language.Workspace, findings []Finding) []Finding {
	if len(findings) == 0 {
		return findings
	}
	root := workspace.Root()
	relativized := make([]Finding, len(findings))
	for i, finding := range findings {
		relativized[i] = finding
		if !filepath.IsAbs(finding.File) {
			continue
		}
		rel, err := filepath.Rel(root, finding.File)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		relativized[i].File = filepath.ToSlash(rel)
	}
	return relativized
}

func terminationReason(err error) string {
	switch {
	case errors.Is(err, execution.ErrTimeout):
		return "timeout"
	case errors.Is(err, execution.ErrOverflow):
		return "overflow"
	case errors.Is(err, execution.ErrSignal):
		return "signal"
	case errors.Is(err, execution.ErrCleanup):
		return "cleanup"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	default:
		return "execution"
	}
}

func safeExecutionError(err error) error {
	var causes []error
	for _, candidate := range []error{
		storage.ErrLimit, execution.ErrCleanup, execution.ErrCleanupTimeout, execution.ErrTimeout, execution.ErrOverflow,
		execution.ErrSignal, execution.ErrCapture, execution.ErrStart,
		execution.ErrDenied, execution.ErrUnsupported, context.Canceled,
		context.DeadlineExceeded,
	} {
		if errors.Is(err, candidate) {
			causes = append(causes, candidate)
		}
	}
	if len(causes) == 0 {
		return errors.New("gates: execution failed")
	}
	return errors.Join(causes...)
}

func safeFindingsError(err error) error {
	switch {
	case errors.Is(err, execution.ErrCleanup):
		return execution.ErrCleanup
	case errors.Is(err, execution.ErrOverflow):
		return execution.ErrOverflow
	case errors.Is(err, fs.ErrExist):
		return fs.ErrExist
	case errors.Is(err, fs.ErrNotExist):
		return fs.ErrNotExist
	case errors.Is(err, fs.ErrPermission):
		return fs.ErrPermission
	case errors.Is(err, fs.ErrInvalid):
		return fs.ErrInvalid
	default:
		return errors.New("gates: findings input unavailable")
	}
}

func gateOutputPath(scope, file string) (string, error) {
	if !domain.ValidPath(file) || filepath.IsAbs(file) || file == "." {
		return "", fs.ErrInvalid
	}
	if scope == "" || scope == "." {
		return file, nil
	}
	if !domain.ValidPath(scope) {
		return "", fs.ErrInvalid
	}
	return filepath.ToSlash(filepath.Join(filepath.FromSlash(scope), filepath.FromSlash(file))), nil
}

func rejectLinks(workspace *language.Workspace, path string) error {
	root, err := workspace.OpenRoot()
	if err != nil {
		return err
	}
	defer func() { _ = root.Close() }()
	parts := strings.Split(path, "/")
	current := ""
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return fs.ErrInvalid
		}
		current = filepath.ToSlash(filepath.Join(filepath.FromSlash(current), filepath.FromSlash(part)))
		info, err := root.Lstat(current)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		if info.Mode()&fs.ModeSymlink != 0 {
			return fs.ErrPermission
		}
		if current != path && !info.IsDir() {
			return fs.ErrInvalid
		}
	}
	return nil
}

func readNewReport(workspace *language.Workspace, path string, limit int64) ([]byte, error) {
	if err := rejectLinks(workspace, path); err != nil {
		return nil, err
	}
	root, err := workspace.OpenRoot()
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	if limit < 0 {
		return nil, execution.ErrOverflow
	}
	f, err := copies.OpenRegular(root, path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	probe := limit
	if limit < math.MaxInt64 {
		probe++
	}
	data, err := io.ReadAll(io.LimitReader(f, probe))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, execution.ErrOverflow
	}
	return data, nil
}
