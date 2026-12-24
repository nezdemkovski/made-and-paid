import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { money } from "@/lib/format";
import { Panel } from "@/components/layout/page";
import { Gauge } from "./vat-turnover-widget";

export interface AnnualProgress {
  year: number;
  previous: string;
  current: string;
  limit: string;
  share: string;
  status: "normal" | "warning" | "exceeded" | "ineligible";
  crossing_id: number;
  start_known: boolean;
}

export function AnnualTurnover({ progress: p }: { progress: AnnualProgress }) {
  const { t } = useTranslation("reports");
  return (
    <Panel className="mb-5 flex flex-wrap items-center justify-between gap-4 p-5">
      <div className="grid gap-2">
        <h2 className="text-xl">
          {t("accounting.turnover")} · {p.year}
        </h2>
        <p className="font-heading text-2xl tabular-nums">
          {money(p.current, "EUR")} / {money(p.limit, "EUR")}
        </p>
        <p className="text-sm">
          {t("accounting.previous")} · {money(p.previous, "EUR")}
        </p>
        <strong role="status">{t(`accounting.${p.status}`)}</strong>
        {!p.start_known && (
          <Link className="underline" href="/settings/reports">
            {t("accounting.setYear")}
          </Link>
        )}
        {p.crossing_id > 0 && (
          <Link className="underline" href={`/invoices/${p.crossing_id}`}>
            {t("accounting.crossing")}
          </Link>
        )}
      </div>
      <div className="w-40 pb-4">
        <Gauge share={p.share} exceeded={p.status === "exceeded" || p.status === "ineligible"} />
      </div>
    </Panel>
  );
}
