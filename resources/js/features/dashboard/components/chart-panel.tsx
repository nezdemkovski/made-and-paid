import type { WidgetProps } from "@/features/dashboard/lib/widget";
import { useState } from "react";
import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import {
  ArrowUpRightIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  TargetIcon,
  FileClockIcon,
  CalendarCheckIcon,
  CoinsIcon,
  ArrowLeftRightIcon,
  StampIcon,
  ChartNoAxesColumnIcon,
} from "@/components/icons";

import { isZero } from "../lib/panels";
import { WidgetFrame, WidgetEmpty } from "./widget-frame";
import { IncomeChart } from "@/components/common/income-chart";
import { bucketLabel } from "@/features/reports/lib/buckets";
import { Segmented } from "@/components/common/segmented";
import { Button } from "@/components/ui/button";
import { useShellProps } from "@/features/navigation/lib/shell-props";
import { useReload } from "@/lib/lookups";
import { money } from "@/lib/format";
import { cn } from "cn";
import type { DashboardChartData } from "@/types/dashboard";
import { DashboardChart, WidgetSize } from "@/types/dashboard";
import { ReportBasis, ReportPeriod } from "@/types/reports";
import { reportHref } from "@/features/reports/lib/search";

const icons = {
  [DashboardChart.IssuedOn]: FileClockIcon,
  [DashboardChart.IssuedOnWithUnpaid]: CoinsIcon,
  [DashboardChart.PaidOn]: CalendarCheckIcon,
  [DashboardChart.TaxableFulfillmentDue]: StampIcon,
  [DashboardChart.Cashflow]: ArrowLeftRightIcon,
};
const basis = {
  [DashboardChart.IssuedOn]: ReportBasis.Issued,
  [DashboardChart.IssuedOnWithUnpaid]: ReportBasis.Issued,
  [DashboardChart.PaidOn]: ReportBasis.Paid,
  [DashboardChart.TaxableFulfillmentDue]: ReportBasis.Taxable,
  [DashboardChart.Cashflow]: ReportBasis.Cashflow,
};

const chartField = (variant: DashboardChart = DashboardChart.IssuedOn) =>
  `chart_${variant}` as const;

