package golang

import (
	"context"
	"fmt"
	"go/version"
	"path"
	"regexp"

	"strings"

	"golang.org/x/mod/modfile"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
)

// NativeTools runs bounded, internal Go toolchain operations through the
// assessment's supervised executor.
type NativeTools struct {
	Executor execution.Executor
}

var versionPattern = regexp.MustCompile(`^go version go(\d+)\.(\d+)(?:\.(\d+))?(?:\s|$)`)

func (n NativeTools) Version(ctx context.Context, w *language.Workspace, target language.Target) (string, error) {
	if n.Executor == nil {
		return "", ErrUnavailable
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	out := n.Executor.Run(ctx, execution.Request{
		Program: "go", Arguments: []string{"version"}, Scope: targetScope(target),
		Workspace: w, Internal: true, Env: goEnvironment(true),
	})
	if out.Err != nil {
		return "", fmt.Errorf("golang: version probe failed: %w", out.Err)
	}
	if out.ExitCode != 0 {
		return "", fmt.Errorf("golang: version probe exited with status %d", out.ExitCode)
	}
	match := versionPattern.FindStringSubmatch(strings.TrimSpace(out.Stdout))
	if match == nil {
		return "", fmt.Errorf("golang: unrecognized local Go version")
	}
	installed := match[1] + "." + match[2]
	if match[3] != "" {
		installed += "." + match[3]
	}
	required := target.Metadata["go"]
	if required == "" {
		var err error
		required, err = requiredGoVersion(w, target)
		if err != nil {
			return "", ErrUnavailable
		}
	}
	if required != "" && version.Compare("go"+installed, "go"+required) < 0 {
		return "", fmt.Errorf("golang: local Go version is below the target requirement")
	}
	return "go" + installed, nil
}

func goEnvironment(offline bool) map[string]string {
	env := map[string]string{"GOTOOLCHAIN": "local", "GOENV": "off", "GOWORK": "off"}
	if offline {
		env["GOPROXY"] = "off"
		env["GOSUMDB"] = "off"
	}
	return env
}

func requiredGoVersion(w *language.Workspace, target language.Target) (string, error) {
	name := path.Join(target.Path, "go.mod")
	if target.Path == "" {
		name = "go.mod"
	}
	data, err := w.ReadFile(name)
	if err != nil {
		return "", err
	}
	f, err := modfile.Parse(name, data, nil)
	if err != nil || f.Go == nil {
		return "", err
	}
	return f.Go.Version, nil
}

func targetScope(target language.Target) string {
	if target.Path == "" {
		return "."
	}
	return target.Path
}
