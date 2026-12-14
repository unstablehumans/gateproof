import { matches, type Wire } from "../src/shared/api/validate.ts";
import { reportFor } from "./fixtures.ts";
import type { Clock } from "./http.ts";

type Change<T = Wire["Event"]> = T extends Wire["Event"]
  ? Pick<T, "kind" | "payload">
  : never;
function state(state: Wire["State"]): Change {
  return { kind: "state_changed", payload: { state } };
}
function log(message: string): Change {
  return { kind: "log", payload: { level: "info", message } };
}

function* steps(name: string, report: Wire["Report"]): Generator<Change> {
  yield state("PREPARING");
  yield state("BASELINE");
  for (const gate of report.baseline)
    yield {
      kind: "gate_completed",
      payload: { gate_name: gate.name, successful: gate.successful },
    };
  if (name === "baseline") {
    yield state("BASELINE_FAILED");
    return;
  }
  if (name === "failure") {
    yield state("FAILED");
    return;
  }
  yield state("RUNNING");
  yield log("Target [masked] prepared");
  if (name === "logs")
    for (let i = 1; i <= 110; i++) yield log(`Output [masked] ${i}`);
  // Scenarios run in overlapping waves of two — both scenarios of a wave
  // start before the first one completes, so the progress stream
  // demonstrates parallel execution. The wave size is a mock choice: the
  // reviewed limits still report the operator's scenario_concurrency.
  for (let i = 0; i < report.scenarios.length; i += 2) {
    const wave = report.scenarios.slice(i, i + 2);
    for (const scenario of wave)
      yield { kind: "scenario_started", payload: { scenario_id: scenario.id } };
    yield log("Checking [masked]");
    for (const scenario of wave) {
      for (const gate of scenario.gates) {
        yield {
          kind: "gate_completed",
          payload: {
            gate_name: gate.name,
            scenario_id: scenario.id,
            successful: gate.successful,
          },
        };
      }
      yield {
        kind: "scenario_completed",
        payload: { scenario_id: scenario.id, verdict: scenario.verdict },
      };
      if (name === "timeout") {
        yield state("TIMEOUT");
        return;
      }
    }
  }
  yield state("FINALIZING");
  yield state("COMPLETED");
}

export class Run {
  readonly snapshot: Wire["Snapshot"];
  report?: Wire["Report"];
  private history: Wire["Event"][] = [];
  private listeners = new Set<(event?: Wire["Event"]) => void>();
  private cancelRequested = false;
  private stop: () => void = () => {};
  constructor(
    name: string,
    clock: Clock,
    id: string,
    review: Wire["Review"],
    private readonly finish: () => string,
  ) {
    const full = reportFor(id, review, false, name === "v2");
    if (name === "baseline") {
      const first = full.baseline[0];
      if (!first) throw new Error("Missing baseline");
      Object.assign(first, { successful: false, exit_code: 1, blocking: true });
    }
    const snapshot: Wire["Snapshot"] = {
      assessment_id: id,
      state: "QUEUED",
      baseline: [],
      completed: 0,
      total: review.scenario_ids.length,
      logs: [],
      truncated: false,

      report: "pending",
      sequence: 0,
    };
    this.snapshot = snapshot;
    const timeline = steps(name, full);
    const tick = () => {
      let change = timeline.next().value;
      if (this.cancelRequested && snapshot.state !== "FINALIZING") {
        if (
          snapshot.active_scenarios?.includes("REL-001") &&
          snapshot.current_gate === "vet"
        ) {
          this.report = reportFor(id, review, true, name === "v2");
        }
        change = state("CANCELLED");
      }
      if (!change) return;
      if (
        change.kind === "state_changed" &&
        change.payload.state === "COMPLETED"
      )
        this.report = full;
      this.apply(change, full);
      if (snapshot.report === "pending") this.stop = clock.schedule(500, tick);
    };
    this.stop = clock.schedule(500, tick);
  }
  cancel() {
    this.cancelRequested = true;
  }
  dispose() {
    this.stop();
    for (const listener of this.listeners) listener();
    this.listeners.clear();
  }
  get busy() {
    return this.listeners.size >= 8;
  }
  // Replay and registration share one synchronous turn with no intervening tick.
  subscribe(after: number, deliver: (event?: Wire["Event"]) => void) {
    if (
      after < this.snapshot.sequence - this.history.length ||
      after > this.snapshot.sequence
    )
      return false;
    for (const event of this.history)
      if (event.sequence > after) deliver(event);
    if (this.snapshot.report === "pending") this.listeners.add(deliver);
    else deliver();
    return () => this.listeners.delete(deliver);
  }
  private apply(change: Change, full: Wire["Report"]) {
    const s = this.snapshot;
    switch (change.kind) {
      case "state_changed":
        s.state = change.payload.state;
        if (matches("Terminal", s.state)) {
          s.report = this.report ? "available" : "unavailable";
          s.expires_at = this.finish();
          delete s.current_gate;
          delete s.active_scenarios;
        }
        break;
      case "scenario_started":
        // Scenarios start in selection order; the active set preserves it.
        s.active_scenarios = [
          ...(s.active_scenarios ?? []),
          change.payload.scenario_id,
        ];
        s.current_gate = "vet";
        break;
      case "scenario_completed":
        s.completed++;
        s.active_scenarios = (s.active_scenarios ?? []).filter(
          (id) => id !== change.payload.scenario_id,
        );
        if (!s.active_scenarios.length) delete s.active_scenarios;
        delete s.current_gate;
        break;
      case "gate_completed": {
        if (change.payload.scenario_id) {
          if (change.payload.gate_name === "vet") s.current_gate = "unit";
          else delete s.current_gate;
        } else {
          const result = full.baseline[s.baseline.length];
          if (result) s.baseline.push(result);
        }
        break;
      }
      case "log":
        s.logs.push(change.payload);
        if (s.logs.length > 100) {
          s.logs.shift();
          s.truncated = true;
        }
    }
    const event = {
      ...change,
      assessment_id: s.assessment_id,
      sequence: ++s.sequence,
    };
    this.history.push(event);
    if (this.history.length > 32) this.history.shift();
    for (const listener of this.listeners) listener(event);
    if (s.report !== "pending") this.dispose();
  }
}
