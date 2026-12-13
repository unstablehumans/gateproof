import {
  Activity,
  ArrowDown,
  ArrowUp,
  Ban,
  Check,
  ChevronsUp,
  CircleDashed,
  CircleHelp,
  CircleStop,
  CircleX,
  Clock,
  Eye,
  Flag,
  GitBranch,
  ListOrdered,
  type LucideIcon,
  Minus,
  OctagonAlert,
  Settings,
  SkipForward,
  Timer,
  TriangleAlert,
  X,
} from "lucide-react";
import { useTranslation } from "react-i18next";

type Cue = readonly [LucideIcon, string];

const outcomes = new Map<string, Cue>([
  ["BLOCKED", [Check, "text-blocked"]],
  ["DETECTED", [Eye, "text-detected"]],
  ["MISSED", [X, "text-missed"]],
  ["NOT_APPLICABLE", [SkipForward, "text-secondary"]],
  ["CANCELLED", [CircleStop, "text-secondary"]],
  ["INVALID", [Ban, "text-attention"]],
  ["INCONCLUSIVE", [CircleHelp, "text-attention"]],
  ["ERROR", [OctagonAlert, "text-attention"]],
  ["TIMEOUT", [Timer, "text-attention"]],
  ["QUEUED", [Clock, "text-secondary"]],
  ["PREPARING", [Settings, "text-accent"]],
  ["BASELINE", [GitBranch, "text-accent"]],
  ["RUNNING", [Activity, "text-accent"]],
  ["FINALIZING", [ListOrdered, "text-accent"]],
  ["COMPLETED", [Flag, "text-primary"]],
  ["BASELINE_FAILED", [CircleX, "text-attention"]],
  ["FAILED", [TriangleAlert, "text-attention"]],
]);

const severities = new Map<string, Cue>([
  ["critical", [ChevronsUp, "text-missed"]],
  ["high", [ArrowUp, "text-attention"]],
  ["medium", [Minus, "text-primary"]],
  ["low", [ArrowDown, "text-secondary"]],
]);

export function TechnicalLabel({ children }: { children: string }) {
  return <code className="wrap-anywhere font-mono text-xs">{children}</code>;
}

function Label({
  value,
  cues,
}: {
  value: string;
  cues: ReadonlyMap<string, Cue>;
}) {
  const { t } = useTranslation();
  const cue = cues.get(value);
  const [Icon, color] = cue ?? [CircleHelp, "text-secondary"];
  return (
    <span className={`status-label ${color}`}>
      <Icon aria-hidden="true" size={16} />
      {cue ? value : t("unknown")}
    </span>
  );
}

type StatusProps = {
  value: string;
  severity?: string;
  incomplete?: boolean;
};

export function Status({ value, severity, incomplete }: StatusProps) {
  const { t } = useTranslation();
  return (
    <span className="inline-flex flex-wrap items-center gap-2">
      <Label value={value} cues={outcomes} />
      {severity !== undefined && <Label value={severity} cues={severities} />}
      {incomplete && (
        <span className="inline-flex items-center gap-1 text-xs text-attention">
          <CircleDashed aria-hidden="true" size={15} />
          {t("incomplete")}
        </span>
      )}
    </span>
  );
}
