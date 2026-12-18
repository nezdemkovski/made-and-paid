import { ReportVat } from "@/types/reports";
import { useTranslation } from "react-i18next";

import { bucketLabel } from "@/features/reports/lib/buckets";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Separator } from "@/components/ui/separator";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { ReportToolbar, VatSwitch } from "@/features/reports/components/report-toolbar";
import { TagSums } from "@/features/reports/components/tag-sums";
import { cashBasis, reportHref, visitReport } from "@/features/reports/lib/search";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, monthName } from "@/lib/format";
import { cn } from "cn";
import type { PeriodReport, ReportBasis, ReportFilters } from "@/types/reports";
import { ReportPeriod } from "@/types/reports";

interface Props {
  period: PeriodReport;
  filters: ReportFilters;
  periods: ReportPeriod[];
  bases: ReportBasis[];
  vats: ReportVat[];
  years: number[];
}

const negative = (amount: string) => amount.startsWith("-");

function Total({ label, value, danger }: { label: string; value: string; danger?: boolean }) {
  const localCurrency = useLocalCurrency();
  return (
    <div className="flex flex-1 flex-col items-center gap-1 py-4">
      <span className="text-sm text-muted-foreground uppercase">{label}</span>
      <span className={cn("text-2xl tabular-nums", danger && "text-destructive")}>
        {money(value, localCurrency)}
      </span>
    </div>
  );
}

export default function Period({ period: data, filters, years, periods, bases, vats }: Props) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("reports");
  const go = (patch: Partial<ReportFilters> & { no?: number }) =>
    visitReport("/reports/period", { ...filters, no: data.no, ...patch });
  const cash = cashBasis(filters.basis);
  const title = bucketLabel(data.key, true);
  const yearOptions = years.includes(filters.year)
    ? years
    : years.concat(filters.year).toSorted((a, b) => a - b);

  return (
    <Panel>
      <PageHeader
        parentHref={reportHref("/reports", {
          year: filters.year,
          period: filters.period,
          basis: filters.basis,
          vat: filters.vat,
        })}
        title={title}
      />
      <section className={cn(inner, "flex flex-col gap-4 py-6")}>
        <div className="flex flex-wrap items-center gap-3">
          {filters.period === ReportPeriod.Months && (
            <NativeSelect
              aria-label={t("detail.month")}
              value={String(data.no)}
              onChange={(e) => go({ no: Number(e.target.value) })}
            >
              {Array.from({ length: 12 }, (_, i) => (
                <NativeSelectOption key={i} value={i + 1}>
                  {monthName(i + 1)}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          )}
          {filters.period === ReportPeriod.Quarters && (
            <NativeSelect
              aria-label={t("detail.quarter")}
              value={String(Math.min(4, data.no))}
              onChange={(e) => go({ no: Number(e.target.value) })}
            >
              {[1, 2, 3, 4].map((q) => (
                <NativeSelectOption key={q} value={q}>
                  {t("bucket.quarterShort", { q })}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          )}
          <NativeSelect
            aria-label={t("detail.year")}
            value={String(filters.year)}
            onChange={(e) => go({ year: Number(e.target.value) })}
          >
            {yearOptions.map((y) => (
              <NativeSelectOption key={y} value={y}>
                {y}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
        <ReportToolbar
          filters={filters}
          periods={periods}
          bases={bases}
          showYear={false}
          onChange={(patch) => go({ ...patch, no: patch.period ? undefined : data.no })}
        />
      </section>
      <Separator />
      <section className={cn(inner, "py-6")}>
        <div className="mb-2 flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-lg">{t("detail.totalsTitle")}</h2>
          <VatSwitch
            value={filters.vat}
            onChange={(vat) => go({ vat })}
            options={vats.filter((v) => v !== ReportVat.VatOnly)}
          />
        </div>
        <div className="flex flex-col rounded-lg border sm:flex-row">
          <Total
            label={cash ? t("columns.incomes") : t("columns.income")}
            value={data.totals.income}
          />
          <Total
            label={cash ? t("columns.outlays") : t("columns.expenses")}
            value={data.totals.expenses}
          />
          <Total
            label={t("columns.result")}
            value={data.totals.result}
            danger={negative(data.totals.result)}
          />
        </div>
      </section>
      <section className={cn(inner, "pb-6")}>
        <h2 className="mb-3 text-lg">{t("detail.tagsTitle")}</h2>
        <TagSums tags={data.tags} filters={filters} />
      </section>
      <Separator />
      <section className={cn(inner, "py-6")}>
        <h2 className="mb-2 text-lg">{t("detail.historyTitle")}</h2>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead />
              <TableHead className="text-right">
                {cash ? t("columns.incomes") : t("columns.income")}
              </TableHead>
              <TableHead className="text-right">
                {cash ? t("columns.outlays") : t("columns.expenses")}
              </TableHead>
              <TableHead className="text-right">{t("columns.result")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {data.history.map((h) => {
              const current = h.year === filters.year;
              return (
                <TableRow key={h.key} aria-current={current}>
                  <TableCell>{bucketLabel(h.key, true)}</TableCell>
                  <TableCell className="text-right">{money(h.income, localCurrency)}</TableCell>
                  <TableCell className="text-right">{money(h.expenses, localCurrency)}</TableCell>
                  <TableCell
                    tone={negative(h.result) ? "destructive" : "default"}
                    className="text-right"
                  >
                    {money(h.result, localCurrency)}
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>
      </section>
    </Panel>
  );
}
