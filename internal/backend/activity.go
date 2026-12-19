package backend

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/report"
)

func extended(r *http.Request) bool { return r.URL.Query().Get("activity") == "1" }

func legacyLog(l object) object { return object{"level": l["level"], "message": l["message"]} }

// Project only detached snapshots. The same launch may be read in either format.
func project(r *http.Request, snapshot object) object {
	if !extended(r) {
		delete(snapshot, "active_gates")
		delete(snapshot, "current_gate")
		logs := snapshot["logs"].([]object)
		for i, l := range logs {
			logs[i] = legacyLog(l)
		}
	}
	return snapshot
}

// summary takes ownership of facts. Event and snapshot share immutable records.
func (j *run) summary(code, level, message string, facts object) {
	if facts == nil {
		facts = object{}
	}
	facts["code"], facts["level"], facts["message"] = code, level, message
	facts["sequence"], facts["recorded_at"] = j.sequence+1, time.Now().UTC().Format(time.RFC3339Nano)
	j.logs = append(j.logs, facts)
	if len(j.logs) > 100 {
		j.truncated = true
		j.logs = j.logs[1:]
	}
	j.emit("log", facts)
}

func (j *run) closeBaseline(next domain.AssessmentState) {
	if j.state != domain.StateBaseline || j.baselineClosed {
		return
	}
	j.baselineClosed = true
	outcome := "interrupted"
	switch next {
	case domain.StateRunning:
		outcome = "passed"
	case domain.StateBaselineFailed:
		outcome = "failed"
	}
	j.summary("baseline_finished", "info", "Baseline "+outcome, object{"outcome": outcome})
}

func (j *run) startCleanup(next domain.AssessmentState) {
	j.closeBaseline(next)
	j.active = nil
	clear(j.running)
	clear(j.started)
	j.summary("cleanup_started", "info", "Cleanup started", nil)
}

func (j *run) finishCleanup(failed bool) {
	level, msg := "info", "Cleanup finished"
	if failed {
		level, msg = "error", "cleanup_failed"
	}
	j.summary("cleanup_finished", level, msg, object{"successful": !failed})
}

// Only reviewed labels are public. Keep path-like or multiline labels out of
// the log even if the configuration itself was accepted.
func (j *run) gateLabel(name string) string {
	if !slices.Contains(j.gates, name) || len(name) > 256 || report.BaseName(name) != name || i18n.SingleLine(name) != name {
		return "[masked]"
	}
	return name
}

func (j *run) command(owner, name string, start bool) {
	if owner == "" && j.state != domain.StateBaseline || owner != "" && (j.state != domain.StateRunning || !slices.Contains(j.active, owner)) {
		return
	}
	label := j.gateLabel(name)
	facts := object{"gate_name": label}
	scope := "Baseline"
	if owner != "" {
		facts["scenario_id"] = owner
		scope = owner
	}
	if start {
		if j.running == nil {
			j.running = map[string]string{}
			j.started = map[string]string{}
		}
		j.running[owner], j.started[owner] = label, name
		j.summary("gate_started", "info", scope+" started "+label, facts)
	} else if j.started[owner] == name && j.running[owner] != "" {
		delete(j.running, owner)
		j.summary("gate_ended", "info", scope+" command ended "+label, facts)
	}
}

func (j *run) completeGate(u Update) {
	g := u.Gate
	label := j.gateLabel(g.Name)
	payload := object{"gate_name": label, "successful": g.Successful}
	scope := "Baseline"
	if u.Scenario == "" {
		j.baseline = append(j.baseline, *g)
	} else {
		payload["scenario_id"] = u.Scenario
		scope = u.Scenario
	}
	facts := maps.Clone(payload)
	if j.started[u.Scenario] == g.Name && !u.LaunchFailed {
		if g.Duration >= 0 {
			facts["duration_ms"] = g.Duration.Milliseconds()
		}
		if g.ExitCode >= 0 {
			facts["exit_code"] = g.ExitCode
		}
	}
	delete(j.running, u.Scenario)
	delete(j.started, u.Scenario)
	switch {
	case u.LaunchFailed:
		facts["failure"] = "launch"
	case g.TimedOut || g.Termination == "timeout":
		facts["timed_out"], facts["failure"] = true, "timeout"
	case g.Termination == "cancelled" || g.Termination == "cleanup":
		facts["failure"] = g.Termination
	case g.Err != "":
		facts["failure"] = "error"
	}
	level := "info"
	if facts["failure"] != nil {
		level = "error"
	}
	j.summary("gate_completed", level, fmt.Sprintf("%s %s successful=%t", scope, label, g.Successful), facts)
	j.emit("gate_completed", payload)
}

func (j *run) progress(u Update) {
	if j.state.IsTerminal() || u.Scenario != "" && !slices.Contains(j.selection, u.Scenario) {
		return
	}
	switch {
	case u.Warning != "" && j.nativeWarning != "":
		j.summary("native_warning", "warning", j.nativeWarning, nil)
	case u.Warning != "":
		j.summary("warning", "warning", "Native execution warning", nil)
	case u.State != domain.StateUnknown:
		if !u.State.IsTerminal() && u.State != domain.StateQueued {
			j.transition(u.State)
		}
	case u.GateStarted != "":
		j.command(u.Scenario, u.GateStarted, true)
	case u.GateEnded != "":
		j.command(u.Scenario, u.GateEnded, false)
	case u.Gate != nil:
		j.completeGate(u)
	case u.MutationApplied:
		j.summary("mutation_applied", "info", u.Scenario+" mutation applied", object{"scenario_id": u.Scenario})
	case u.Verdict != "":
		if _, err := evaluator.ParseVerdict(u.Verdict); err != nil {
			return
		}
		j.done++
		j.active = slices.DeleteFunc(j.active, func(id string) bool { return id == u.Scenario })
		delete(j.running, u.Scenario)
		delete(j.started, u.Scenario)
		payload := object{"scenario_id": u.Scenario, "verdict": u.Verdict}
		j.summary("scenario_completed", "info", u.Scenario+" "+u.Verdict, maps.Clone(payload))
		j.emit("scenario_completed", payload)
	case u.Scenario != "":
		j.active = append(j.active, u.Scenario)
		j.summary("scenario_started", "info", u.Scenario+" started", object{"scenario_id": u.Scenario})
		j.emit("scenario_started", object{"scenario_id": u.Scenario})
	}
}
