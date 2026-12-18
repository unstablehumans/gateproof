import { FolderTree, GitCommitHorizontal } from "lucide-react";
import { useRef } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { Button } from "../shared/ui/Button";
import { Panel } from "../shared/ui/Panel";
import { TechnicalLabel } from "../shared/ui/Status";

export function Targets({
  inspection,
  languages,
  chosen,
  choose,
  allowed,
  path,
  enterPath,
}: {
  inspection: Wire["Inspection"];
  languages: string[];
  chosen: Wire["Target"] | undefined;
  allowed: boolean;
  path: string;
  enterPath: (value: string) => void;
  choose: (target?: Wire["Target"]) => void;
}) {
  const { t } = useTranslation();
  const { targets, revision, has_repository_config } = inspection;
  const selected = useRef<HTMLInputElement>(null);
  const ids = new Map<string, number>();
  for (const target of targets)
    ids.set(target.id, (ids.get(target.id) ?? 0) + 1);
  return (
    <Panel label={t("setupTargets")}>
      <div className="flex flex-wrap items-center gap-x-4 gap-y-1 border-b border-line pb-4">
        <h2 className="flex items-center gap-2">
          <GitCommitHorizontal
            size={18}
            aria-hidden
            className="text-secondary"
          />
          {t("setupCommit")}
        </h2>
        <TechnicalLabel>{revision}</TechnicalLabel>
        <span className="font-mono text-xs text-secondary sm:ml-auto">
          {t(has_repository_config ? "setupFound" : "setupMissing")}
        </span>
      </div>
      {targets.length === 0 ? (
        <p className="pt-4">{t("setupNoTargets")}</p>
      ) : (
        <fieldset className="mt-4 grid min-w-0 gap-3">
          <legend className="mb-3 flex items-center gap-2 font-semibold">
            <FolderTree aria-hidden size={18} className="text-secondary" />
            {t("setupTargets")}
          </legend>
          {Array.from(targets.entries(), ([position, target]) => {
            const reason =
              ids.get(target.id) !== 1
                ? "setupDuplicate"
                : !languages.includes(target.language)
                  ? "setupUnsupported"
                  : null;
            return (
              <label
                key={position}
                className="flex min-w-0 cursor-pointer items-center gap-3 rounded-md border border-control px-3 py-2 has-disabled:cursor-not-allowed has-checked:border-accent has-checked:bg-selected"
              >
                <input
                  type="radio"
                  name="project-target"
                  className="size-4 shrink-0 accent-accent"
                  disabled={!!reason}
                  ref={chosen?.id === target.id ? selected : null}
                  checked={chosen?.id === target.id}
                  onChange={() => {
                    if (!reason) choose(target);
                  }}
                />
                <span className="grid min-w-0 flex-1 items-baseline gap-x-3 gap-y-1 whitespace-break-spaces sm:grid-cols-[minmax(0,1fr)_minmax(0,1fr)_minmax(0,2fr)]">
                  <strong className="min-w-0">
                    <TechnicalLabel>{target.id}</TechnicalLabel>
                  </strong>
                  <TechnicalLabel>{target.language}</TechnicalLabel>
                  <span className="text-secondary">
                    <TechnicalLabel>{target.path}</TechnicalLabel>
                  </span>
                  {reason && (
                    <span className="text-xs text-attention sm:col-span-full">
                      {t(reason)}
                    </span>
                  )}
                </span>
              </label>
            );
          })}
          {chosen && (
            <Button
              className="justify-self-start border border-control"
              onClick={() => {
                selected.current?.focus();
                choose();
              }}
            >
              {t("configClear")}
            </Button>
          )}
        </fieldset>
      )}
      {allowed && (
        <div className="mt-4 grid min-w-0 gap-2">
          <label htmlFor="target-path" className="font-semibold">
            {t("pathLabel")}
          </label>
          <input
            id="target-path"
            className="min-w-0 rounded-md border border-control bg-canvas px-3 py-2 font-mono"
            autoComplete="off"
            spellCheck={false}
            aria-describedby="path-help"
            value={path}
            onChange={(event) => enterPath(event.target.value)}
          />
          <p id="path-help" className="text-sm text-secondary">
            {t("pathHelp")}
          </p>
        </div>
      )}
    </Panel>
  );
}
