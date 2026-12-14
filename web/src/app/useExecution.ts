import {
  createContext,
  useCallback,
  useLayoutEffect,
  useRef,
  useState,
} from "react";
import { flushSync } from "react-dom";
import {
  generatePath,
  matchPath,
  parsePath,
  useMatch,
  useNavigate,
} from "react-router";
import { type ExecutionView, execution } from "../execution/execution";
import { matches, type Wire } from "../shared/api/validate";
import { paths } from "./paths";

type Launch = (body: Wire["Launch"], deadline: number) => void;
export const LaunchContext = createContext<Launch | null>(null);

function onRoute(id: string) {
  const { pathname = "" } = parsePath(location.hash.slice(1));
  try {
    const path = decodeURI(pathname);
    return (
      matchPath(paths.execution, path.startsWith("/") ? path : `/${path}`)
        ?.params.id === id
    );
  } catch {
    return false;
  }
}

export function useExecution() {
  const navigate = useNavigate();
  const match = useMatch(paths.execution);
  const id = match?.params.id;
  const owner = useRef<ReturnType<typeof execution> | undefined>(undefined);
  const [view, setView] = useState<{ id: string; data: ExecutionView }>();
  const create = useCallback((id: string) => {
    const run = execution(
      id,
      () => onRoute(id),
      (data) => setView({ id, data }),
    );
    owner.current = run;
    return run;
  }, []);
  const stop = useCallback(() => {
    owner.current?.stop();
    owner.current = undefined;
  }, []);
  const launch: Launch = (body, deadline) => {
    if (owner.current || Date.now() >= deadline) return;
    const id = body.assessment_id;
    void navigate(generatePath(paths.execution, { id }));
    create(id).start(body, deadline);
  };
  useLayoutEffect(() => {
    function hide() {
      stop();
      flushSync(() => setView(undefined));
    }
    function resume() {
      owner.current?.active();
    }
    function leave() {
      const current = owner.current;
      if (current && !onRoute(current.id)) hide();
    }
    window.addEventListener("popstate", leave);
    window.addEventListener("pagehide", hide);
    document.addEventListener("visibilitychange", resume);
    return () => {
      stop();
      window.removeEventListener("popstate", leave);
      window.removeEventListener("pagehide", hide);
      document.removeEventListener("visibilitychange", resume);
    };
  }, [stop]);
  useLayoutEffect(() => {
    if (owner.current?.id !== id) {
      stop();
      setView(undefined);
    }
    if (!id || !matches("Id", id)) return;
    let disposed = false;
    function restore() {
      if (!disposed && id && !owner.current && onRoute(id))
        create(id).restore();
    }
    // StrictMode discards the first mount. A user launch already owns its POST.
    queueMicrotask(restore);
    function show(event: PageTransitionEvent) {
      if (event.persisted) restore();
    }
    // Back and Forward may be batched into a single render at the same ID.
    window.addEventListener("popstate", restore);
    window.addEventListener("pageshow", show);
    return () => {
      disposed = true;
      window.removeEventListener("popstate", restore);
      window.removeEventListener("pageshow", show);
    };
  }, [id, create, stop]);
  return {
    launch,
    view: view?.id === id ? view?.data : undefined,
    check: () => owner.current?.check(),
    retry: () => owner.current?.retry(),
    cancel: () => owner.current?.cancel(),
  };
}
