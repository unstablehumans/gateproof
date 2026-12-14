import { House, ScanLine } from "lucide-react";
import { useLayoutEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import {
  HashRouter,
  Link,
  Navigate,
  NavLink,
  Route,
  Routes,
  useLocation,
  useMatch,
} from "react-router";
import { ExecutionRoute } from "../execution/ExecutionRoute";
import { demoReport } from "../home/demoReport";
import { Home } from "../home/Home";
import { DemoOverview } from "../report/Overview";
import { ReportRoute } from "../report/ReportRoute";
import { Assessment } from "../setup/Assessment";
import { LanguageProvider, Preferences } from "./Preferences";
import { paths } from "./paths";
import { LaunchContext, useExecution } from "./useExecution";

function Shell() {
  const { t } = useTranslation();
  const { pathname, search } = useLocation();
  const execution = useExecution();
  const demo = useMatch(paths.demo);
  const main = useRef<HTMLElement>(null);
  const previous = useRef(pathname);

  useLayoutEffect(() => {
    if (previous.current !== pathname) main.current?.focus();
    previous.current = pathname;
  }, [pathname]);

  return (
    <>
      <header className="border-b border-line bg-panel">
        <Link
          to={{ search: demo ? "" : search, hash: "#main" }}
          replace
          className="skip"
          onClick={() => main.current?.focus()}
        >
          {t("skip")}
        </Link>
        <div className="shell flex flex-wrap items-center justify-between gap-x-3">
          <div className="flex min-h-12 items-center gap-2 text-lg font-bold tracking-tight">
            <svg
              aria-hidden="true"
              width="26"
              height="26"
              viewBox="0 0 28 28"
              fill="none"
              stroke="currentColor"
              strokeWidth="3"
              className="text-accent"
            >
              <path d="M3 25V5l11-3 11 3v9M9 24V10l5-1.6 5 1.6v3M14 19l5 5 8-9" />
            </svg>
            GateProof
          </div>
          <nav
            aria-label={t("navigation")}
            className="order-last flex w-full flex-wrap gap-x-5 sm:order-none sm:mr-auto sm:ml-6 sm:w-auto"
          >
            <NavLink to={paths.home} end>
              <House size={16} aria-hidden="true" />
              {t("home")}
            </NavLink>
            <NavLink to={paths.assessment}>
              <ScanLine size={16} aria-hidden="true" />
              {t("assessment")}
            </NavLink>
          </nav>
          <Preferences />
        </div>
      </header>
      <main id="main" className="shell" ref={main} tabIndex={-1}>
        <div
          className={
            demo || pathname.startsWith(`${paths.assessment}/`)
              ? undefined
              : "mx-auto max-w-4xl"
          }
        >
          <Routes>
            <Route path={paths.home} element={<Home />} />
            <Route
              path={paths.demo}
              element={<DemoOverview report={demoReport} />}
            />
            <Route
              path={paths.assessment}
              element={
                <LaunchContext.Provider value={execution.launch}>
                  <Assessment key={pathname + search} />
                </LaunchContext.Provider>
              }
            />
            <Route
              path={paths.execution}
              element={<ExecutionRoute {...execution} />}
            />
            <Route path={paths.report} element={<ReportRoute />} />
            <Route path="*" element={<Navigate to={paths.home} replace />} />
          </Routes>
        </div>
      </main>
    </>
  );
}

export function App() {
  return (
    <LanguageProvider>
      <HashRouter>
        <Shell />
      </HashRouter>
    </LanguageProvider>
  );
}
