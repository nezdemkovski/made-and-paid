import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { EmptyNotice } from "@/components/common/empty-notice";
import { Pagination } from "@/components/common/pagination";
import { Cat } from "@/components/layout/cats";
import { PageHeader, Panel } from "@/components/layout/page";
import { InvoiceRow } from "@/features/invoices/components/invoice-row";
import { reportHref } from "@/features/reports/lib/search";
import { Button } from "@/components/ui/button";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Section } from "@/types/shared";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import type { VatThresholdInvoices } from "@/types/reports";
import { VatThresholdList } from "@/types/reports";

interface Props {
  threshold: VatThresholdInvoices;
}

function Adjustment({ threshold: { year, adjustment } }: Props) {
  const { t } = useTranslation("reports");
  const { t: tc } = useTranslation();
  const canEdit = useAccess().writes(Section.Reports);
  const currency = useLocalCurrency();
  const form = useForm({ year, amount: adjustment?.amount ?? "", note: adjustment?.note ?? "" });
  return (
    <section className="mb-4 space-y-2">
      {adjustment && (
        <p className="wrap-anywhere">
          {t("vat.adjustment")} · <strong>{money(adjustment.amount, currency)}</strong> ·{" "}
          {adjustment.note}
        </p>
      )}
      {canEdit && (
        <details>
          <summary className="cursor-pointer text-sm font-medium">
            {t("vat.adjustmentTitle", { year })}
          </summary>
          <form
            className="mt-3 grid gap-3 md:grid-cols-[12rem_1fr_auto] md:items-end"
            onSubmit={(e) => {
              e.preventDefault();
              form.put("/reports/vat-threshold", { preserveScroll: true });
            }}
          >
            <p className="text-sm text-muted-foreground md:col-span-full">
              {t("vat.adjustmentHint")}
            </p>
            <div className="grid gap-1">
              <Label htmlFor="turnover-amount">{t("vat.adjustmentAmount")}</Label>
              <Input
                id="turnover-amount"
                type="number"
                step="0.01"
                value={form.data.amount}
                required
                onChange={(e) => form.setData("amount", e.target.value)}
              />
              {form.errors.amount && <FieldError>{form.errors.amount}</FieldError>}
            </div>
            <div className="grid gap-1">
              <Label htmlFor="turnover-note">{t("vat.adjustmentNote")}</Label>
              <Input
                id="turnover-note"
                maxLength={500}
                required={!/^[+-]?0+(?:[.,]0+)?$/.test(form.data.amount)}
                value={form.data.note}
                onChange={(e) => form.setData("note", e.target.value)}
              />
              {form.errors.note && <FieldError>{form.errors.note}</FieldError>}
            </div>
            <Button type="submit" disabled={form.processing}>
              {tc("actions.save")}
            </Button>
          </form>
        </details>
      )}
    </section>
  );
}
export default function VatThreshold({ threshold: data }: Props) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("reports");
  const year = data.year;
  const title =
    data.list === VatThresholdList.Unreviewed
      ? t("vat.listUnreviewed")
      : data.list === VatThresholdList.TotalInvoices
        ? t("vat.listTotal")
        : t("vat.listCounted");
  return (
    <Panel>
      <PageHeader parentHref={reportHref("/reports", { year })} title={title} />
      {data.list === VatThresholdList.CurrentPeriod && year >= 2025 && (
        <Adjustment key={JSON.stringify([year, data.adjustment])} threshold={data} />
      )}
      {data.list === VatThresholdList.Unreviewed && data.invoices.data.length > 0 && (
        <p className="mb-4 text-muted-foreground">{t("vat.reviewHint")}</p>
      )}
      {data.invoices.data.length || data.adjustment ? (
        <div role="list" aria-label={title} className="border-y">
          {data.invoices.data.map((i) => (
            <div role="listitem" key={i.id}>
              <InvoiceRow i={i} />
              {i.vat_turnover_amount && (
                <p className="px-2 pb-2 text-right text-sm tabular-nums">
                  {t("vat.includedPart", { amount: money(i.vat_turnover_amount, localCurrency) })}
                </p>
              )}
            </div>
          ))}
          <div className="flex items-center justify-end gap-6 border-t px-2 py-3 font-bold md:px-8 lg:px-16">
            <span>{t("vat.listSum")}</span>
            <span className="tabular-nums md:w-32 md:text-right">
              {money(data.total, localCurrency)}
            </span>
            <span className="hidden w-8 md:block" />
          </div>
        </div>
      ) : (
        <EmptyNotice cat={Cat.Counting} title={t("vat.listEmpty", { year })} />
      )}
      <Pagination links={data.invoices.links} />
    </Panel>
  );
}
