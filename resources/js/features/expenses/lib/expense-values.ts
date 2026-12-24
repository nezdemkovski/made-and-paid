import { previewQuery } from "@/features/documents/lib/preview";
import { decimalString } from "@/lib/amount";
import type { ExpenseValues } from "@/types/expenses";

export const hasOtherAccount = (v: {
  bank_account_number: string | null;
  iban: string | null;
  swift_bic: string | null;
}) => !!(v.bank_account_number || v.iban || v.swift_bic);

export const toExpenseInput = (
  { attachments, inbox_file_id, ...v }: ExpenseValues,
  otherAccount: boolean,
  draft?: boolean,
) => ({
  ...v,
  income_tax_cost:
    v.vat_car_limit || !v.tax_deductible || !v.income_tax_cost
      ? null
      : decimalString(v.income_tax_cost),
  lines: v.lines.map((line) =>
    line.acquisition_cost
      ? { ...line, acquisition_cost: decimalString(line.acquisition_cost) }
      : line,
  ),
  ...(otherAccount ? {} : { bank_account_number: null, iban: null, swift_bic: null }),
  attachment_ids: attachments.map((f) => f.id),
  number: v.number?.trim() || null,
  ...(inbox_file_id ? { inbox_file_id } : {}),
  ...(draft === undefined ? {} : { draft }),
});

export const expensePreviewQuery = (v: ExpenseValues) => previewQuery(toExpenseInput(v, true));
