import { Play, ShieldAlert } from "lucide-react";
import { useContext, useState } from "react";
import { useTranslation } from "react-i18next";
import { LaunchContext } from "../app/useExecution";
import { Button } from "../shared/ui/Button";
import { Panel } from "../shared/ui/Panel";
import type { ReviewedSetup } from "./reviewedSetup";
import type { InspectedProject } from "./useInspection";

export function Launch({
  busy,
  binding,
  project,
}: {
  busy: boolean;
  binding: NonNullable<ReviewedSetup["binding"]>;
  project: InspectedProject;
}) {
  const launch = useContext(LaunchContext);
  const { t } = useTranslation();
  const [acknowledged, setAcknowledged] = useState<typeof binding>();
  const accepted = acknowledged === binding;
  return (
    <Panel label={t("nativeTitle")}>
      <h2 className="flex items-center gap-2 text-attention">
        <ShieldAlert aria-hidden size={18} /> {t("nativeTitle")}
      </h2>
      <p className="mt-2" id="native-warning">
        {t("nativeWarning")}
      </p>
      <p className="mt-2 text-secondary">{t("discardDraft")}</p>
      <div className="mt-4 flex flex-wrap items-center justify-between gap-3 border-t border-line pt-4">
        <label className="flex cursor-pointer items-start gap-2">
          <input
            type="checkbox"
            className="mt-0.5 size-4 shrink-0 accent-accent"
            aria-describedby="native-warning"
            checked={accepted}
            onChange={(e) =>
              setAcknowledged(e.target.checked ? binding : undefined)
            }
          />
          {t("nativeConsent")}
        </label>
        <Button
          className="gap-2 border border-accent bg-selected px-4 text-accent! disabled:border-control disabled:bg-transparent disabled:text-secondary!"
          disabled={!accepted || busy}
          onClick={() => {
            if (accepted && !busy && project.active())
              launch?.(
                { ...binding, native_acknowledged: true },
                project.deadline,
              );
          }}
        >
          <Play size={15} aria-hidden />
          {t("launch")}
        </Button>
      </div>
    </Panel>
  );
}
