import { ChevronLeft, ChevronRight, MonitorPlay } from "lucide-react";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { useTranslation } from "react-i18next";
import { matchPath, useLocation, useMatch, useNavigate } from "react-router";
import { App } from "../src/app/App";
import { paths } from "../src/app/paths";
import { Assessment } from "../src/setup/Assessment";
import { Button } from "../src/shared/ui/Button";
import type { Case } from "./cases";
import {
  editorSteps,
  resolveEditors,
  sampleEdit,
  sampleFile,
} from "./configuration";
import { localSetup } from "./setup";
import { localReads } from "./transport";
import "../src/main.css";
import "./preview.css";

declare const __PREVIEW_CASES__: Case[];
const cases = resolveEditors(__PREVIEW_CASES__);

function Setup() {
  const ru = useTranslation().i18n.language === "ru";
  const { pathname, search } = useLocation();
  const selected = cases.find((c) => c.setup && c.path === pathname + search);
  const item = selected ?? cases.find((c) => c.key === "project");
  if (!item?.setup) throw Error("Missing project example");
  return (
    <Assessment
      key={pathname + search}
      initialOpen={!!selected}
      source={item.setup.source}
      documentInput={{
        read: (signal) => sampleFile(item.key, signal),
        hint: ru
          ? "Используйте готовые примеры. Файл и проверка имитируются локально."
          : "Use the supplied examples. File loading and validation run locally with synthetic data.",
        actions: (edit) => (
          <Button
            className="border border-control"
            onClick={() => edit(sampleEdit(item.key))}
          >
            {ru ? "Изменить пример" : "Apply sample edit"}
          </Button>
        ),
      }}
      transport={(request, signal) => localSetup(item, request, signal)}
    />
  );
}

function Controls() {
  const { i18n } = useTranslation();
  const ru = i18n.language === "ru";
  const { pathname, search } = useLocation();
  const navigate = useNavigate();
  const report = useMatch(paths.report);
  const setup = cases.findIndex((c) => c.setup && c.path === pathname + search);
  const current =
    setup >= 0
      ? setup
      : cases.findIndex((c) =>
          c.id
            ? c.id === report?.params.id
            : !c.setup && matchPath(c.path, pathname),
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
        {pathname === paths.assessment && (
          <span className="setup-notice">
            {selected?.key.startsWith("config-")
              ? editorSteps(selected.key, ru)
              : ru
                ? "Примеры только для чтения. Выберите пример и нажмите «Проверить проект». Чтобы начать заново, обновите страницу."
                : "Read-only examples. Choose a case and select Inspect project. Reload to reset."}
          </span>
        )}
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
      assessment={<Setup />}
      tools={<Controls />}
      transport={(id, signal) => localReads(cases, id, signal)}
    />
  </StrictMode>,
);
