import type { TFunction } from "i18next";

import { previewQuery } from "@/features/documents/lib/preview";
import { date } from "@/lib/format";
import type { InvoiceAdvance, InvoiceValues } from "@/types/invoices";
import { DocumentType } from "@/types/invoices";

export const toInvoiceInput = (
  { settlement, tax_document_ids, proforma_followup, attachments, ...v }: InvoiceValues,
  draft = false,
) => ({
  ...v,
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
