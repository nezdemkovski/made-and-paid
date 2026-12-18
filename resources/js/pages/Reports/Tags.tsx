import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Link } from "@inertiajs/react";
import { Trans, useTranslation } from "react-i18next";

import { CatSpot } from "@/components/common/cat-spot";
import { IncomeChart } from "@/components/common/income-chart";
import { Cat } from "@/components/layout/cats";
import { bucketLabel, bucketTitle } from "@/features/reports/lib/buckets";
import { inner, Panel } from "@/components/layout/page";
import { Separator } from "@/components/ui/separator";
import { ExpenseRow } from "@/features/expenses/components/expense-row";
import { InvoiceRow } from "@/features/invoices/components/invoice-row";
import { ReportToolbar, VatSwitch } from "@/features/reports/components/report-toolbar";
import { cashBasis, visitReport } from "@/features/reports/lib/search";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import { cn } from "cn";
import type { ReportBasis, ReportPeriod, TagReport, TagReportFilters } from "@/types/reports";
import { ReportVat } from "@/types/reports";
import type { TagRef } from "@/types/tags";

interface Props {
  report: TagReport;
  filters: TagReportFilters;
  periods: ReportPeriod[];
  bases: ReportBasis[];
  vats: ReportVat[];
  tags: TagRef[];
}

function Total({ label, value, danger }: { label: string; value: string; danger?: boolean }) {
  const localCurrency = useLocalCurrency();
  return (
    <div>
      <dt className="text-sm text-muted-foreground uppercase">{label}</dt>
      <dd className={cn("text-xl tabular-nums", danger && "text-destructive")}>
        {money(value, localCurrency)}
      </dd>
    </div>
  );
}

export default function Tags({ report: data, filters, tags, periods, bases, vats }: Props) {
  const { t } = useTranslation("reports");
  const year = filters.year;
  const query = { ...filters, tag: filters.tag || undefined };
  const go = (patch: Partial<TagReportFilters>) =>
    visitReport("/reports/tags", { ...query, ...patch });
  const cash = cashBasis(filters.basis);
  const tagName = data.tag?.name ?? t("untagged");
  const picker = [
    { id: undefined, name: t("untagged") },
    ...tags.map((tag) => ({ id: String(tag.id), name: tag.name })),
  ];
  const current = filters.tag || undefined;

  return (
    <Panel>
      <section className={cn(inner, "flex flex-col gap-4 py-6")}>
        <label className="flex flex-wrap items-center gap-3 font-semibold">
          {t("tags.picker")}
          <NativeSelect
            value={current ?? ""}
            onChange={(e) => go({ tag: e.target.value || undefined })}
          >
            {picker.map((p) => (
              <NativeSelectOption key={p.id ?? "none"} value={p.id ?? ""}>
                {p.name}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </label>
        <ReportToolbar filters={filters} periods={periods} bases={bases} onChange={go} />
      </section>
      <Separator />
      <section className={cn(inner, "py-6")}>
        <div className="mb-3 flex flex-wrap items-center justify-between gap-3">
          <h2 className="text-lg">{t("tags.totalsTitle", { tag: tagName, year })}</h2>
          <VatSwitch
            value={filters.vat}
            onChange={(vat) => go({ vat })}
            options={vats.filter((v) => v !== ReportVat.VatOnly)}
          />
        </div>
        <dl className="mb-4 grid grid-cols-3 gap-4 rounded-lg border p-4 text-center">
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
            danger={data.totals.result.startsWith("-")}
          />
        </dl>
        <IncomeChart
          series={{
            income: cash ? t("columns.incomes") : t("columns.income"),
            expenses: cash ? t("columns.outlays") : t("columns.expenses"),
            profit: t("columns.result"),
          }}
          data={data.months.map((m) => ({
            label: bucketLabel(m.key),
            title: bucketTitle(m.key),
            income: Number(m.income),
            expenses: Number(m.expenses),
            profit: Number(m.profit),
          }))}
        />
      </section>
      {!data.invoices.length && !data.expenses.length ? (
        <div className={cn(inner, "flex flex-col items-center pb-10 text-center")}>
          <CatSpot src={Cat.Tags} />
          <p className="text-lg">{t("tags.empty")}</p>
          <p className="text-muted-foreground">
            <Trans
              t={t}
              i18nKey="tags.emptyHint"
              components={{
                invoices: <Link href="/invoices/create" />,
                expenses: <Link href="/expenses/create" />,
              }}
            />
          </p>
        </div>
      ) : (
        <>
          {data.invoices.length > 0 && (
            <section className="pb-6" aria-labelledby="tag-invoices">
              <h2 id="tag-invoices" className={cn(inner, "py-3 text-lg")}>
                {t("tags.invoicesTitle", { year })}
              </h2>
              <div className="border-y">
                {data.invoices.map((i) => (
                  <InvoiceRow key={i.id} i={i} />
                ))}
              </div>
            </section>
          )}
          {data.expenses.length > 0 && (
            <section className="pb-6" aria-labelledby="tag-expenses">
              <h2 id="tag-expenses" className={cn(inner, "py-3 text-lg")}>
                {t("tags.expensesTitle", { year })}
              </h2>
              <div className="border-y">
                {data.expenses.map((e) => (
                  <ExpenseRow key={e.id} expense={e} />
                ))}
              </div>
            </section>
          )}
        </>
      )}
    </Panel>
  );
}
