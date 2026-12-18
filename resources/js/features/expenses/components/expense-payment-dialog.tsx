import { useForm, usePage } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { DocumentDialogShell } from "@/components/common/document-dialog-shell";
import { DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FieldGroup } from "@/components/ui/field";
import {
  PaymentFields,
  PaymentFooter,
  PaymentSummary,
} from "@/features/payments/components/payment-fields";
import type { PaymentValues } from "@/features/payments/lib/payment-values";
import {
  foreignAccountOf,
  paymentPayload,
  paymentValues,
} from "@/features/payments/lib/payment-values";
import { money, storedDecimalInput } from "@/lib/format";
import type { ExpenseDetail, ExpenseView } from "@/types/expenses";
import type { PaymentAccount } from "@/types/invoices";
import { useToday, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { decimalString, sameAmount } from "@/lib/amount";
import { lookupValue, useLookup, useReload } from "@/lib/lookups";
import type { Lookup } from "@/types/shared";

type PaymentQuote = {
  expense_id: number;
  amount: string;
  date: string;
  local: string | null;
};

type PaymentTarget = Pick<
  ExpenseView,
  | "id"
  | "number"
  | "supplier_name"
  | "total"
  | "remaining"
  | "currency"
  | "due_on"
  | "payment_reference"
> &
  Partial<Pick<ExpenseDetail, "payment_bank_account_id">>;

export function ExpensePaymentDialog({
  expense,
  accounts,
  onClose,
}: {
  expense: PaymentTarget;
  accounts?: PaymentAccount[];
  onClose: () => void;
}) {
  return (
    <DocumentDialogShell onClose={onClose}>
      <PaymentForm expense={expense} accounts={accounts} onClose={onClose} />
    </DocumentDialogShell>
  );
}

function PaymentForm({
  expense: e,
  accounts,
  onClose,
}: {
  expense: PaymentTarget;
  accounts?: PaymentAccount[];
  onClose: () => void;
}) {
  const today = useToday();
  const { t } = useTranslation("expenses");
  const remaining = storedDecimalInput(e.remaining);
  const form = useForm<PaymentValues>(
    paymentValues(today, remaining, e.payment_reference, e.payment_bank_account_id),
  );
  const { data, errors, processing } = form;
  const markAsPaid = data.mark_as_paid ?? sameAmount(data.amount, e.remaining);

  const local = useLocalCurrency();
  const bank = foreignAccountOf(accounts, data.bank_account_id);
  const amount = decimalString(data.amount, "");
  const automatic = bank?.currency === local && !data.account_amount && amount && data.paid_on;
  const query = (date: string) => ({ payment_amount: amount, payment_date: date });
  useLookup("paymentQuote", automatic ? query(data.paid_on) : null);
  const { reload, reloading } = useReload();
  const suggestion = (prop: unknown, date: string) => {
    const quote = lookupValue(prop as Lookup<PaymentQuote> | undefined);
    return quote?.expense_id === e.id &&
      quote.date === date &&
      quote.amount === amount &&
      quote.local
      ? storedDecimalInput(quote.local)
      : "";
  };
  const quote = usePage().props.paymentQuote;
  const accountAmount = automatic ? suggestion(quote, data.paid_on) : data.account_amount;

  const submit = (paidOn: string, value = accountAmount) => {
    form.transform((values) =>
      paymentPayload({ ...values, account_amount: value }, paidOn, accounts),
    );
    form.post(`/expenses/${e.id}/payments`, { preserveScroll: true, onSuccess: onClose });
  };
  const dueOn = e.due_on;
  const payOnDueDate = (date: string) => {
    if (!automatic || date === data.paid_on) return submit(date);
    reload("paymentQuote", query(date), {
      onSuccess: ({ props }) => submit(date, suggestion(props.paymentQuote, date)),
    });
  };

  return (
    <form
      className="grid gap-4"
      onSubmit={(ev) => {
        ev.preventDefault();
        submit(data.paid_on);
      }}
    >
      <DialogHeader>
        <DialogTitle className="mr-8">{t("payment.title", { number: e.number })}</DialogTitle>
      </DialogHeader>
      <PaymentSummary
        party={t("payment.supplier")}
        name={e.supplier_name || "—"}
        label={t("payment.expenseAmount")}
        total={money(e.total, e.currency)}
      />
      <fieldset disabled={reloading || processing}>
        <FieldGroup className="gap-4">
          <PaymentFields
            ns="expenses"
            v={{ ...data, account_amount: accountAmount }}
            set={(patch) => form.setData((p) => ({ ...p, ...patch }))}
            errors={errors}
            currency={e.currency}
            accounts={accounts}
            markAsPaid={markAsPaid}
          />
        </FieldGroup>
      </fieldset>
      <PaymentFooter
        ns="expenses"
        processing={processing || reloading}
        paidToday={data.paid_on === today}
        onDueDate={dueOn ? () => payOnDueDate(dueOn) : undefined}
        onClose={onClose}
      />
    </form>
  );
}
