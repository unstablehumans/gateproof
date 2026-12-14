import { Library } from "lucide-react";
import { useLayoutEffect, useRef } from "react";
import { useTranslation } from "react-i18next";
import type { Wire } from "../shared/api/validate";
import { TechnicalLabel } from "../shared/ui/Status";

export function Selection({ catalog }: { catalog: Wire["Catalog"] }) {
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
      <div className="grid gap-3">
        {catalog.categories.map((category) => (
          <div key={category} className="min-w-0 rounded-md border border-line">
            <div className="rounded-t-md bg-selected px-3 py-2">
              <h4 className="font-semibold">
                <TechnicalLabel>{category}</TechnicalLabel>
              </h4>
            </div>
            {catalog.scenarios
              .filter((s) => s.category === category)
              .map((s) => (
                <div key={s.id} className="border-t border-line p-3">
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
                </div>
              ))}
          </div>
        ))}
      </div>
      <p className="text-xs text-secondary">{t("catalogHelp")}</p>
    </section>
  );
}
