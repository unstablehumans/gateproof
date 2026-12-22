import { matches, type Wire } from "../src/shared/api/validate.ts";
import { reportFor } from "./fixtures.ts";
import type { Clock } from "./http.ts";

type Change<T = Wire["Event"]> = T extends Wire["Event"]
  ? Pick<T, "kind" | "payload">
  : never;
type Fact<T = Wire["TimedLog"]> = T extends Wire["TimedLog"]
  ? Omit<T, "sequence" | "recorded_at" | "level" | "message">
  : never;
export function plainLog({ message, level }: Wire["Log"]): Wire["PlainLog"] {
  return { message, level };
}
function state(state: Wire["State"]): Change {
  return { kind: "state_changed", payload: { state } };
}
function log(message: string): Change {
  return { kind: "log", payload: { level: "info", message } };
}

function* steps(
  name: string,
  report: Wire["Report"],
): Generator<Change | null> {
  yield state("PREPARING");
  yield state("BASELINE");
  if (name === "slow") for (let i = 0; i < 16; i++) yield null;
  for (const gate of report.baseline)
    yield {
      kind: "gate_completed",
      payload: { gate_name: gate.name, successful: gate.successful },
    };
  if (name === "baseline" || name === "launch-failure") {
    yield state("BASELINE_FAILED");
    return;
  }
  if (name === "failure") {
    yield state("FAILED");
    return;
  }
  yield state("RUNNING");
  yield null;
  if (name === "logs")
    for (let i = 1; i <= 130; i++) yield log(`Output [masked] ${i}`);
  // Scenarios run in overlapping waves of two — both scenarios of a wave
  // start before the first one completes, so the progress stream
  // demonstrates parallel execution. The wave size is a mock choice: the
  // reviewed limits still report the operator's scenario_concurrency.
  for (let i = 0; i < report.scenarios.length; i += 2) {
    const wave = report.scenarios.slice(i, i + 2);
    for (const scenario of wave)
      yield { kind: "scenario_started", payload: { scenario_id: scenario.id } };
    yield null;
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
  private usage: Wire["UsageSnapshot"] = {
    revision: 0,
    memory: { coverage: "unavailable" },
    disk: { coverage: "sampled", current_bytes: 0, peak_bytes: 0 },
  };
  private peak?: Wire["DiskBreakdown"];
  private sample(second: number) {
    const mib = 1024 ** 2;
    const memory = (second === 2 ? 128 : 64) * mib;
    const tie = second === 4;
    const disk = (second === 2 || tie ? 32 : 16) * mib;
    const gap = second === 3;
    const workspace = (second === 2 ? 16 : 4) * mib;
    const breakdown = {
      acquisition_bytes: 0,
      snapshot_bytes: 2 * mib,
      workspace_bytes: workspace,
      dependency_cache_bytes: 4 * mib,
      build_cache_bytes: disk - workspace - 8 * mib,
      temporary_bytes: mib,
      other_bytes: mib,
    };
    if (!gap && disk > (this.usage.disk.peak_bytes ?? 0)) this.peak = breakdown;
    this.usage = {
      revision: second,
      memory: {
        coverage: "partial",
        current_bytes: memory,
        peak_bytes: Math.max(memory, this.usage.memory.peak_bytes ?? 0),
      },
      disk: {
        coverage: second >= 3 ? "partial" : "sampled",
        ...(!gap && { current_bytes: disk }),
        ...(!gap && second !== 5 && { current_breakdown: breakdown }),
        peak_bytes: Math.max(disk, this.usage.disk.peak_bytes ?? 0),
      },
    };
  }
  project(activity: boolean, resources = false) {
    if (activity && resources)
      return { ...this.snapshot, resource_usage: this.usage };
    if (activity) return this.snapshot;
    const legacy = { ...this.snapshot, logs: this.snapshot.logs.map(plainLog) };
    delete legacy.active_gates;
    delete legacy.current_gate;
    return legacy;
  }
  report?: Wire["Report"];
  private history: Wire["Event"][] = [];
  private listeners = new Set<(event?: Wire["Event"]) => void>();
  private cancelRequested = false;
  private stop: () => void = () => {};
  constructor(
    private readonly name: string,
    private readonly clock: Clock,
    id: string,
    review: Wire["Review"],
    private readonly finish: () => string,
  ) {
    const full = reportFor(id, review, false, name === "v2");
    if (name === "baseline" || name === "launch-failure") {
      const first = full.baseline[0];
      if (!first) throw new Error("Missing baseline");
      Object.assign(first, { successful: false, exit_code: 1, blocking: true });
      if (name === "launch-failure") {
        Object.assign(first, {
          duration: 0,
          exit_code: -1,
          error: "Launch failed",
        });
        full.baseline = [first];
      }
    }
    const snapshot: Wire["Snapshot"] = {
      assessment_id: id,
      state: "QUEUED",
      baseline: [],
      completed: 0,
      total: review.scenario_ids.length,
      logs: [],
      active_gates: [],
      truncated: false,

      report: "pending",
      sequence: 0,
    };
    this.snapshot = snapshot;
    const timeline = steps(name, full);
    let ticks = 0;
    const tick = () => {
      if (++ticks % 2 === 0) this.sample(ticks / 2);
      let change = timeline.next().value;
      if (this.cancelRequested && snapshot.state !== "FINALIZING") {
        if (
          snapshot.active_scenarios?.includes("REL-001") &&
          snapshot.active_gates?.some(
            (g) => g.scenario_id === "REL-001" && g.gate_name === "vet",
          )
        ) {
          this.report = reportFor(id, review, true, name === "v2");
        }
        change = state("CANCELLED");
      }
      if (change === null) {
        this.stop = clock.schedule(500, tick);
        return;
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
  private summary(
    fact: Fact,
    message: string,
    level: Wire["Log"]["level"] = "info",
  ) {
    const s = this.snapshot;
    const payload: Wire["TimedLog"] = {
      ...fact,
      level,
      message,
      sequence: s.sequence + 1,
      recorded_at: new Date(this.clock.now()).toISOString(),
    };
    s.logs.push(payload);
    if (s.logs.length > 100) {
      s.logs.shift();
      s.truncated = true;
    }
    this.emit({ kind: "log", payload });
  }
  private startGate(gate: Wire["GateRun"] | undefined, scenario_id?: string) {
    if (!gate || this.name === "launch-failure") return;
    const gate_name = gate.name;
    const s = this.snapshot;
    if (scenario_id) {
      const ids = s.active_scenarios ?? [];
      s.active_gates?.push({ scenario_id, gate_name });
      s.active_gates?.sort(
        (a, b) => ids.indexOf(a.scenario_id) - ids.indexOf(b.scenario_id),
      );
    } else s.current_gate = gate_name;
    this.summary(
      { code: "gate_started", gate_name, ...(scenario_id && { scenario_id }) },
      `Started ${gate_name}`,
    );
  }
  private phase(next: Wire["State"], full: Wire["Report"]) {
    const s = this.snapshot;
    const terminal = matches("Terminal", next);
    if (s.state === "BASELINE") {
      const outcome =
        next === "RUNNING"
          ? "passed"
          : next === "BASELINE_FAILED"
            ? "failed"
            : "interrupted";
      this.summary(
        { code: "baseline_finished", outcome },
        `Baseline ${outcome}`,
      );
    }
    s.state = next;
    if (terminal) {
      const { revision, memory, disk } = this.usage;
      delete memory.current_bytes;
      delete disk.current_bytes;
      delete disk.current_breakdown;
      this.usage.revision = revision + 1;
      if (this.report?.schema_version === 2)
        this.report.resource_usage = {
          memory,
          disk: { ...disk, ...(this.peak && { peak_breakdown: this.peak }) },
        };
      s.report = this.report ? "available" : "unavailable";
      s.expires_at = this.finish();
      delete s.current_gate;
      delete s.active_scenarios;
      s.active_gates = [];
      this.summary({ code: "cleanup_started" }, "Cleanup started");
      this.summary(
        { code: "cleanup_finished", successful: true },
        "Cleanup finished",
      );
      this.summary(
        { code: this.report ? "report_available" : "report_unavailable" },
        `Report ${s.report}`,
      );
    }
    this.summary({ code: "state", state: next }, next);
    this.emit(state(next));
    if (next === "BASELINE") this.startGate(full.baseline[0]);
  }
  private apply(change: Change, full: Wire["Report"]) {
    const s = this.snapshot;
    switch (change.kind) {
      case "state_changed":
        this.phase(change.payload.state, full);
        break;
      case "scenario_started": {
        const { scenario_id } = change.payload;
        s.active_scenarios = [...(s.active_scenarios ?? []), scenario_id];
        this.summary(
          { code: "scenario_started", scenario_id },
          `Started ${scenario_id}`,
        );
        this.emit(change);
        this.summary(
          { code: "mutation_applied", scenario_id },
          `Applied ${scenario_id}`,
        );
        this.startGate(
          full.scenarios.find((x) => x.id === scenario_id)?.gates[0],
          scenario_id,
        );
        break;
      }
      case "scenario_completed": {
        s.completed++;
        s.active_scenarios = (s.active_scenarios ?? []).filter(
          (id) => id !== change.payload.scenario_id,
        );
        if (!s.active_scenarios.length) delete s.active_scenarios;
        this.summary(
          { code: "scenario_completed", ...change.payload },
          `${change.payload.scenario_id} ${change.payload.verdict}`,
        );
        this.emit(change);
        break;
      }
      case "gate_completed": {
        const { scenario_id, gate_name } = change.payload;
        const gates = scenario_id
          ? full.scenarios.find((x) => x.id === scenario_id)?.gates
          : full.baseline;
        const gate = gates?.find((g) => g.name === gate_name);
        if (!gate || !gates) throw new Error("Missing gate");
        if (scenario_id)
          s.active_gates = (s.active_gates ?? []).filter(
            (g) => g.scenario_id !== scenario_id,
          );
        else {
          delete s.current_gate;
          s.baseline.push(gate);
        }
        const failed = this.name === "launch-failure";
        if (!failed)
          this.summary(
            {
              code: "gate_ended",
              gate_name,
              ...(scenario_id && { scenario_id }),
            },
            `Ended ${gate_name}`,
          );
        this.summary(
          {
            code: "gate_completed",
            ...change.payload,
            ...(failed
              ? { failure: "launch" }
              : {
                  duration_ms: Math.floor(gate.duration / 1e6),
                  ...(gate.exit_code >= 0 && { exit_code: gate.exit_code }),
                  ...(gate.timed_out && {
                    timed_out: true,
                    failure: "timeout",
                  }),
                }),
          },
          failed ? "Launch failed" : `Completed ${gate_name}`,
          failed || gate.timed_out ? "error" : "info",
        );
        this.emit(change);
        this.startGate(gates[gates.indexOf(gate) + 1], scenario_id);
        break;
      }
      case "log":
        this.summary({ code: "warning" }, change.payload.message, "warning");
    }
    if (s.report !== "pending") this.dispose();
  }
  private emit(change: Change) {
    const s = this.snapshot;
    const event = {
      ...change,
      assessment_id: s.assessment_id,
      sequence: ++s.sequence,
    };
    this.history.push(event);
    if (this.history.length > 128) this.history.shift();
    for (const listener of this.listeners) listener(event);
  }
}
