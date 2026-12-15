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
import { ImportReport } from "../import/ImportReport";
import { DemoOverview } from "../report/Overview";
import { ReportRoute } from "../report/ReportRoute";
import { Assessment } from "../setup/Assessment";
import { HelpLink } from "../shared/ui/HelpLink";
import { Brand } from "./Brand";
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
          <Brand />
          <div className="order-last flex w-full flex-wrap items-center justify-between gap-3 md:order-none md:ml-6 md:w-auto md:flex-1">
            <nav
              aria-label={t("navigation")}
              className="flex flex-wrap gap-x-3 sm:gap-x-5 max-[24rem]:[&_svg]:hidden"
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
            <HelpLink topic="help" />
          </div>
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
            <Route path={paths.importReport} element={<ImportReport />} />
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
