import { decimalString } from "@/lib/amount";
import type { PaymentAccount } from "@/types/invoices";

export interface PaymentValues {
  paid_on: string;
  amount: string;
  mark_as_paid: boolean | null;
  payment_reference: string;
  bank_account_id: number | null;
  account_amount: string;
  local_amount: string;
}

export const paymentValues = (
  paidOn: string,
  amount: string,
  paymentReference: string | null | undefined,
  bankAccountId: number | null | undefined,
): PaymentValues => ({
  paid_on: paidOn,
  amount,
  mark_as_paid: null,
  payment_reference: paymentReference ?? "",
  bank_account_id: bankAccountId ?? null,
  account_amount: "",
  local_amount: "",
});

export const foreignAccountOf = (accounts: PaymentAccount[] | undefined, id: number | null) =>
  accounts?.find((a) => a.id === id && a.foreign);

export const paymentPayload = (
  values: PaymentValues,
  paidOn: string,
  accounts: PaymentAccount[] | undefined,
) => ({
  paid_on: paidOn,
  amount: decimalString(values.amount, values.amount),
  ...(values.mark_as_paid === null ? {} : { mark_as_paid: values.mark_as_paid }),
  payment_reference: values.payment_reference || null,
  ...(accounts && values.bank_account_id ? { bank_account_id: values.bank_account_id } : {}),
  ...(values.local_amount
    ? { local_amount: decimalString(values.local_amount, values.local_amount) }
    : {}),
  ...(foreignAccountOf(accounts, values.bank_account_id)
    ? { account_amount: decimalString(values.account_amount, values.account_amount) }
    : {}),
});
