import { previewQuery } from "@/features/documents/lib/preview";
import type { ExpenseGeneratorValues } from "@/types/expense-generators";

export const toGeneratorInput = (
  v: ExpenseGeneratorValues,
  otherAccount: boolean,
  wantEnd: boolean,
) => ({
  ...v,
  end_on: wantEnd ? v.end_on : null,
  ...(otherAccount ? {} : { bank_account_number: null, iban: null, swift_bic: null }),
});

export const recurringPreviewQuery = (v: ExpenseGeneratorValues) =>
  previewQuery(toGeneratorInput(v, true, true));
