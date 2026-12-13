import { ChevronLeft, ChevronRight, MonitorPlay } from "lucide-react";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { useTranslation } from "react-i18next";
import { matchPath, useLocation, useMatch, useNavigate } from "react-router";
import { App } from "../src/app/App";
import { paths } from "../src/app/paths";
import { Button } from "../src/shared/ui/Button";
import type { Case } from "./cases";
import { localReads } from "./transport";
import "../src/main.css";
import "./preview.css";

declare const __PREVIEW_CASES__: Case[];
const cases = __PREVIEW_CASES__;

function Controls() {
  const { i18n } = useTranslation();
  const ru = i18n.language === "ru";
  const { pathname } = useLocation();
  const navigate = useNavigate();
  const report = useMatch(paths.report);
  const current = cases.findIndex((c) =>
    c.id ? c.id === report?.params.id : matchPath(c.path, pathname),
  );
  const selected = cases[current] ?? cases.find((c) => c.key === "missing");
  function move(delta: number) {
    const item =
      cases[(Math.max(0, current) + delta + cases.length) % cases.length];
    if (item) navigate(item.path);
  }
  return (
    <div className="ui-preview">
      <div className="shell">
        <div className="notice">
          <MonitorPlay aria-hidden size={17} />
          <strong>{ru ? "Превью UI" : "UI Preview"}</strong>
          <span>{ru ? "Синтетические данные" : "Synthetic data"}</span>
        </div>
        <div className="picker">
          <Button
            variant="icon"
            aria-label={ru ? "Предыдущее состояние" : "Previous state"}
            onClick={() => move(-1)}
          >
            <ChevronLeft aria-hidden size={16} />
          </Button>
          <select
            aria-label={ru ? "Экран и состояние" : "Screen and state"}
            value={selected?.key}
            onChange={(e) => {
              const item = cases.find((c) => c.key === e.target.value);
              if (item) navigate(item.path);
            }}
          >
            {cases.map((c) => (
              <option key={c.key} value={c.key}>
                {ru ? c.ru : c.en}
              </option>
            ))}
          </select>
          <Button
            variant="icon"
            aria-label={ru ? "Следующее состояние" : "Next state"}
            onClick={() => move(1)}
          >
            <ChevronRight aria-hidden size={16} />
          </Button>
        </div>
      </div>
    </div>
  );
}

const root = document.getElementById("root");
if (!root) throw new Error("Missing root");
createRoot(root).render(
  <StrictMode>
    <App
      tools={<Controls />}
      transport={(id, signal) => localReads(cases, id, signal)}
    />
  </StrictMode>,
);
