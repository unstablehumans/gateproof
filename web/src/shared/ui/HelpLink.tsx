import { ArrowUpRight, CircleHelp } from "lucide-react";
import { useTranslation } from "react-i18next";

// Never carry the current route, a project URL or any report data into help.
const destinations = {
  help: "",
  helpStart: "web-start/",
  helpSource: "assessment/?interface=web#source",
  helpConfig: "configuration/?interface=web#validate",
  helpSelection: "assessment/?interface=web#selection",
  helpProgress: "assessment/?interface=web#run",
  helpMetrics: "reports/?interface=web#metrics",
  helpEvidence: "reports/?interface=web#investigate",
};

export function HelpLink({ topic }: { topic: keyof typeof destinations }) {
  const { t, i18n } = useTranslation();
  const base = i18n.language === "ru" ? "/docs/ru/" : "/docs/";
  const header = topic === "help";
  return (
    <a
      className={
        header
          ? "inline-flex h-8 items-center gap-1.5 rounded-md border border-control px-2 text-xs font-medium text-secondary hover:bg-selected hover:text-primary"
          : "inline-flex min-h-6 items-center gap-1 text-xs font-medium text-accent underline underline-offset-2 hover:text-primary"
      }
      href={base + destinations[topic]}
      target="_blank"
      rel="noopener noreferrer"
      title={t("helpNewTab")}
      aria-description={t("helpNewTab")}
    >
      {header && <CircleHelp size={15} aria-hidden />}
      {t(topic)}
      {!header && <ArrowUpRight size={14} aria-hidden />}
    </a>
  );
}

export function ReportHelp() {
  return (
    <div className="col-span-full flex flex-wrap gap-x-4 gap-y-1">
      <HelpLink topic="helpMetrics" />
      <HelpLink topic="helpEvidence" />
    </div>
  );
}
