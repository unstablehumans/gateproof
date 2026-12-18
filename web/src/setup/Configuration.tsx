import { FilePlus2, FileSliders, FileUp, ListChecks } from "lucide-react";
import { useRef } from "react";
import { flushSync } from "react-dom";
import { useTranslation } from "react-i18next";
import vetExample from "../../live/vet.yaml?raw";
import { Button } from "../shared/ui/Button";
import { HelpLink } from "../shared/ui/HelpLink";
import { Panel } from "../shared/ui/Panel";
import { problem } from "./document";
import { Launch } from "./Launch";
import { Review } from "./Review";
import { Selection } from "./Selection";
import { Targets } from "./Targets";
import { type ConfigurationProps, useConfiguration } from "./useConfiguration";

export function Configuration(props: ConfigurationProps) {
  const { t } = useTranslation();
  const {
    project: { inspection, languages },
  } = props;
  const {
    yaml,
    explicit,
    chosen,
    allowed,
    path,
    enterPath,
    targets,
    status,
    diagnostics,
    choose,
    change,
    run,
    busy,
    catalog,
    catalogStatus,
    obsolete,
    review,
    draft,
    edit,
  } = useConfiguration(props);
  const validateButton = useRef<HTMLButtonElement>(null);
  const picker = useRef<HTMLInputElement>(null);
  const editor = useRef<HTMLTextAreaElement>(null);
  const replace = () => !yaml || window.confirm(t("configConfirm"));
  const invalid =
    status === "configInvalid" ||
    status === "configBlank" ||
    status === "configSize";
  const success = status === "configOK" || status === "configLoaded";
  const offerVetExample =
    status === "configDenied" &&
    !explicit &&
    !draft &&
    chosen?.language === "go" &&
    chosen.path === ".";
  return (
    <>
      <Targets
        inspection={{ ...inspection, targets }}
        languages={languages}
        chosen={chosen}
        choose={choose}
        allowed={allowed}
        path={path}
        enterPath={enterPath}
      />
      <Panel label={t("configTitle")}>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex flex-wrap items-center gap-x-3">
            <h2 className="flex items-center gap-2">
              <FileSliders size={18} aria-hidden className="text-secondary" />
              {t("configTitle")}
            </h2>
            <HelpLink topic="helpConfig" />
          </div>
          <fieldset
            aria-label={t("configSource")}
            className="flex max-w-full flex-wrap gap-1 rounded-md border border-control bg-canvas p-1"
          >
            <Button
              aria-pressed={!explicit}
              disabled={!inspection.has_repository_config}
              onClick={() => explicit && change(false)}
            >
              {t("configRepository")}
            </Button>
            <Button
              aria-pressed={explicit}
              onClick={() => !explicit && change(true)}
            >
              {t("configExplicit")}
            </Button>
          </fieldset>
        </div>
        {explicit ? (
          <div className="mt-4 grid min-w-0 gap-2">
            <p id="yaml-hint" className="text-secondary">
              {t("configHint")}
            </p>
            <div className="flex flex-wrap items-center gap-2 max-sm:*:w-full">
              <label htmlFor="yaml" className="mr-auto font-medium">
                {t("configYAML")}
              </label>
              <input
                type="file"
                ref={picker}
                hidden
                accept=".yaml,.yml"
                onChange={(event) => {
                  const file = event.target.files?.[0];
                  event.target.value = "";
                  if (file && replace()) void run("file", file);
                }}
              />
              <Button
                className="gap-1 border border-control"
                aria-disabled={busy}
                onClick={() => {
                  if (!busy) picker.current?.click();
                }}
              >
                <FileUp size={14} aria-hidden />
                {t("configFile")}
              </Button>
              <Button
                className="gap-1 border border-control"
                aria-disabled={busy}
                onClick={() => {
                  if (!busy && replace()) void run("template");
                }}
              >
                <FilePlus2 size={14} aria-hidden />
                {t("configTemplate")}
              </Button>
            </div>
            <textarea
              id="yaml"
              ref={editor}
              autoComplete="off"
              autoCorrect="off"
              spellCheck={false}
              autoCapitalize="off"
              aria-invalid={invalid}
              aria-describedby="yaml-hint config-status"
              rows={6}
              className="min-w-0 w-full resize-y rounded-md border border-control bg-canvas px-3 py-2 font-mono text-xs wrap-anywhere aria-invalid:border-missed"
              value={yaml}
              onChange={(event) => change(true, event.target.value)}
            />
          </div>
        ) : (
          <p className="mt-3 text-secondary">{t("configPrivate")}</p>
        )}
        {catalog && (
          <Selection
            catalog={catalog}
            draft={draft}
            edit={edit}
            invalid={
              status === "selectionMissing" || status === "selectionRejected"
            }
          />
        )}
        {obsolete && (
          <div role="alert" className="mt-4 text-attention">
            {t("catalogConflict")}
          </div>
        )}
        {draft && (
          <div className="mt-3 text-xs text-secondary">
            {t("overrideActive")} ·{" "}
            <code className="text-accent">{draft.profile}</code>
          </div>
        )}
        <div className="mt-4 flex flex-wrap items-center gap-3">
          <Button
            className="gap-2 border border-accent bg-selected px-4 text-accent! hover:underline"
            ref={validateButton}
            aria-disabled={busy || (obsolete && !!draft)}
            onClick={() => {
              if (busy || (obsolete && draft)) return;
              if (explicit && problem(yaml)) editor.current?.focus();
              void run("validate");
            }}
          >
            <ListChecks size={16} aria-hidden />
            {t("configValidate")}
          </Button>
          {!catalog && (
            <Button
              aria-disabled={busy}
              className="h-auto! min-h-8 border border-control py-1"
              onClick={() => {
                if (!busy) void run("catalog");
              }}
            >
              {t(
                obsolete
                  ? draft
                    ? "reloadReset"
                    : "reloadCatalog"
                  : "loadCatalog",
              )}
            </Button>
          )}
          {obsolete && draft && (
            <Button
              className="border border-control"
              onClick={() => {
                validateButton.current?.focus();
                edit(undefined);
              }}
            >
              {t("inheritSelection")}
            </Button>
          )}
          <div
            role="status"
            id="config-status"
            className={
              busy
                ? "text-secondary"
                : success
                  ? "text-accent"
                  : "text-attention"
            }
          >
            {status && <span>{t(status)}</span>}
            {diagnostics.length > 0 && (
              <ul className="mt-2 grid gap-2 text-xs text-primary wrap-anywhere">
                {Array.from(
                  diagnostics.entries(),
                  ([index, { field, reason, line, column }]) => (
                    <li key={index}>
                      {t(`diagnostic_${field}`)} <code>{field}</code> ·{" "}
                      {t(`diagnostic_${reason}`)} <code>{reason}</code>
                      {line && (
                        <>
                          {" "}
                          · {t("reportLine")} {line}
                        </>
                      )}
                      {column && (
                        <>
                          {" "}
                          · {t("configColumn")} {column}
                        </>
                      )}
                    </li>
                  ),
                )}
              </ul>
            )}
          </div>
        </div>
        {offerVetExample && (
          <div className="mt-3 grid gap-2">
            <p id="vet-hint" className="text-secondary">
              {t("configVetHint")}
            </p>
            <Button
              className="h-auto! min-h-8 justify-self-start border border-control py-1"
              aria-describedby="vet-hint"
              aria-disabled={busy}
              onClick={() => {
                if (busy || !replace()) return;
                flushSync(() => change(true, vetExample, "configLoaded"));
                editor.current?.focus();
              }}
            >
              {t("configVetExample")}
            </Button>
          </div>
        )}
        {!catalog && !obsolete && (
          <div className="mt-2 text-xs text-secondary">{t("catalogHint")}</div>
        )}
        <div role="status" className="text-attention">
          {catalogStatus && t(catalogStatus)}
        </div>
      </Panel>
      {review && (
        <Review
          review={review}
          target={path ? review.settings.target_preview?.target : chosen}
        />
      )}
      {review?.binding && (
        <Launch busy={busy} binding={review.binding} project={props.project} />
      )}
    </>
  );
}
