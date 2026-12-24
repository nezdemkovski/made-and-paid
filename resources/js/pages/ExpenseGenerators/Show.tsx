import { isZero } from "@/lib/amount";
import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { useState } from "react";
import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { CopyIcon, PauseIcon, PencilIcon, PlayIcon, Trash2Icon } from "@/components/icons";

import { ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { ResumeDialog } from "@/components/common/resume-dialog";
import { VatSummary } from "@/components/common/vat-summary";
import { inner, Panel } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { periodLabel } from "@/features/expenses/lib/recurring-period";
import { ExpenseVatNotes } from "@/features/vat-reporting/components/expense-vat-fields";
import { date, money } from "@/lib/format";
import { expenseDocumentTypeOptions, paymentMethodLabel } from "@/lib/labels";
import { cn } from "cn";
import type { ExpenseGeneratorView } from "@/types/expense-generators";
import { PaymentMethod } from "@/types/documents";

interface Props {
  generator: ExpenseGeneratorView;
  resumeOn: string | null;
}

export default function Show({ generator: g, resumeOn }: Props) {
  const { t } = useTranslation("expenses");
  const reference = usePaymentReference();
  const { t: tc } = useTranslation();
  const [confirm, dialog] = useConfirm();
  const path = `/expense-generators/${g.id}`;
  const [resuming, setResuming] = useState(false);
  const toggleActive = () =>
    g.active ? router.post(`${path}/pause`, {}, { preserveScroll: true }) : setResuming(true);
  const withVat = g.vat_rows.some((r) => !isZero(r.rate));
  const rows: [string, string][] = [
    [t("recurring.detail.start"), date(g.start_on)],
    [t("recurring.detail.period"), periodLabel(g)],
    ...(g.end_on ? [[t("recurring.detail.end"), date(g.end_on)] as [string, string]] : []),
    [t("recurring.fields.due"), t("recurring.detail.dueDays", { count: g.due })],
    [
      t("fields.paymentMethod"),
      g.payment_method === PaymentMethod.Custom && g.custom_payment_method
        ? g.custom_payment_method
        : paymentMethodLabel(g.payment_method),
    ],
    [t("fields.documentType"), expenseDocumentTypeOptions([g.document_type])[0]?.label ?? ""],
    ...(g.original_number
      ? [[t("fields.originalNumber"), g.original_number] as [string, string]]
      : []),
    ...(g.payment_reference ? [[reference.label, g.payment_reference] as [string, string]] : []),
  ];
  return (
    <>
      {dialog}
      {resuming && resumeOn && (
        <ResumeDialog
          action={`${path}/pause`}
          resumeOn={resumeOn}
          onClose={() => setResuming(false)}
        />
      )}
      <div className="hidden md:block"></div>
      <Panel>
        <div
          className={cn(
            inner,
            "flex flex-col gap-4 py-4 md:flex-row md:items-center md:justify-between md:bg-surface",
          )}
        >
          <header>
            <h1 className="text-title">{t("recurring.detail.title", { name: g.name })}</h1>
            <div className="mt-2 flex flex-wrap items-center gap-2">
              {g.active ? (
                <Badge>{t("recurring.fields.active")}</Badge>
              ) : (
                <Badge variant="outline">
                  {g.next_occurrence_on ? t("recurring.paused") : t("recurring.ended")}
                </Badge>
              )}
              {g.active && g.next_occurrence_on && (
                <span className="text-sm">
                  {t("recurring.detail.nextOn", { date: date(g.next_occurrence_on) })}
                </span>
              )}
              {g.tax_deductible && <Badge variant="outline">{t("fields.taxDeductible")}</Badge>}
            </div>
          </header>
          <div className="flex flex-wrap gap-2">
            <ButtonLink variant="outline" href={`${path}/edit`}>
              <PencilIcon data-icon="inline-start" />
              {tc("actions.edit")}
            </ButtonLink>
            {g.next_occurrence_on && (
              <Button variant="outline" onClick={toggleActive}>
                {g.active ? (
                  <PauseIcon data-icon="inline-start" />
                ) : (
                  <PlayIcon data-icon="inline-start" />
                )}
                {g.active ? t("recurring.stop") : t("recurring.start")}
              </Button>
            )}
            <ButtonLink variant="outline" href={`/expense-generators/create?duplicate_of=${g.id}`}>
              <CopyIcon data-icon="inline-start" />
              {t("recurring.duplicate")}
            </ButtonLink>
            <Button
              variant="outline"
              onClick={() =>
                confirm({
                  title: t("recurring.confirmDelete", { name: g.name }),
                  description: t("recurring.confirmDeleteText"),
                  destructive: true,
                  onConfirm: () => router.delete(path),
                })
              }
            >
              <Trash2Icon data-icon="inline-start" />
              {t("recurring.delete")}
            </Button>
          </div>
        </div>
        {g.tags.length > 0 && (
          <div className={cn(inner, "flex flex-wrap gap-1 pt-6")}>
            {g.tags.map((tag) => (
              <Badge key={tag} variant="outline">
                {tag}
              </Badge>
            ))}
          </div>
        )}
        <div className={cn(inner, "grid gap-6 py-6 md:grid-cols-2")}>
          <div>
            <h2 className="sr-only">{t("recurring.detail.supplierAndTerms")}</h2>
            <h3 className="text-lg">
              {g.contact_id ? (
                <Link href={`/contacts/${g.contact_id}`}>{g.contact_name}</Link>
              ) : (
                (g.contact_name ?? "—")
              )}
            </h3>
          </div>
          <div className="flex flex-col gap-1">
            {rows.map(([k, v]) => (
              <div key={k} className="flex">
                <span className="w-44 text-muted-foreground">{k}</span>
                <span>{v}</span>
              </div>
            ))}
            {!g.end_on && <p>{t("recurring.detail.noEnd")}</p>}
            <p>{g.draft ? t("recurring.detail.asDraft") : t("recurring.detail.asExpense")}</p>
            {g.tax_deductible && <p>{t("recurring.detail.deductible")}</p>}
          </div>
        </div>
        <div className={cn(inner, "pb-8")}>
          <h2 className="mb-2 text-lg">{t("recurring.detail.lines")}</h2>
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead variant="document">{t("detail.item")}</TableHead>
                {withVat && (
                  <TableHead variant="document" className="text-right">
                    {tc("vat.rate")}
                  </TableHead>
                )}
                <TableHead variant="document" className="text-right">
                  {t("detail.price")}
                </TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {g.lines.map((l, i) => (
                <TableRow key={i}>
                  <TableCell className="whitespace-pre-wrap">{l.name}</TableCell>
                  {withVat && <TableCell className="text-right">{l.vat_rate} %</TableCell>}
                  <TableCell className="text-right">
                    {money(g.line_summaries[i]?.base ?? "0", g.currency)}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
          <h2 className="sr-only">{t("recurring.detail.summary")}</h2>
          {withVat && (
            <VatSummary rows={g.vat_rows} currency={g.currency} className="mt-4 ml-auto max-w-md" />
          )}
          <ExpenseVatNotes values={g} />
          <div className="mt-4 ml-auto max-w-48 border-t-2 border-primary pt-2 text-right text-2xl tabular-nums">
            {money(g.total, g.currency)}
          </div>
          {g.active && g.next_occurrence_on && (
            <p className="mt-6 text-center text-muted-foreground">
              {g.occurrences === 0
                ? t("recurring.detail.firstOn", { date: date(g.next_occurrence_on) })
                : t("recurring.detail.nextOn", { date: date(g.next_occurrence_on) })}
            </p>
          )}
        </div>
      </Panel>
    </>
  );
}
