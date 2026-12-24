import { isZero } from "@/lib/amount";
import { useState } from "react";
import type { CSSProperties } from "react";
import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { IncomeChart } from "@/components/common/income-chart";
import { Segmented } from "@/components/common/segmented";
import { Label } from "@/components/ui/label";
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { PieChart } from "@/features/reports/components/pie-chart";
import { reportHref } from "@/features/reports/lib/search";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import type { ReportFilters, TagSum } from "@/types/reports";

const Scope = { Both: "both", Income: "income", Expenses: "expenses" } as const;
type Scope = (typeof Scope)[keyof typeof Scope];

const ChartType = { Bar: "bar", Pie: "pie" } as const;
type ChartType = (typeof ChartType)[keyof typeof ChartType];

const UNTAGGED = "var(--chart-4)";

const nonZero = (amount: string) => !isZero(amount);

export function TagSums({ tags, filters }: { tags: TagSum[]; filters: ReportFilters }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("reports");
  const [scope, setScope] = useState<Scope>(Scope.Both);
  const [chart, setChart] = useState<ChartType>(ChartType.Bar);
  const name = (s: TagSum) => s.name ?? t("untagged");
  const rows = tags.filter((s) =>
    scope === Scope.Income
      ? nonZero(s.income)
      : scope === Scope.Expenses
        ? nonZero(s.expenses)
        : nonZero(s.income) || nonZero(s.expenses),
  );
  const pie = (field: "income" | "expenses", label: string) => (
    <PieChart
      label={label}
      slices={rows.map((s) => ({
        key: String(s.tag_id),
        label: name(s),
        value: s[field],
        share: field === Scope.Income ? s.income_share : s.expense_share,
        color: s.color ?? UNTAGGED,
      }))}
    />
  );

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <Segmented
          aria-label={t("detail.tagsScope")}
          value={scope}
          onChange={setScope}
          options={[
            { value: Scope.Both, label: t("detail.tagsBoth") },
            { value: Scope.Income, label: t("detail.tagsIncome") },
            { value: Scope.Expenses, label: t("detail.tagsExpenses") },
          ]}
        />
        <RadioGroup
          aria-label={t("detail.chartType")}
          value={chart}
          onValueChange={(v) => setChart(v as ChartType)}
          className="flex gap-4"
        >
          <div className="flex items-center gap-2">
            <RadioGroupItem value={ChartType.Bar} id="chart-bar" />
            <Label htmlFor="chart-bar">{t("detail.bar")}</Label>
          </div>
          <div className="flex items-center gap-2">
            <RadioGroupItem value={ChartType.Pie} id="chart-pie" />
            <Label htmlFor="chart-pie">{t("detail.pie")}</Label>
          </div>
        </RadioGroup>
      </div>

      {rows.length > 0 &&
        (chart === ChartType.Bar ? (
          <IncomeChart
            showProfit={false}
            series={{
              income: scope === Scope.Expenses ? null : t("columns.income"),
              expenses: scope === Scope.Income ? null : t("columns.expenses"),
            }}
            height={200}
            data={rows.map((s) => ({
              label: name(s),
              income: scope === Scope.Expenses ? 0 : s.income,
              expenses: scope === Scope.Income ? 0 : s.expenses,
            }))}
          />
        ) : (
          <div className="flex flex-wrap justify-center gap-12">
            {scope !== Scope.Expenses && pie("income", t("detail.tagsIncome"))}
            {scope !== Scope.Income && pie("expenses", t("detail.tagsExpenses"))}
          </div>
        ))}

      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{t("tags.tag")}</TableHead>
            {scope !== Scope.Expenses && (
              <TableHead className="text-right">{t("columns.income")}</TableHead>
            )}
            {scope !== Scope.Income && (
              <TableHead className="text-right">{t("columns.expenses")}</TableHead>
            )}
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map((s) => (
            <TableRow key={String(s.tag_id)}>
              <TableCell>
                <span className="inline-flex items-center gap-2">
                  <span
                    className="size-2.5 rounded-full border border-chart-edge bg-(--swatch)"
                    style={{ "--swatch": s.color ?? UNTAGGED } as CSSProperties}
                    aria-hidden
                  />
                  <Link
                    href={reportHref("/reports/tags", {
                      year: filters.year,
                      tag: s.tag_id === null ? undefined : String(s.tag_id),
                      basis: filters.basis,
                      vat: filters.vat,
                    })}
                  >
                    {name(s)}
                  </Link>
                </span>
              </TableCell>
              {scope !== Scope.Expenses && (
                <TableCell className="text-right">{money(s.income, localCurrency)}</TableCell>
              )}
              {scope !== Scope.Income && (
                <TableCell className="text-right">{money(s.expenses, localCurrency)}</TableCell>
              )}
            </TableRow>
          ))}
          {rows.length === 0 && (
            <TableRow>
              <TableCell colSpan={3} variant="empty">
                {t("detail.noDocuments")}
              </TableCell>
            </TableRow>
          )}
        </TableBody>
      </Table>
    </div>
  );
}
