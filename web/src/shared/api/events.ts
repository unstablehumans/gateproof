import { matches, type Wire } from "./validate";

export function streamUrl(id: string, after: number) {
  if (!matches("Id", id) || !Number.isSafeInteger(after) || after < 0)
    throw new RangeError("INVALID_CURSOR");
  return `/api/v1/assessments/${id}/events?activity=1&after=${after}`;
}

type Update =
  | { action: "apply"; event: Wire["Event"] }
  | { action: "ignore" }
  | { action: "refresh"; event?: Wire["Event"] };

// EventSource has already parsed the frame. Only contiguous data may advance state.
export function decodeEvent(
  id: string,
  after: number,
  message: Pick<MessageEvent<string>, "lastEventId" | "data">,
): Update {
  let event: unknown;
  try {
    event = JSON.parse(message.data);
  } catch {
    return { action: "refresh" };
  }
  if (
    !matches("Event", event) ||
    event.assessment_id !== id ||
    message.lastEventId !== String(event.sequence)
  )
    return { action: "refresh" };
  if (event.sequence <= after) return { action: "ignore" };
  if (event.sequence !== after + 1) return { action: "refresh" };
  if (
    event.kind === "state_changed" &&
    matches("Terminal", event.payload.state)
  )
    return { action: "refresh", event };
  return { action: "apply", event };
}
