//go:build darwin || linux

package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
)

// Exercise every catalog scenario plus baseline, with 128 distinct long
// gate names per scope. Leave room for the largest retained report.
func TestRunnerProgressBudget(t *testing.T) {
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	p := publisher(func(u backend.Update) {
		if err := enc.Encode(message{Update: &u}); err != nil {
			t.Fatal(err)
		}
	})
	run := func(id string) {
		for i := range 128 {
			name := fmt.Sprintf("%s%03d", strings.Repeat("x", 125), i)
			for _, kind := range []engine.ProgressKind{engine.ProgressGateStarted, engine.ProgressGateEnded, engine.ProgressGateCompleted} {
				p.OnProgress(engine.ProgressEvent{Kind: kind, ScenarioID: id, Gate: name, Outcome: &engine.GateOutcome{Executable: "gate", Successful: true}})
			}
		}
	}
	run("")
	for _, sc := range a.Catalog().All() {
		p.OnProgress(engine.ProgressEvent{Kind: engine.ProgressScenarioStarted, ScenarioID: sc.ID})
		p.OnProgress(engine.ProgressEvent{Kind: engine.ProgressMutationApplied, ScenarioID: sc.ID})
		run(sc.ID)
		p.OnProgress(engine.ProgressEvent{Kind: engine.ProgressScenarioCompleted, ScenarioID: sc.ID, Verdict: evaluator.VerdictInconclusive})
	}
	t.Logf("encoded progress for full selection: %d bytes", buf.Len())
	if buf.Len()+(64<<20)+1024 > maxRunnerOutput {
		t.Fatal("runner progress consumes report capacity")
	}
}
