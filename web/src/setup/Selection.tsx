import { Library } from "lucide-react";
import { useLayoutEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { HelpLink } from "../shared/ui/HelpLink";
import { TechnicalLabel } from "../shared/ui/Status";

import type { Draft } from "./selectionDraft";

type Props = {
  catalog: Wire["Catalog"];
  draft: Draft | undefined;
  edit: (next: Draft | undefined) => void;
  invalid: boolean;
};

function Filters({
  kind,
  value,
  draft,
  edit,
}: { kind: "categories" | "ids"; value: string } & Pick<
  Props,
  "draft" | "edit"
>) {
  const { t } = useTranslation();
  if (!draft) return null;
  return (
    <div className="flex flex-wrap gap-3 text-xs">
      {(["include", "exclude"] as const).map((action) => {
        const list = draft[action]?.[kind] ?? [];
        return (
          <label
            key={action}
            className="flex min-h-7 cursor-pointer items-center gap-1.5"
          >
            <input
              type="checkbox"
              className="size-4 accent-accent"
              checked={list.includes(value)}
              aria-label={[
                t(action),
                t(kind === "ids" ? "actionScenario" : "actionCategory"),
                value,
              ].join(" ")}
              onChange={(event) =>
                edit({
                  ...draft,
                  [action]: {
                    ...draft[action],
                    [kind]: event.target.checked
                      ? [...list, value]
                      : list.filter((item) => item !== value),
                  },
                })
              }
            />
            {t(action)}
          </label>
        );
      })}
    </div>
  );
}

export function Selection({ catalog, draft, edit, invalid }: Props) {
  const { t, i18n } = useTranslation();
  const locale = i18n.language === "ru" ? "ru" : "en";
  const title = useRef<HTMLHeadingElement>(null);
  useLayoutEffect(() => {
    if (document.activeElement === document.body) title.current?.focus();
  }, []);
  return (
    <section
      aria-label={t("selectionTitle")}
      className="mt-5 grid min-w-0 gap-4 border-y border-line py-4 wrap-anywhere"
    >
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h3
          ref={title}
          tabIndex={-1}
          className="flex items-center gap-2 font-semibold"
        >
          <Library aria-hidden size={17} className="text-secondary" />
          {t("selectionTitle")}
        </h3>
        <div className="text-xs text-secondary">
          {t("catalog")} ·{" "}
          <TechnicalLabel>{catalog.catalog_version}</TechnicalLabel>
        </div>
      </div>
      <fieldset
        aria-invalid={invalid}
        aria-describedby={
          invalid ? "profile-help config-status" : "profile-help"
        }
        className="min-w-0"
      >
        <legend className="mb-2 font-medium">{t("profile")}</legend>
        <div className="flex flex-wrap gap-2">
          {[undefined, ...catalog.profiles].map((profile) => (
            <label
              key={profile ?? "inherit"}
              className="flex min-h-9 cursor-pointer items-center gap-2 rounded-md border border-control px-3 text-xs has-checked:bg-selected has-checked:border-accent has-checked:font-semibold"
            >
              <input
                type="radio"
                name="scenario-profile"
                className="size-4 accent-accent"
                checked={draft?.profile === profile}
                onChange={() =>
                  edit(profile ? { ...draft, profile } : undefined)
                }
              />
              {profile ?? t("inheritSelection")}
            </label>
          ))}
        </div>
        <p id="profile-help" className="mt-2 text-xs text-secondary">
          {draft ? (
            <>
              {t(`${draft.profile}Hint`)} {t("filterHint")}
            </>
          ) : (
            t("inheritHint")
          )}
        </p>
        <HelpLink topic="helpSelection" />
      </fieldset>
      <div className="grid gap-3">
        {catalog.categories.map((category) => (
          <div key={category} className="min-w-0 rounded-md border border-line">
            <div className="flex flex-wrap items-center justify-between gap-2 rounded-t-md bg-selected px-3 py-2">
              <h4 className="font-semibold">
                <TechnicalLabel>{category}</TechnicalLabel>
              </h4>
              <Filters
                kind="categories"
                value={category}
                draft={draft}
                edit={edit}
              />
            </div>
            {catalog.scenarios
              .filter((s) => s.category === category)
              .map((s) => (
                <div
                  key={s.id}
                  className="flex flex-wrap items-start justify-between gap-2 border-t border-line p-3"
                >
                  <div className="min-w-0">
                    <div className="flex flex-wrap items-center gap-x-3 gap-y-1">
                      <strong className="text-accent">
                        <TechnicalLabel>{s.id}</TechnicalLabel>
                      </strong>
                      <span className="font-medium">
                        {s.description[locale]}
                      </span>
                    </div>
                    <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 text-xs text-secondary">
                      <TechnicalLabel>{s.severity}</TechnicalLabel>
                      <span>
                        {t(s.optional ? "catalogOptional" : "catalogCore")}
                      </span>
                      <span>
                        {t("scenarioVersion")} {s.version}
                      </span>
                      {s.cwe && <TechnicalLabel>{s.cwe}</TechnicalLabel>}
                      {s.languages.length > 0 && (
                        <TechnicalLabel>
                          {s.languages.join(", ")}
                        </TechnicalLabel>
                      )}
                    </div>
                    <details className="mt-1 text-xs text-secondary">
                      <summary className="w-fit cursor-pointer hover:text-primary">
                        {t("catalogApplies")}
                      </summary>
                      <div className="mt-1 text-primary">
                        {s.applicability[locale]}
                      </div>
                    </details>
                  </div>
                  <Filters kind="ids" value={s.id} draft={draft} edit={edit} />
                </div>
              ))}
          </div>
        ))}
      </div>
      <p className="text-xs text-secondary">{t("catalogHelp")}</p>
    </section>
  );
}
