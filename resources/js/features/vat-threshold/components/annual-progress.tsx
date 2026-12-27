import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { Section } from "@/types/shared";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import { Panel } from "@/components/layout/page";
import { Gauge } from "./vat-turnover-widget";

const TurnoverStatus = {
  Normal: "normal",
  ReviewOrder: "reviewOrder",
  Warning: "warning",
  Exceeded: "exceeded",
  Ineligible: "ineligible",
} as const;

export interface AnnualProgress {
  year: number;
  previous: string;
  current: string;
  limit: string;
  share: string;
  above_limit: boolean;
  status: (typeof TurnoverStatus)[keyof typeof TurnoverStatus];
  crossing_id: number;
  start_known: boolean;
}

export function AnnualTurnover({ progress: p }: { progress: AnnualProgress }) {
  const { t } = useTranslation("reports");
  const canEdit = useAccess().writes(Section.Reports);
  const provisional =
    !p.start_known && (p.status === TurnoverStatus.Normal || p.status === TurnoverStatus.Warning);
  return (
    <Panel className="mb-5 flex flex-wrap items-center justify-between gap-4 p-5">
      <div className="grid gap-2">
        <h2 className="text-xl">
          {t("accounting.turnover")} · {p.year}
        </h2>
        <p className="font-heading text-2xl tabular-nums">
          {money(p.current, "EUR")}
          {p.start_known && " / " + money(p.limit, "EUR")}
        </p>
        <p className="text-sm">
          {t("accounting.previous")} · {money(p.previous, "EUR")}
        </p>
        <strong role="status">
          {provisional ? t("accounting.provisional") : t(`accounting.${p.status}`)}
        </strong>
        {!p.start_known && canEdit && (
          <Link className="underline" href="/settings/reports">
            {t("accounting.setYear")}
          </Link>
        )}
        {!p.start_known && !canEdit && <p className="text-sm">{t("accounting.askYear")}</p>}
        {p.start_known && p.crossing_id > 0 && (
          <Link className="underline" href={`/invoices/${p.crossing_id}`}>
            {t("accounting.crossing")}
          </Link>
        )}
      </div>
      {p.start_known && (
        <div className="w-40 pb-4">
          <Gauge share={p.share} exceeded={p.above_limit} />
        </div>
      )}
    </Panel>
  );
}
