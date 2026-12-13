package app

import (
	"fmt"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/source"
)

// AuthorizeGates approves the exact commands of every declared gate: each
// executable is resolved on the host and identical program and argument
// vectors are approved once. A missing executable is an error naming the
// gate. Target gates are approved too, because the engine selects the
// target only during preparation.
func (a *App) AuthorizeGates(cfg *config.Config) ([]native.Command, error) {
	commands := []native.Command{}
	seen := map[string]struct{}{}
	add := func(gateList []gates.Gate) error {
		for _, gate := range gateList {
			key := gate.Executable + "\x00" + strings.Join(gate.Arguments, "\x00")
			if _, ok := seen[key]; ok {
				continue
			}
			seen[key] = struct{}{}
			path, err := native.Resolve(gate.Executable)
			if err != nil {
				return fmt.Errorf("app: gate %q: %w", gate.Name, err)
			}
			commands = append(commands, native.Command{
				Program:   gate.Executable,
				Path:      path,
				Arguments: slices.Clone(gate.Arguments),
			})
		}
		return nil
	}
	if err := add(cfg.Gates); err != nil {
		return nil, err
	}
	for _, target := range cfg.Targets {
		if err := add(target.Gates); err != nil {
			return nil, err
		}
	}
	return commands, nil
}

// ScanSource is the documented source selection for scan: every regular
// file of the project is eligible except what the capture policy itself
// prunes (repository administration data, recognized sensitive names,
// files and content) under the default entry, byte and time limits.
func ScanSource(dir string) source.Local {
	return source.Local{Dir: dir, Policy: source.Policy{
		Include: func(string) bool { return true },
	}}
}
