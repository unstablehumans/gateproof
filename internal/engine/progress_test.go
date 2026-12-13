package engine_test

import (
	"context"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
)

// recordingSubscriber records every received event.
type recordingSubscriber struct {
	events []engine.ProgressEvent
}

func (s *recordingSubscriber) OnProgress(event engine.ProgressEvent) {
	s.events = append(s.events, event)
}

func (s *recordingSubscriber) find(kind engine.ProgressKind) []engine.ProgressEvent {
	found := []engine.ProgressEvent{}
	for _, event := range s.events {
		if event.Kind == kind {
			found = append(found, event)
		}
	}
	return found
}

func TestRunEmitsScenarioCompletionEvent(t *testing.T) {
	ports, _, runner, _, _ := testPorts(t)
	runner.results = map[string]gates.Result{
		"lint": gates.NewResult(
			"lint",
			0,
			"",
			"",
			time.Second,
			[]gates.Finding{{File: "project/crypto/weak_hash.go", Line: 12, Rule: "G401", Message: "weak hash"}},
		),
	}
	subscriber := &recordingSubscriber{}
	ports.Progress = engine.NewPublisher(subscriber)
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}

	completions := subscriber.find(engine.ProgressScenarioCompleted)
	if len(completions) != 1 {
		t.Fatalf("received %d scenario-completion events, want 1", len(completions))
	}
	event := completions[0]
	if event.ScenarioID != "SECRET-001" {
		t.Errorf("event scenario = %q, want SECRET-001", event.ScenarioID)
	}
	if event.Verdict != evaluator.VerdictDetected {
		t.Errorf("event verdict = %v, want DETECTED", event.Verdict)
	}
}

func TestRunEmitsOrderedScenarioEvents(t *testing.T) {
	ports, _, runner, _, _ := testPorts(t)
	runner.results = map[string]gates.Result{}
	subscriber := &recordingSubscriber{}
	ports.Progress = engine.NewPublisher(subscriber)
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001"), testScenario("SECRET-002")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}

	started := subscriber.find(engine.ProgressScenarioStarted)
	if len(started) != 2 {
		t.Fatalf("received %d scenario-start events, want 2", len(started))
	}
	completions := subscriber.find(engine.ProgressScenarioCompleted)
	if len(completions) != 2 {
		t.Fatalf("received %d scenario-completion events, want 2", len(completions))
	}

	// Every start precedes its completion; scenarios run sequentially.
	startedFirst, _ := indexOf(subscriber.events, engine.ProgressScenarioStarted, "SECRET-001")
	completedFirst, _ := indexOf(subscriber.events, engine.ProgressScenarioCompleted, "SECRET-001")
	startedSecond, _ := indexOf(subscriber.events, engine.ProgressScenarioStarted, "SECRET-002")
	completedSecond, _ := indexOf(subscriber.events, engine.ProgressScenarioCompleted, "SECRET-002")

	ordered := startedFirst < completedFirst &&
		completedFirst < startedSecond &&
		startedSecond < completedSecond
	if !ordered {
		t.Errorf(
			"event order wrong: first start %d, first completion %d, second start %d, second completion %d",
			startedFirst, completedFirst, startedSecond, completedSecond,
		)
	}

	stateChanges := subscriber.find(engine.ProgressStateChanged)
	if len(stateChanges) == 0 {
		t.Error("no state-change events received")
	}
}

func indexOf(
	events []engine.ProgressEvent,
	kind engine.ProgressKind,
	scenarioID string,
) (int, bool) {
	for i, event := range events {
		if event.Kind == kind && event.ScenarioID == scenarioID {
			return i, true
		}
	}
	return -1, false
}

func TestPublisherFansOutToAllSubscribers(t *testing.T) {
	first := &recordingSubscriber{}
	second := &recordingSubscriber{}
	publisher := engine.NewPublisher(first, second)

	event := engine.ProgressEvent{Kind: engine.ProgressGateCompleted, Gate: "lint"}
	publisher.Emit(event)

	if len(first.events) != 1 || len(second.events) != 1 {
		t.Fatalf("subscribers received %d and %d events, want 1 and 1", len(first.events), len(second.events))
	}
	if first.events[0] != event || second.events[0] != event {
		t.Error("subscribers received a different event")
	}
}

func TestProgressKindString(t *testing.T) {
	tests := []struct {
		kind     engine.ProgressKind
		expected string
	}{
		{kind: engine.ProgressStateChanged, expected: "STATE_CHANGED"},
		{kind: engine.ProgressScenarioStarted, expected: "SCENARIO_STARTED"},
		{kind: engine.ProgressScenarioCompleted, expected: "SCENARIO_COMPLETED"},
		{kind: engine.ProgressGateCompleted, expected: "GATE_COMPLETED"},
	}

	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.expected {
			t.Errorf("kind String() = %q, want %q", got, tt.expected)
		}
	}
}
