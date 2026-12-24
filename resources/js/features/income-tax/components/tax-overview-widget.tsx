import { useState } from "react";
import { Link } from "@inertiajs/react";
import { Trans, useTranslation } from "react-i18next";
import { WidgetEmpty, WidgetFrame } from "@/features/dashboard/components/widget-frame";
import { WidgetSize } from "@/types/dashboard";
import {
  CalculatorIcon,
  ShieldCheckIcon,
  HeartIcon,
  StampIcon,
  ChevronDownIcon,
} from "@/components/icons";
import { money } from "@/lib/format";
import {
  AccountingType,
  TaxTab,
  TaxKind,
  type TaxEstimate,
  type UnavailableTaxYear,
} from "@/types/taxes";
import { taxesHref } from "../lib/links";
import { cn } from "cn";
import { Button } from "@/components/ui/button";

const symbols = {
  [TaxKind.Social]: ShieldCheckIcon,
  [TaxKind.Health]: HeartIcon,
  [TaxKind.IncomeTax]: StampIcon,
};

function YearBadge({ year }: { year: number }) {
  return (
    <span className="shrink-0 -rotate-3 rounded-md border border-ink bg-gold px-2 py-0.5 font-heading text-body text-ink">
      {year}
    </span>
  );
}

export function TaxOverviewWidget({
  data,
  currency,
  size,
}: {
  data: TaxEstimate | UnavailableTaxYear;
  currency: string;
  size: WidgetSize;
}) {
  if (!("rows" in data)) return <UnavailableOverview data={data} size={size} />;
  return <EstimateOverview data={data} currency={currency} size={size} />;
}

function UnavailableOverview({ data, size }: { data: UnavailableTaxYear; size: WidgetSize }) {
  const { t } = useTranslation("taxes");
  const earlier = data.years.filter((y) => y < data.year).at(-1);
  return (
    <WidgetFrame
      title={t("overview.title")}
      size={size}
      icon={CalculatorIcon}
      action={<YearBadge year={data.year} />}
    >
      <WidgetEmpty icon={CalculatorIcon}>
        {t("overview.unavailable", { year: data.year })}
        {earlier ? (
          <>
            {" "}
            <Link href={taxesHref(earlier)} className="font-semibold">
              {t("overview.openYear", { year: earlier })}
            </Link>
          </>
        ) : null}
      </WidgetEmpty>
    </WidgetFrame>
  );
}

function EstimateOverview({
  data,
  currency,
  size,
}: {
  data: TaxEstimate;
  currency: string;
  size: WidgetSize;
}) {
  const { t } = useTranslation("taxes");
  const [expanded, setExpanded] = useState(false);
  const small = size === WidgetSize.Small;
  const details = !small && expanded;
  const amount = (value: string) => money(value, currency);
  return (
    <WidgetFrame
      title={t("overview.title")}
      size={size}
      icon={CalculatorIcon}
      action={<YearBadge year={data.year} />}
    >
      <div className={cn("flex flex-1 flex-col justify-center", !small && "gap-4 @3xl/slot:gap-6")}>
        <dl
          className={cn(
            "relative grid gap-2",
            !small &&
              "rounded-t-xl border border-b-0 border-ink bg-paper px-4 py-3 text-ink @3xl/slot:px-6 @3xl/slot:py-4",
          )}
        >
          {data.rows.map((r, i) => {
            const Icon = symbols[r.kind];
            return (
              <div
                key={r.kind}
                className={cn(
                  "grid grid-cols-[1fr_auto] items-center gap-x-2 gap-y-1",
                  !small && i > 0 && "border-t border-dashed border-ink/30 pt-2",
                  !small && !details && "py-1 @md/slot:py-3",
                )}
              >
                <dt className="col-start-1 row-start-1 flex items-center gap-2 text-body font-medium @3xl/slot:text-lg">
                  <Icon
                    className={small ? "size-5 shrink-0" : "size-6 shrink-0 @3xl/slot:size-8"}
                  />
                  {t(`kind.${r.kind}`)}
                </dt>
                <dd
                  className={cn(
                    "col-start-2 row-start-1 text-right font-heading leading-tight font-bold tabular-nums",
                    small ? "text-body" : "text-base @md/slot:text-xl @3xl/slot:text-2xl",
                    r.owed && (small ? "text-destructive" : "text-print-danger"),
                  )}
                >
                  {amount(r.difference)}
                </dd>
                {details && (
                  <dd className="col-span-2 flex justify-between gap-2 text-body">
                    <span>{t("overview.underpayment")}</span>
                    <b>{amount(r.underpayment)}</b>
                  </dd>
                )}
              </div>
            );
          })}
          {!small && (
            <svg
              aria-hidden
              className="absolute -bottom-2 left-0 h-2 w-full"
              viewBox="0 0 400 8"
              preserveAspectRatio="none"
            >
              <path
                d={"M0 0" + "l10 7 10 -7".repeat(20)}
                className="fill-paper stroke-ink"
                vectorEffect="non-scaling-stroke"
              />
            </svg>
          )}
        </dl>
        {!small && (
          <div className="mt-1 flex flex-col gap-1 text-body leading-snug @3xl/slot:text-base">
            {details ? (
              <p>
                {t("overview.profitNote", {
                  income: amount(data.income),
                  profit: amount(data.profit),
                })}
              </p>
            ) : (
              <>
                <Link href="/settings/taxes/profile" className="w-fit font-semibold">
                  {data.accounting_type === AccountingType.FlatRate && !data.mixed_rates
                    ? t("overview.flatRate", { rate: data.applied_flat_rate })
                    : t(`accountingType.${data.accounting_type}`)}
                </Link>
                <p>
                  <Trans
                    t={t}
                    i18nKey="overview.settingsLinks"
                    components={{
                      advances: <Link href={taxesHref(data.year)} />,
                      deductions: <Link href={taxesHref(data.year, TaxTab.Deductions)} />,
                    }}
                  />
                </p>
              </>
            )}
          </div>
        )}
      </div>
      {!small && (
        <div>
          <Button
            variant="outline"
            size="sm"
            aria-expanded={details}
            onClick={() => setExpanded(!expanded)}
          >
            {t("overview.details")}
            <ChevronDownIcon className={cn("size-4", details && "rotate-180")} />
          </Button>
        </div>
      )}
    </WidgetFrame>
  );
}
TaxOverviewWidget.field = "taxOverview" as const;
TaxOverviewWidget.icon = CalculatorIcon;
TaxOverviewWidget.artwork = () => (
  <>
    <path d="M47 22h74v52l-9-5-9 5-9-5-9 5-9-5-9 5-10-5-10 5Z" className="fill-gold" />
    <path d="M56 34h24m-24 12h19m-19 12h23m16-24h14m-14 12h14m-14 12h14" strokeWidth="4" />
  </>
);
