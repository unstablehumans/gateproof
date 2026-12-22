import { ApiFailure, createApi } from "../shared/api/client";
import { decodeEvent, streamUrl } from "../shared/api/events";
import { matches, type Wire } from "../shared/api/validate";

type Snapshot = Wire["Snapshot"];
type Launch = Wire["Launch"];
type Operation = "launch" | "status" | "cancel";

export type ExecutionView = {
  snapshot: Snapshot | undefined;
  message: string;
  check: boolean;
  retry: boolean;
  cancel: boolean;
};

const refusal: Partial<Record<ApiFailure["code"], string>> = {
  BAD_REQUEST: "configRejected",
  INVALID_REQUEST: "configRejected",
  POLICY_DENIED: "configDenied",
  INVALID_CONFIG: "configInvalid",
  INVALID_SELECTION: "configSelection",
  UNSUPPORTED_LANGUAGE: "setupUnsupported",
  AMBIGUOUS_TARGET: "configUnresolved",
  ACK_REQUIRED: "ackRequired",
  NOT_FOUND: "runMissing",
  STALE_SETUP: "configStale",
  QUEUE_FULL: "queueFull",
  SERVICE_UNAVAILABLE: "setupUnavailable",
};

function transport(signal: AbortSignal) {
  return createApi(async (request) => {
    const response = await fetch(request, { signal });
    // Revocation and missing resources take precedence over a stalled body.
    if (response.status === 401 || response.status === 404) {
      void response.body?.cancel().catch(() => {});
      throw new ApiFailure(
        response.status === 401 ? "SESSION_UNAVAILABLE" : "NOT_FOUND",
        response.status,
      );
    }
    return response;
  });
}

