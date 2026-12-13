import {
  type ReactNode,
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { ApiFailure, createApi } from "../shared/api/client";
import { matches, type Wire } from "../shared/api/validate";

function failure(e: unknown) {
  if (e instanceof ApiFailure) {
    switch (e.code) {
      case "BAD_REQUEST":
        return "setupBadRequest";
      case "UNSUPPORTED_LANGUAGE":
        return "setupUnsupported";
      case "POLICY_DENIED":
        return "setupDenied";
      case "SERVICE_UNAVAILABLE":
        return "setupUnavailable";
    }
  }
  return "setupFailure";
}

export function setupApi(
  transport: ProjectInput["transport"],
  signal: AbortSignal,
) {
  return createApi(async (request) => {
    const response = await (transport
      ? transport(request, signal)
      : fetch(request, { signal }));
    // A denied response may have a broken body or never finish streaming.
    // The operation still checks its identity before clearing the current draft.
    if (response.status === 401) {
      void response.body?.cancel().catch(() => {});
      throw new ApiFailure("SESSION_UNAVAILABLE", 401);
    }
    return response;
  });
}

export type InspectedProject = {
  inspection: Wire["Inspection"];
  languages: string[];
  active: () => boolean;
};

type View =
  | null
  | "configStale"
  | "setupExpired"
  | "setupInvalid"
  | "setupPending"
  | ReturnType<typeof failure>
  | InspectedProject;

export type ProjectInput = {
  source?: Wire["Source"];
  documentInput?: {
    read: (signal: AbortSignal) => Promise<File>;
    hint: string;
    actions: (edit: (text: string) => void) => ReactNode;
  };
  transport?: (request: Request, signal: AbortSignal) => Promise<Response>;
};
export function useInspection({ source, transport }: ProjectInput) {
  // HashRouter can commit navigation after an awaited response resolves.
  // Ignore the nested skip-link anchor when checking the original route.
  const route = useRef(location.hash.split("#")[1]);
  const onRoute = () => route.current === location.hash.split("#")[1];
  const [url, setUrl] = useState(source?.url ?? "");
  const [ref, setRef] = useState(source?.ref ?? "");
  const [view, setView] = useState<View>(null);
  const inspected = useRef<AbortController | null>(null);
  const pending = useRef<AbortController | null>(null);
  const deadline = useRef<number | undefined>(undefined);
  const timer = useRef<number | undefined>(undefined);

  const cancel = useCallback(() => {
    inspected.current?.abort();
    inspected.current = null;
    pending.current?.abort();
    pending.current = null;
  }, []);

  const expire = useCallback(() => {
    cancel();
    window.clearTimeout(timer.current);
    deadline.current = undefined;
    setUrl("");
    setRef("");
    setView("setupExpired");
  }, [cancel]);

  const live = useCallback(() => {
    if (deadline.current === undefined || Date.now() < deadline.current)
      return true;
    expire();
    return false;
  }, [expire]);

  function arm() {
    if (live() && deadline.current !== undefined)
      timer.current = window.setTimeout(
        arm,
        Math.min(deadline.current - Date.now(), 2147483647),
      );
  }

  useLayoutEffect(() => {
    document.addEventListener("visibilitychange", live);
    return () => {
      document.removeEventListener("visibilitychange", live);
      cancel();
      window.clearTimeout(timer.current);
    };
  }, [live, cancel]);

  function edit(nextUrl: string, nextRef: string) {
    if (!live()) return;
    cancel();
    setView(null);
    setUrl(nextUrl);
    setRef(nextRef);
  }

  async function submit(focusInvalid: () => void) {
    if (pending.current || !onRoute() || !live()) return;
    if (!matches("GitURL", url) || !URL.canParse(url)) {
      setView("setupInvalid");
      focusInvalid();
      return;
    }
    cancel();
    const controller = new AbortController();
    pending.current = controller;
    const { signal } = controller;
    const api = setupApi(transport, signal);
    setView("setupPending");
    // Delivery can race cancellation, including when a 401 arrives late.
    const current = () => !signal.aborted && onRoute() && live();
    try {
      if (deadline.current === undefined) {
        const { expires_at } = await api.bootstrap();
        if (!current()) return;
        const expires = Date.parse(expires_at);
        if (!Number.isFinite(expires)) throw new ApiFailure("INVALID_RESPONSE");
        deadline.current = expires;
        arm();
        if (!current()) return;
      }
      const { languages } = await api.capabilities();
      if (!current()) return;
      const inspection = await api.inspect(ref.trim() ? { url, ref } : { url });
      if (current()) {
        inspected.current = controller;
        setView({ inspection, languages, active: current });
      }
    } catch (error) {
      if (!current()) return;
      if (error instanceof ApiFailure && error.status === 401) expire();
      else setView(failure(error));
    } finally {
      if (pending.current === controller) pending.current = null;
    }
  }

  function stale() {
    cancel();
    setView("configStale");
  }
  return { url, ref, view, submit, edit, expire, stale };
}
