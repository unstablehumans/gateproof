import { ScrollText } from "lucide-react";
import { useLayoutEffect, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { nativeLogWarning } from "../shared/i18n/messages";
import { Button } from "../shared/ui/Button";
import { Panel } from "../shared/ui/Panel";

function Summary({ log }: { log: Wire["TimedLog"] }) {
  const { t, i18n } = useTranslation();
  switch (log.code) {
    case "state":
      return [t("logState"), log.state].join(" · ");
    case "baseline_finished":
      return [t("baseline"), t(`baseline_${log.outcome}`)].join(" · ");
    case "scenario_started":
    case "mutation_applied":
      return [log.scenario_id, t(`log_${log.code}`)].join(" · ");
    case "gate_started":
    case "gate_ended":
    case "gate_completed": {
      const details = [log.scenario_id ?? t("baseline"), log.gate_name];
      if (log.code === "gate_completed") {
        details.push(t(log.successful ? "gatePassed" : "gateFailed"));
        if (log.exit_code !== undefined && log.exit_code >= 0)
          details.push(`${t("exitCode")} ${log.exit_code}`);
        if (log.duration_ms !== undefined)
          details.push(`${log.duration_ms} ${t("logMs")}`);
        if (log.failure) details.push(t(`failure_${log.failure}`));
        if (log.timed_out && log.failure !== "timeout")
          details.push(t("timedOut"));
      } else details.push(t(`log_${log.code}`));
      return details.join(" · ");
    }
    case "scenario_completed":
      return [log.scenario_id, t("logVerdict"), log.verdict].join(" · ");
    case "cleanup_finished":
      return t(log.successful ? "cleaned" : "cleanupFailed");
    case "native_warning":
      return nativeLogWarning[i18n.language === "ru" ? "ru" : "en"];
    case "report_unavailable":
    case "report_available":
    case "cleanup_started":
    case "warning":
      return t(`log_${log.code}`);
  }
}

function anchor(list: HTMLOListElement) {
  const top = list.getBoundingClientRect().top;
  for (const item of list.children) {
    const bounds = item.getBoundingClientRect();
    if (bounds.bottom > top) return { item, offset: bounds.top - top };
  }
}

export function ExecutionLog({ run }: { run: Wire["Snapshot"] }) {
  const { t } = useTranslation();
  const list = useRef<HTMLOListElement>(null);
  const [follow, setFollow] = useState(true);
  const restoredTop = useRef(0);
  const position = useRef<ReturnType<typeof anchor>>(undefined);
  // Stable sequence keys keep a retained row mounted when the tail rolls over.
  useLayoutEffect(() => {
    const node = list.current;
    if (!node) return;
    // Keep keyboard access when an initially short list wraps on resize.
    node.tabIndex = 0;
    const restore = () => {
      const saved = position.current;
      if (follow) node.scrollTop = node.scrollHeight;
      else if (saved && node.contains(saved.item)) {
        node.scrollTop +=
          saved.item.getBoundingClientRect().top -
          node.getBoundingClientRect().top -
          saved.offset;
      } else node.scrollTop = 0;
      restoredTop.current = node.scrollTop;
      position.current = anchor(node);
    };
    restore();
    window.addEventListener("resize", restore);
    return () => window.removeEventListener("resize", restore);
  });
  return (
    <Panel label={t("runLogs")}>
      <div className="mb-3 flex flex-wrap items-center justify-between gap-2">
        <h2 className="flex items-center gap-2">
          <ScrollText aria-hidden size={18} />
          {t("runLogs")}
        </h2>
        {!!run.logs.length && (
          <Button
            className="border border-control"
            onClick={() => setFollow(!follow)}
          >
            {t(follow ? "pauseLog" : "resumeLog")}
          </Button>
        )}
      </div>
      {run.truncated && (
        <p className="mb-2 text-attention">{t("logsTruncated")}</p>
      )}
      {!run.logs.length ? (
        <p className="text-secondary">{t("logsEmpty")}</p>
      ) : (
        <ol
          ref={list}
          aria-label={t("logHistory")}
          className="max-h-80 overflow-auto rounded bg-canvas px-3 font-mono text-xs [overflow-anchor:none] divide-y divide-line"
          onScroll={({ currentTarget: node }) => {
            // Restoring an anchor can itself dispatch scroll after a render.
            if (node.scrollTop === restoredTop.current) return;
            restoredTop.current = node.scrollTop;
            position.current = anchor(node);
            setFollow(
              node.scrollHeight - node.clientHeight - node.scrollTop <= 1,
            );
          }}
        >
          {run.logs.map((log, index) => (
            <li
              key={"code" in log ? log.sequence : `plain-${index}`}
              className="py-2"
            >
              <div className="flex flex-wrap gap-x-3">
                {"code" in log && (
                  <time className="text-secondary" dateTime={log.recorded_at}>
                    {log.recorded_at.replace("T", " ").replace("Z", " UTC")}
                  </time>
                )}
                <span
                  className={
                    log.level === "error"
                      ? "text-missed"
                      : log.level === "warning"
                        ? "text-attention"
                        : "text-accent"
                  }
                >
                  {t(`level_${log.level}`)}
                </span>
              </div>
              <span className="whitespace-pre-wrap">
                {"code" in log ? <Summary log={log} /> : log.message}
              </span>
            </li>
          ))}
        </ol>
      )}
    </Panel>
  );
}
