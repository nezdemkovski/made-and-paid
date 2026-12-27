import { Section } from "@/types/shared";
import {
  AnnualTurnover,
  type AnnualProgress,
} from "@/features/vat-threshold/components/annual-progress";
import { Link, router } from "@inertiajs/react";
import { DownloadIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonAnchor } from "@/components/common/button-link";
import { IncomeChart } from "@/components/common/income-chart";
import { bucketLabel, bucketTitle } from "@/features/reports/lib/buckets";
import { inner, Panel } from "@/components/layout/page";
import {
  Table,
  TableBody,
  TableCell,
  TableFooter,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { ReportToolbar, VatSwitch } from "@/features/reports/components/report-toolbar";
import { TurnoverBox } from "@/features/vat-threshold/components/turnover-box";
import { Yoy } from "@/features/reports/components/yoy";
import { cashBasis, reportHref, visitReport } from "@/features/reports/lib/search";
import { useLocalCurrency, useShellProps } from "@/features/navigation/lib/shell-props";
import { money, monthName } from "@/lib/format";
import { cn } from "cn";
import type { ReportBasis, ReportFilters, ReportRow, ReportVat, YearReport } from "@/types/reports";
import { ReportPeriod } from "@/types/reports";

interface Props {
  annualTurnover?: AnnualProgress;
  report: YearReport;
  filters: ReportFilters;
  periods: ReportPeriod[];
  bases: ReportBasis[];
  vats: ReportVat[];
}

const detailHref = (key: string, filters: ReportFilters) => {
  const quarter = /^(\d{4})-Q(\d)$/.exec(key);
  const base = { basis: filters.basis, vat: filters.vat };
  if (quarter)
    return reportHref("/reports/period", {
      ...base,
      year: Number(quarter[1]),
      period: ReportPeriod.Quarters,
      no: Number(quarter[2]),
    });
  if (/^\d{4}-\d{2}$/.test(key))
    return reportHref("/reports/period", {
      ...base,
      year: Number(key.slice(0, 4)),
      no: Number(key.slice(5)),
    });
  return reportHref("/reports/period", { ...base, year: Number(key), period: ReportPeriod.Years });
};

const negative = (amount: string) => amount.startsWith("-");

function Amounts({ r }: { r: ReportRow }) {
  const localCurrency = useLocalCurrency();
  return (
    <>
      <TableCell className="text-right">{money(r.income, localCurrency)}</TableCell>
      <TableCell className="text-right">
        <Yoy value={r.income_yoy} />
      </TableCell>
      <TableCell className="text-right">{money(r.expenses, localCurrency)}</TableCell>
      <TableCell className="text-right">
        <Yoy value={r.expenses_yoy} invert />
      </TableCell>
      <TableCell tone={negative(r.result) ? "destructive" : "default"} className="text-right">
        {money(r.result, localCurrency)}
      </TableCell>
      <TableCell className="text-right">
        <Yoy value={r.result_yoy} />
      </TableCell>
    </>
  );
}

export default function Index({ annualTurnover, report, filters, periods, bases, vats }: Props) {
  const { t } = useTranslation("reports");
  const { minYear, maxYear, account } = useShellProps();
  const rows = report.rows.map((row) => {
    const year = Number(row.key.slice(0, 4));
    const href = year >= minYear && year <= maxYear ? detailHref(row.key, filters) : null;
    const label =
      filters.period === ReportPeriod.Months
        ? monthName(Number(row.key.slice(5, 7)))
        : bucketLabel(row.key, true);
    return { ...row, href, label };
  });
  const go = (patch: Partial<ReportFilters>) => visitReport("/reports", { ...filters, ...patch });
  const cash = cashBasis(filters.basis);
  const localCurrency = useLocalCurrency();
  const series = {
    income: cash ? t("columns.incomes") : t("columns.income"),
    expenses: cash ? t("columns.outlays") : t("columns.expenses"),
    profit: t("columns.result"),
  };
  const totals = [
    { label: series.income, amount: report.headline.income, color: "bg-chart-1" },
    { label: series.expenses, amount: report.headline.expenses, color: "bg-chart-2" },
    { label: series.profit, amount: report.headline.result, color: "bg-chart-3" },
  ];
  const xlsxUrl = `/reports/sheet?${new URLSearchParams({
    year: String(filters.year),
    period: filters.period,
    basis: filters.basis,
    vat: filters.vat,
  }).toString()}`;

  return (
    <Panel>
      <h2 className="sr-only">
        {t("yearTitle", {
          year: filters.year,
          period: t(`period.${filters.period}`),
          basis: t(`basisTitle.${filters.basis}`),
        })}
      </h2>
      <section className={cn(inner, "pt-4 pb-6")}>
        <div className="mb-4">
          <ReportToolbar filters={filters} periods={periods} bases={bases} onChange={go} />
        </div>
        <h2 className="sr-only">{t("chartTitle")}</h2>
        <div className="mb-6 flex flex-wrap items-center justify-between gap-5 border-t pt-5">
          <dl className="flex min-w-0 flex-1 basis-full flex-col gap-2 sm:grid sm:grid-cols-3 sm:gap-4 lg:basis-96">
            {totals.map(({ label, amount, color }) => (
              <div
                key={label}
                className="flex items-center justify-between gap-2 sm:flex-col sm:items-start sm:justify-start sm:gap-1"
              >
                <dt className="flex items-center gap-2 text-sm text-muted-foreground">
                  <span className={cn("size-2.5 rounded-full", color)} />
                  {label}
                </dt>
                <dd
                  className={cn(
                    "font-heading text-lg font-bold tracking-tight tabular-nums wrap-anywhere md:text-2xl",
                    negative(amount) && "text-destructive",
                  )}
                >
                  {money(amount, localCurrency)}
                </dd>
              </div>
            ))}
          </dl>
          <VatSwitch value={filters.vat} options={vats} onChange={(vat) => go({ vat })} />
        </div>
        <IncomeChart
          series={series}
          onSelect={(index) => {
            const href = rows[index]?.href;
            if (href) router.visit(href);
          }}
          data={rows.map((r) => ({
            disabled: !r.href,
            label: bucketLabel(r.key),
            title: bucketTitle(r.key),
            income: r.income,
            expenses: r.expenses,
            profit: r.result,
          }))}
        />
      </section>

      <section className={cn(inner, "pb-8")}>
        <h2 className="sr-only">{t("tableTitle")}</h2>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead />
              <TableHead className="text-right">{series.income}</TableHead>
              <TableHead className="w-24 text-right">{t("columns.yoy")}</TableHead>
              <TableHead className="text-right">{series.expenses}</TableHead>
              <TableHead className="w-24 text-right">{t("columns.yoy")}</TableHead>
              <TableHead className="text-right">{t("columns.result")}</TableHead>
              <TableHead className="w-24 text-right">{t("columns.yoy")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {rows.map((r) => (
              <TableRow key={r.key}>
                <TableCell>{r.href ? <Link href={r.href}>{r.label}</Link> : r.label}</TableCell>
                <Amounts r={r} />
              </TableRow>
            ))}
          </TableBody>
          <TableFooter>
            <TableRow>
              <TableCell>{t("total")}</TableCell>
              <Amounts r={report.totals} />
            </TableRow>
          </TableFooter>
        </Table>
        <div className="mt-4 flex justify-center">
          <ButtonAnchor variant="outline" size="sm" href={xlsxUrl} download>
            <DownloadIcon data-icon="inline-start" />
            {t("downloadXlsx")}
          </ButtonAnchor>
        </div>
        <p className="mt-2 text-sm text-muted-foreground">{t("currencyNote", { localCurrency })}</p>

        {annualTurnover && <AnnualTurnover progress={annualTurnover} />}
        {account &&
          account.capabilities.accountingReports.length > 0 &&
          account.sections.includes(Section.Invoices) &&
          account.sections.includes(Section.Expenses) && (
            <Link href="/reports/accounting" className="font-semibold underline">
              {t("accounting.title")}
            </Link>
          )}
        {account?.capabilities.vatThreshold && report.turnover && !report.vat_payer && (
          <TurnoverBox turnover={report.turnover} year={filters.year} />
        )}
      </section>
    </Panel>
  );
}