// One owner per visit. Mutations can only be initiated by user actions.
export function execution(
  id: string,
  onRoute: () => boolean,
  publish: (view: ExecutionView) => void,
) {
  let stopped = false;
  let deadline: number | undefined;
  let reviewDeadline: number | undefined;
  let authorized = false;
  let uncertain = false;
  let timer: number | undefined;
  let poll: number | undefined;
  let freshness: number | undefined;
  let shownMessage = "";
  let stream: EventSource | undefined;
  let request: AbortController | undefined;
  let payload: Launch | undefined;
  let snapshot: Snapshot | undefined;
  let cursor = 0;
  let disconnectedAt: number | undefined;
  let awaitingTerminal = false;
  let cancelling = false;
  let notice = "";
  let canCheck = false;
  let canCancel = false;
  let canRetry = false;

  function display(message = "", check = false, retry = false) {
    shownMessage = message;
    canCheck = check;
    canRetry = retry;
    canCancel =
      snapshot?.report === "pending" &&
      !cancelling &&
      !awaitingTerminal &&
      (!message || message === "cancelFailure" || message === "disconnected");
    publish({ snapshot, message, check, retry, cancel: canCancel });
  }
  function clearCurrent() {
    const usage = snapshot?.resource_usage;
    if (!usage || !snapshot) return;
    const memory = { ...usage.memory };
    const disk = { ...usage.disk };
    delete memory.current_bytes;
    delete disk.current_bytes;
    delete disk.current_breakdown;
    snapshot = { ...snapshot, resource_usage: { ...usage, memory, disk } };
  }
  function interrupt() {
    window.clearInterval(poll);
    window.clearTimeout(freshness);
    clearCurrent();
    stream?.close();
    stream = undefined;
    request?.abort();
    request = undefined;
  }
  function stop() {
    stopped = true;
    interrupt();
    window.clearTimeout(timer);
    payload = undefined;
    snapshot = undefined;
  }
  function expire() {
    stop();
    display("expired");
  }
  function active() {
    if (stopped || !onRoute()) return false;
    if (reviewDeadline !== undefined && Date.now() >= reviewDeadline) {
      reviewDeadline = undefined;
      payload = undefined;
      if (canRetry) display(uncertain ? "uncertain" : "configStale", uncertain);
    }
    if (deadline === undefined || Date.now() < deadline) return true;
    expire();
    return false;
  }
  function arm() {
    window.clearTimeout(timer);
    if (!active()) return;
    const cutoff = deadline ?? reviewDeadline;
    if (cutoff !== undefined)
      timer = window.setTimeout(arm, Math.min(cutoff - Date.now(), 2147483647));
  }

  function subscribe(sequence: number) {
    cursor = sequence;
    const source = new EventSource(streamUrl(id, sequence));
    stream = source;
    poll = window.setInterval(() => void run("status"), 1000);
    function recover() {
      if (stream !== source || !active()) return;
      interrupt();
      display(awaitingTerminal ? "readingStatus" : "reconnecting");
      void run("status", true);
    }
    source.onerror = recover;
    source.onmessage = (message) => {
      if (stream !== source || !active()) return;
      const update = decodeEvent(id, cursor, message);
      if (update.action === "ignore") return;
      if (update.event) cursor = update.event.sequence;
      if (update.action === "refresh") {
        // Only a valid terminal notification carries an event on refresh.
        awaitingTerminal = !!update.event;
        return recover();
      }
      // The snapshot may already cover several notifications in transit.
      if (!request && cursor > sequenceNow()) void run("status");
    };
  }
  function sequenceNow() {
    return snapshot?.sequence ?? 0;
  }

  function accept(
    result: Snapshot,
    minimum: number,
    operation: Operation,
    recovering: boolean,
    elapsed: number,
  ) {
    if (
      (result.report !== "pending" &&
        !Number.isFinite(Date.parse(result.expires_at ?? ""))) ||
      result.sequence < minimum ||
      (awaitingTerminal && result.report === "pending") ||
      result.completed > result.total ||
      result.completed < (snapshot?.completed ?? 0) ||
      (snapshot && result.total !== snapshot.total) ||
      (matches("Terminal", result.state) && result.sequence < cursor)
    )
      throw new ApiFailure("INVALID_RESPONSE");
    request = undefined;
    payload = undefined;
    uncertain = false;
    reviewDeadline = undefined;
    window.clearTimeout(timer);
    // Sequence orders activity only. Older or repeated readings must not
    // extend freshness, even when a progress refresh arrives in between.
    const previous = snapshot?.resource_usage;
    const usage = result.resource_usage;
    if (result.report === "pending") {
      if (previous && (!usage || usage.revision <= previous.revision)) {
        result = { ...result, resource_usage: previous };
      }
    }
    snapshot = result;
    if (usage && (!previous || usage.revision > previous.revision)) {
      // A slow response is still authoritative for progress and peaks.
      // Deduct time in transit from the lifetime of current readings.
      window.clearTimeout(freshness);
      if (elapsed >= 2000) clearCurrent();
      else
        freshness = window.setTimeout(() => {
          if (!active()) return;
          clearCurrent();
          display(shownMessage, canCheck, canRetry);
        }, 2000 - elapsed);
    }
    if (result.report !== "pending") {
      interrupt();
      deadline = Date.parse(result.expires_at ?? "");
      arm();
      if (!active()) return;
      display();
      return;
    }
    if (operation === "cancel") cancelling = true;
    if (recovering) {
      if (disconnectedAt === result.sequence) {
        display("disconnected", true);
        return;
      }
      disconnectedAt = result.sequence;
    }
    display(cancelling ? "cancelRequested" : notice);
    if (!stream) {
      try {
        subscribe(result.sequence);
      } catch {
        display("disconnected", true);
      }
    } else if (cursor > result.sequence) void run("status");
  }

  function fail(error: unknown, operation: Operation) {
    interrupt();
    if (error instanceof ApiFailure && error.status === 401) return expire();
    if (operation === "launch") {
      const reason = error instanceof ApiFailure && refusal[error.code];
      if (reason) {
        const retry = reason === "queueFull" || reason === "setupUnavailable";
        if (!retry) payload = undefined;
        uncertain = false;
        display(
          retry && !payload ? "configStale" : reason,
          false,
          retry && !!payload,
        );
        return;
      }
      uncertain = true;
      display("checkingLaunch");
      void run("status");
      return;
    }
    if (error instanceof ApiFailure && error.status === 404 && !uncertain) {
      const initial = !snapshot;
      snapshot = undefined;
      display("runMissing", initial);
      return;
    }
    if (operation === "cancel") {
      notice = "cancelFailure";
      display("checkingCancel");
      void run("status");
      return;
    }
    display(uncertain ? "uncertain" : "disconnected", true, !!payload);
  }

  async function run(operation: Operation, recovering = false) {
    if (request || !active()) return;
    const controller = new AbortController();
    request = controller;
    const current = () => request === controller && active();
    const timeout = window.setTimeout(() => {
      if (current()) fail(new ApiFailure("TRANSPORT_ERROR"), operation);
    }, 15_000);
    controller.signal.addEventListener(
      "abort",
      () => window.clearTimeout(timeout),
      { once: true },
    );
    const client = transport(controller.signal);
    const minimum = Math.max(cursor, sequenceNow());
    try {
      if (!authorized) {
        await client.session();
        if (!current()) return;
        authorized = true;
      }
      const started = performance.now();
      const result =
        operation === "launch" && payload
          ? await client.launch(payload)
          : operation === "cancel"
            ? await client.cancel(id)
            : await client.status(id, { activity: "1", resources: "1" });
      if (!current()) return;
      accept(
        result,
        minimum,
        operation,
        recovering,
        performance.now() - started,
      );
    } catch (error) {
      if (current()) fail(error, operation);
    } finally {
      window.clearTimeout(timeout);
    }
  }

  function check() {
    if (!canCheck || request || !active()) return;
    disconnectedAt = undefined;
    display("readingStatus");
    void run("status");
  }
  function launch() {
    if (!active() || !payload || request) return;
    display("submitting");
    void run("launch");
  }
  function cancel() {
    if (!canCancel || !active()) return;
    interrupt();
    notice = "";
    display("requestCancel");
    void run("cancel");
  }
  return {
    id,
    active,
    stop,
    cancel,
    check,
    retry() {
      if (canRetry) launch();
    },
    start(body: Launch, expires: number) {
      authorized = true;
      reviewDeadline = expires;
      payload = body;
      arm();
      launch();
    },
    restore() {
      if (!active()) return;
      display("readingStatus");
      void run("status");
    },
  };
}
