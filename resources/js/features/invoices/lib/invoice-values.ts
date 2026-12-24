import type { TFunction } from "i18next";

import { previewQuery } from "@/features/documents/lib/preview";
import { useShellProps } from "@/features/navigation/lib/shell-props";
import { date } from "@/lib/format";
import type { InvoiceAdvance, InvoiceValues } from "@/types/invoices";
import { DocumentType, VATTurnoverClass, ProformaFollowup } from "@/types/invoices";

export const useFollowupIssuesDocument = () => {
  const vatPayer = !!useShellProps().account?.vat_payer;
  return (followup: ProformaFollowup | null | undefined, settled: boolean) => {
    if (followup === ProformaFollowup.TaxDocument) return vatPayer ? followup : undefined;
    if (followup === ProformaFollowup.FinalInvoicePaid && settled) return followup;
  };
};

export const toInvoiceInput = (
  { settlement, tax_document_ids, proforma_followup, attachments, ...v }: InvoiceValues,
  draft = false,
) => ({
  ...v,
  eet_transaction_at:
    !draft && v.fiscalization && v.document_type !== DocumentType.Proforma
      ? v.eet_transaction_at?.trim() || undefined
      : undefined,
  vat_turnover_amount:
    v.vat_turnover_class === VATTurnoverClass.Included &&
    (v.document_type === DocumentType.Invoice || v.document_type === DocumentType.Correction)
      ? v.vat_turnover_amount
      : undefined,
  vat_turnover_class:
    v.document_type === DocumentType.Invoice || v.document_type === DocumentType.Correction
      ? v.vat_turnover_class
      : undefined,
  attachment_ids: attachments.map((f) => f.id),
  ...(v.document_type === DocumentType.Proforma ? { proforma_followup } : {}),
  ...(settlement ? { tax_document_ids } : {}),
  draft,
  number: v.number?.trim() || null,
  payment_reference: v.payment_reference?.trim() || null,
  due_on: v.due_on ?? undefined,
});

export const invoicePreviewQuery = (v: InvoiceValues) => previewQuery(toInvoiceInput(v, true));

export const advanceLabel = (t: TFunction<"invoices">, a: InvoiceAdvance, reference: string) => {
  if (!a.vat_rows.length) return t("detail.advanceProforma", { number: a.number });
  const label = t("detail.advanceTaxDocument", { number: a.number, date: date(a.issued_on) });
  return a.payment_reference ? `${label} · ${reference} ${a.payment_reference}` : label;
};