export function ChartPanel({
  size,
  chart: incoming,
  periods,
  showTip,
  goalYear,
  currency,
}: {
  size: WidgetSize;
  chart: DashboardChartData;
  periods: ReportPeriod[];
  showTip: boolean;
  goalYear: number;
  currency: string;
}) {
  const { t } = useTranslation("dashboard");
  const { t: tc } = useTranslation("shell");
  const [chart, setChart] = useState(incoming);
  const [picked, setPicked] = useState<string>();
  const { variant, period, buckets } = chart;
  if (incoming !== chart && incoming.period === period) setChart(incoming);
  const { reload, reloading } = useReload("/dashboard");
  const onPeriodChange = (next: ReportPeriod) => {
    reload(
      chartField(variant),
      { [variant]: next },
      {
        onSuccess: (page) => {
          const updated = page.props[chartField(variant)] as DashboardChartData | undefined;
          if (updated?.period !== next) return;
          setChart(updated);
          setPicked(undefined);
          const url = new URL(window.location.href);
          if (next === ReportPeriod.Months) url.searchParams.delete(variant);
          else url.searchParams.set(variant, next);
          router.replace({
            url: url.pathname + url.search,
            preserveState: true,
            preserveScroll: true,
          });
        },
      },
    );
  };
  const index = buckets.findIndex((b) => b.key === picked);
  const selected = index < 0 ? buckets.length - 1 : index;
  const bucket = buckets[selected];
  const cash = variant === DashboardChart.Cashflow;
  const series = {
    income: cash ? t("chart.incomes") : t("chart.invoices"),
    expenses: cash ? t("chart.outlays") : t("chart.expenses"),
  };
  const metrics = [
    { label: series.income, value: bucket?.income, color: "bg-chart-1" },
    { label: series.expenses, value: bucket?.expenses, color: "bg-chart-2" },
    { label: t("chart.total"), value: bucket?.profit, color: "bg-chart-3" },
  ];
  const small = size === WidgetSize.Small;
  const empty = buckets.every(
    (b) =>
      isZero(b.income) &&
      isZero(b.expenses) &&
      isZero(b.profit) &&
      (variant !== DashboardChart.IssuedOnWithUnpaid || isZero(b.unpaid)),
  );
  const graph = empty ? (
    <WidgetEmpty icon={ChartNoAxesColumnIcon}>{t("chart.empty")}</WidgetEmpty>
  ) : (
    <IncomeChart
      selected={selected}
      onSelect={(i) => setPicked(buckets[i]?.key)}
      currency={currency}
      height="auto"
      series={series}
      data={buckets.map((b) => ({
        label: b.key.match(/-(Q[1-4])$/)?.[1] ?? bucketLabel(b.key),
        title: bucketLabel(b.key, true),
        income: b.income,
        expenses: b.expenses,
        profit: b.profit,
        unpaid: variant === DashboardChart.IssuedOnWithUnpaid ? b.unpaid : undefined,
      }))}
    />
  );
  const title = t(`panels.chart.${variant}`);
  const dateLabel = bucket ? bucketLabel(bucket.key, true) : "—";
  const report = reportHref("/reports", {
    year: bucket ? Number(bucket.key.slice(0, 4)) : undefined,
    period,
    basis: basis[variant],
  });
  return (
    <WidgetFrame
      size={size}
      title={title}
      icon={icons[variant]}
      action={
        <div className="flex shrink-0 items-center gap-2">
          {!small && showTip && (
            <Link
              href={`/reports/goals?year=${goalYear}`}
              aria-label={t("planNextYear", { year: goalYear })}
              title={t("planNextYear", { year: goalYear })}
              className="flex items-center gap-1 border-r border-input pr-2 text-body font-medium"
            >
              <TargetIcon className="size-5" />
              <span className="hidden @xl/slot:inline">
                {t("planNextYear", { year: goalYear })}
              </span>
            </Link>
          )}
          <Link
            href={report}
            aria-label={tc("items.reports") + " · " + title}
            title={tc("items.reports")}
            className="flex items-center gap-1 text-body font-semibold"
          >
            <span className="hidden @3xl/slot:inline">{tc("items.reports")}</span>
            <ArrowUpRightIcon className="size-5" />
          </Link>
        </div>
      }
    >
      {small ? (
        <>
          {graph}
          <div className="flex items-center justify-between gap-2 text-body" aria-live="polite">
            <span className="font-medium">{dateLabel}</span>
            <strong className="tabular-nums">
              <span className="hidden font-medium text-muted-foreground @md/slot:inline">
                {t("chart.total")}{" "}
              </span>
              {bucket ? money(bucket.profit, currency) : "—"}
            </strong>
          </div>
        </>
      ) : (
        <>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <div className="flex items-center gap-1">
              <span className="mr-1 text-base font-semibold tabular-nums">{dateLabel}</span>
              <Button
                size="icon-compact"
                variant="ghost-muted"
                aria-label={t("previous")}
                disabled={selected <= 0}
                onClick={() => setPicked(buckets[selected - 1]?.key)}
              >
                <ChevronLeftIcon />
              </Button>
              <Button
                size="icon-compact"
                variant="ghost-muted"
                aria-label={t("next")}
                disabled={selected >= buckets.length - 1}
                onClick={() => setPicked(buckets[selected + 1]?.key)}
              >
                <ChevronRightIcon />
              </Button>
            </div>
            <Segmented
              size="sm"
              value={period}
              onChange={onPeriodChange}
              aria-label={t("period.label")}
              options={periods.map((p) => ({
                value: p,
                label: t(`period.${p}`),
                disabled: reloading,
              }))}
            />
          </div>
          <dl
            className="flex flex-col gap-1 @lg/slot:grid @lg/slot:grid-cols-3 @lg/slot:gap-3"
            aria-live="polite"
          >
            {metrics.map(({ label, value, color }) => (
              <div
                key={label}
                className="flex min-w-0 items-center justify-between gap-1 @lg/slot:flex-col @lg/slot:items-start @3xl/slot:rounded-xl @3xl/slot:bg-surface @3xl/slot:p-3"
              >
                <dt className="flex items-center gap-2 text-body text-muted-foreground">
                  <span className={cn("size-2.5 rounded-full", color)} />
                  {label}
                </dt>
                <dd className="text-base font-semibold tracking-tight tabular-nums wrap-anywhere @xl/slot:text-lg @3xl/slot:text-2xl">
                  {value === undefined ? "—" : money(value, currency)}
                </dd>
              </div>
            ))}
          </dl>
          {graph}
        </>
      )}
    </WidgetFrame>
  );
}

const charts = {
  [DashboardChart.IssuedOn]: [20, 32, 24, 42, 35, 54],
  [DashboardChart.PaidOn]: [30, 21, 40, 35, 50, 37],
  [DashboardChart.TaxableFulfillmentDue]: [37, 21, 28, 48, 23, 45],
  [DashboardChart.Cashflow]: [15, 34, 41, 22, 38, 48],
  [DashboardChart.IssuedOnWithUnpaid]: [28, 41, 23, 32, 44, 37],
};

export function ChartWidget({ widget, size, first, currency, dashboard: props }: WidgetProps) {
  const { account } = useShellProps();
  const chart = props[chartField(widget.variant)];
  return (
    chart && (
      <ChartPanel
        size={size}
        key={`${account?.id}-${chart.variant}`}
        chart={chart}
        periods={props.periods}
        showTip={first}
        goalYear={props.goalYear}
        currency={currency}
      />
    )
  );
}
ChartWidget.icon = ChartNoAxesColumnIcon;
ChartWidget.field = ({ variant }: WidgetProps["widget"]) => chartField(variant);
ChartWidget.artwork = ({ variant }: WidgetProps["widget"]) => {
  const chart = charts[variant ?? DashboardChart.IssuedOn];
  return (
    <>
      {chart.map((height, i) => (
        <rect
          key={i}
          x={34 + i * 17}
          y={74 - height}
          width="12"
          height={height}
          rx="3"
          className={i % 2 === 0 ? "fill-lilac" : "fill-gold"}
        />
      ))}
      <path d="M32 74h104" />
      <polyline
        points={chart.map((height, i) => [40 + i * 17, 68 - height * 0.78].join(",")).join(" ")}
        strokeWidth="3"
        className="stroke-vermilion"
      />
    </>
  );
};
