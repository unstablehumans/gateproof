package golang_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
)

type executorFunc func(context.Context, execution.Request) execution.Outcome

func (f executorFunc) Run(ctx context.Context, req execution.Request) execution.Outcome {
	return f(ctx, req)
}

func TestNativeToolsVersion(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/p\n\ngo 1.24\ntoolchain go1.25.0\n"})
	target := language.Target{Path: "", Metadata: map[string]string{"go": "1.24", "toolchain": "go1.25.0"}}
	tests := []struct {
		name string
		out  execution.Outcome
		want string
		bad  bool
	}{
		{name: "compatible", out: execution.Outcome{Stdout: "go version go1.26.2 darwin/arm64\n"}, want: "go1.26.2"},
		{name: "too old", out: execution.Outcome{Stdout: "go version go1.23.9 linux/amd64\n"}, bad: true},
		{name: "malformed", out: execution.Outcome{Stdout: "tool says hello"}, bad: true},
		{name: "missing", out: execution.Outcome{Err: execution.ErrStart}, bad: true},
		{name: "timeout", out: execution.Outcome{Err: execution.ErrTimeout}, bad: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := 0
			p := golang.NativeTools{Executor: executorFunc(func(_ context.Context, req execution.Request) execution.Outcome {
				called++
				if req.Program != "go" || strings.Join(req.Arguments, " ") != "version" || req.Scope != "." || !req.Internal {
					t.Fatalf("unexpected invocation: %+v", req)
				}
				if req.Env["GOTOOLCHAIN"] != "local" || req.Env["GOENV"] != "off" || req.Env["GOWORK"] != "off" || req.Env["GOPROXY"] != "off" || req.Env["GOSUMDB"] != "off" {
					t.Fatalf("unsafe Go environment: %#v", req.Env)
				}
				return tt.out
			})}
			got, err := p.Version(t.Context(), w, target)
			if (err != nil) != tt.bad || got != tt.want || called != 1 {
				t.Fatalf("Version() = %q, %v; calls=%d", got, err, called)
			}
		})
	}
}

func TestNativeToolsVersionPreservesExecutionErrors(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/p\n\ngo 1.24\n"})
	want := errors.Join(execution.ErrTimeout, errors.New("fixture"))
	p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
		return execution.Outcome{Err: want}
	})}
	_, err := p.Version(t.Context(), w, language.Target{Metadata: map[string]string{"go": "1.24"}})
	if !errors.Is(err, execution.ErrTimeout) {
		t.Fatal(err)
	}
}
