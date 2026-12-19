package engine

import (
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
)

// ProgressKind classifies a progress event.
type ProgressKind int

// Progress event kinds. ProgressUnknown is the zero value.
const (
	ProgressUnknown ProgressKind = iota
	ProgressStateChanged
	ProgressScenarioStarted
	ProgressScenarioCompleted
	ProgressGateCompleted
	ProgressMutationApplied
	ProgressGateStarted
	ProgressGateEnded
)

// String returns the canonical name of the event kind.
func (k ProgressKind) String() string {
	switch k {
	case ProgressStateChanged:
		return "STATE_CHANGED"
	case ProgressScenarioStarted:
		return "SCENARIO_STARTED"
	case ProgressScenarioCompleted:
		return "SCENARIO_COMPLETED"
	case ProgressMutationApplied:
		return "MUTATION_APPLIED"
	case ProgressGateStarted:
		return "GATE_STARTED"
	case ProgressGateEnded:
		return "GATE_ENDED"
	case ProgressGateCompleted:
		return "GATE_COMPLETED"
	default:
		return "UNKNOWN"
	}
}

// ProgressEvent is a typed progress event emitted by the engine,
// consumable by interfaces without coupling them to engine internals.
// The event transport (websocket, SSE, channels) is deliberately not
// part of this type.
type ProgressEvent struct {
	// Kind is the event kind.
	Kind ProgressKind
	// State is the new assessment state for state-change events.
	State domain.AssessmentState
	// ScenarioID identifies the scenario for scenario events; empty for
	// baseline gate events.
	ScenarioID string
	// Verdict is the scenario outcome for scenario-completion events.
	Verdict evaluator.Verdict
	// Gate is the gate name for gate activity and completion events.
	Gate string
	// Outcome is set only for a completed gate. It carries no streams or arguments.
	Outcome *GateOutcome
}

// Subscriber receives progress events. Implementations must not block:
// the engine emits events synchronously during the assessment.
type Subscriber interface {
	// OnProgress receives one progress event.
	OnProgress(event ProgressEvent)
}

// Publisher fans progress events out to its subscribers. The zero value
// is ready to use and discards events.
type Publisher struct {
	subscribers []Subscriber
}

// NewPublisher returns a publisher fan-outing to the given subscribers.
func NewPublisher(subscribers ...Subscriber) Publisher {
	return Publisher{subscribers: subscribers}
}

// Emit delivers the event to every subscriber, in subscription order.
func (p Publisher) Emit(event ProgressEvent) {
	for _, subscriber := range p.subscribers {
		subscriber.OnProgress(event)
	}
}

// GateOutcome contains public facts for live progress.
type GateOutcome struct {
	Executable, Version  string
	Successful, Blocking bool
	ExitCode, Findings   int
	Duration             time.Duration
	TimedOut             bool
	Termination          string
	Failed, LaunchFailed bool
}
