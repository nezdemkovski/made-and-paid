import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { inner } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import { date, money } from "@/lib/format";
import { cn } from "cn";
import type { DealListItem } from "@/types/deals";
import { DealStatus } from "@/types/deals";

export function DealStatusBadge({ deal }: { deal: Pick<DealListItem, "status"> }) {
  const { t } = useTranslation("deals");
  return (
    <Badge
      variant={
        deal.status === DealStatus.Won
          ? "default"
          : deal.status === DealStatus.Lost
            ? "destructive"
            : "outline"
      }
    >
      {t(`status.${deal.status}`)}
    </Badge>
  );
}

export function DealTable({
  deals,
  showSubject = true,
  showStage = false,
}: {
  deals: DealListItem[];
  showSubject?: boolean;
  showStage?: boolean;
}) {
  const { t } = useTranslation("deals");
  const cols = cn(
    "grid items-center gap-x-4 gap-y-1 grid-cols-[1fr_auto]",
    showSubject
      ? "md:grid-cols-[minmax(0,2fr)_minmax(0,1.5fr)_8rem_7rem_9rem]"
      : "md:grid-cols-[minmax(0,2fr)_8rem_7rem_9rem]",
  );
  return (
    <div role="table" aria-label={t("list.label")}>
      <div
        role="row"
        className={cn(
          inner,
          cols,
          "hidden border-b py-2 text-xs text-muted-foreground uppercase md:grid",
        )}
      >
        <span role="columnheader">{t("list.deal")}</span>
        {showSubject && <span role="columnheader">{t("list.subject")}</span>}
        <span role="columnheader">{t("list.status")}</span>
        <span role="columnheader">{t("list.date")}</span>
        <span role="columnheader" className="text-right">
          {t("list.value")}
        </span>
      </div>
      {deals.map((d) => (
        <div role="row" key={d.id} className={cn(inner, cols, "border-b py-2.5")}>
          <span role="cell" className="truncate">
            <Link href={`/deals/${d.id}`}>{d.name}</Link>
          </span>
          {showSubject && (
            <span role="cell" className="hidden truncate md:block">
              <Link href={`/contacts/${d.contact_id}`} className="text-muted-foreground">
                {d.contact_name}
              </Link>
            </span>
          )}
          <span role="cell" className="hidden md:block">
            {showStage && d.status === DealStatus.Open ? (
              d.stage_name
            ) : (
              <DealStatusBadge deal={d} />
            )}
          </span>
          <span role="cell" className="hidden text-muted-foreground md:block">
            {date(d.closed_on ?? d.start_date)}
          </span>
          <span role="cell" className="text-right tabular-nums">
            {d.amount !== null ? money(d.amount, d.currency) : "—"}
          </span>
        </div>
      ))}
    </div>
  );
}

export function ClosedDealList({
  deals,
  showStage,
}: {
  deals: DealListItem[];
  showStage?: boolean;
}) {
  const { t } = useTranslation("deals");
  const cell = "flex gap-1 md:block";
  const label = "text-muted-foreground md:sr-only";
  return (
    <ul aria-label={t("list.label")}>
      {deals.map((d) => (
        <li
          key={d.id}
          className={cn(
            inner,
            "grid gap-x-4 gap-y-1 border-b py-2.5 md:items-center",
            showStage
              ? "md:grid-cols-[minmax(0,2fr)_minmax(0,1fr)_7rem_minmax(0,1.5fr)_9rem]"
              : "md:grid-cols-[minmax(0,2fr)_7rem_minmax(0,1.5fr)_9rem]",
          )}
        >
          <span className={cn(cell, "min-w-0 truncate")}>
            <span className={label}>{t("closed.deal")}</span>
            <Link href={`/deals/${d.id}`}>{d.name}</Link>
          </span>
          {showStage && (
            <span className={cell}>
              <span className={label}>{t("closed.stage")}</span>
              {d.stage_name}
            </span>
          )}
          <span className={cn(cell, "text-muted-foreground")}>
            <span className={label}>{t("closed.date")}</span>
            {date(d.closed_on)}
          </span>
          <span className={cn(cell, "min-w-0 truncate")}>
            <span className={label}>{t("closed.subject")}</span>
            <Link href={`/contacts/${d.contact_id}`} className="text-muted-foreground">
              {d.contact_name}
            </Link>
          </span>
          <span className={cn(cell, "tabular-nums md:text-right")}>
            <span className={label}>{t("closed.value")}</span>
            {d.amount !== null ? money(d.amount, d.currency) : "—"}
          </span>
        </li>
      ))}
    </ul>
  );
}
