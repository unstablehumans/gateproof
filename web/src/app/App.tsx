import { House, Layers, ScanLine } from "lucide-react";
import { type ReactNode, useLayoutEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import {
  HashRouter,
  Link,
  Navigate,
  NavLink,
  Route,
  Routes,
  useLocation,
} from "react-router";
import { ReportRoute, type ReportTransport } from "../report/ReportRoute";
import { Panel } from "../shared/ui/Panel";
import { Status } from "../shared/ui/Status";
import { LanguageProvider, Preferences } from "./Preferences";
import { paths } from "./paths";

type AppProps = { tools?: ReactNode; transport?: ReportTransport | undefined };

function Home() {
  const { t } = useTranslation();
  return (
    <>
      <h1>GateProof</h1>
      <Panel>
        <h2 className="flex items-center gap-2 pb-4">
          <Layers aria-hidden="true" size={17} className="text-secondary" />
          {t("verdicts")}
        </h2>
        <dl>
          {(["blocked", "detected", "missed"] as const).map((key) => (
            <div
              className="grid gap-2 border-t border-line py-4 last:pb-0 sm:grid-cols-[9rem_1fr] sm:items-center"
              key={key}
            >
              <dt>
                <Status value={key.toUpperCase()} />
              </dt>
              <dd className="text-secondary">{t(key)}</dd>
            </div>
          ))}
        </dl>
      </Panel>
    </>
  );
}

function Assessment() {
  const { t } = useTranslation();
  return (
    <>
      <h1>{t("assessment")}</h1>
      <Panel>
        <div className="grid justify-items-center gap-3 py-10 text-secondary">
          <ScanLine size={30} aria-hidden="true" />
          <p>{t("empty")}</p>
        </div>
      </Panel>
    </>
  );
}

function Shell({ tools, transport }: AppProps) {
  const { t } = useTranslation();
  const { pathname } = useLocation();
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
          to="#main"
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
        {tools}
      </header>
      <main id="main" className="shell" ref={main} tabIndex={-1}>
        <div
          className={
            pathname.startsWith(`${paths.assessment}/`)
              ? undefined
              : "mx-auto max-w-4xl"
          }
        >
          <Routes>
            <Route path={paths.home} element={<Home />} />
            <Route path={paths.assessment} element={<Assessment />} />
            <Route
              path={paths.report}
              element={<ReportRoute transport={transport} />}
            />
            <Route path="*" element={<Navigate to={paths.home} replace />} />
          </Routes>
        </div>
      </main>
    </>
  );
}

export function App(props: AppProps) {
  return (
    <LanguageProvider>
      <HashRouter>
        <Shell {...props} />
      </HashRouter>
    </LanguageProvider>
  );
}
