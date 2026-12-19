import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { ReceiptMark } from "@/components/layout/brand";
import { DateInput } from "@/components/common/date-input";
import { FormRow } from "@/components/common/form-row";
import { Button } from "@/components/ui/button";
import { DialogFooter } from "@/components/ui/dialog";
import { FieldError, FieldSeparator } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Spinner } from "@/components/ui/spinner";
import { Switch } from "@/components/ui/switch";
import type { PaymentValues } from "@/features/payments/lib/payment-values";
import { foreignAccountOf } from "@/features/payments/lib/payment-values";
import type { PaymentAccount } from "@/types/invoices";

type PaymentNamespace = "invoices" | "expenses";

export function PaymentSummary({
  party,
  name,
  label,
  total,
  remaining,
}: {
  party: string;
  name: string;
  label: string;
  total: string;
  remaining?: { label: string; value: string };
}) {
  return (
    <div className="ticket relative flex items-center justify-between gap-4 px-5 py-4">
      <dl className="relative flex min-w-0 flex-1 flex-wrap gap-x-7 gap-y-2">
        <div className="min-w-0 flex-1 basis-full sm:basis-40">
          <dt className="text-xs text-ink/75">{party}</dt>
          <dd className="mt-1 text-base font-semibold wrap-anywhere">{name || "—"}</dd>
        </div>
        <div>
          <dt className="text-xs text-ink/75">{label}</dt>
          <dd className="font-heading text-xl font-bold tabular-nums wrap-anywhere">{total}</dd>
        </div>
        {remaining && (
          <div>
            <dt className="text-xs text-ink/75">{remaining.label}</dt>
            <dd className="font-heading text-xl font-bold tabular-nums wrap-anywhere">
              {remaining.value}
            </dd>
          </div>
        )}
      </dl>
      <ReceiptMark />
    </div>
  );
}

export function PaymentFields({
  ns,
  v,
  set,
  errors,
  currency,
  accounts,
  allowNoAccount = true,
  markAsPaid,
  children,
}: {
  ns: PaymentNamespace;
  v: PaymentValues;
  set: (patch: Partial<PaymentValues>) => void;
  errors: Partial<Record<keyof PaymentValues, string>>;
  currency: string;
  accounts?: PaymentAccount[];
  allowNoAccount?: boolean;
  markAsPaid: boolean;
  children?: ReactNode;
}) {
  const { t } = useTranslation(ns);
  const reference = usePaymentReference();
  const localCurrency = useLocalCurrency(currency);
  const foreignAccount = foreignAccountOf(accounts, v.bank_account_id);
  const fieldError = (key: keyof PaymentValues) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;
  return (
    <>
      <FieldSeparator>
        <span className="text-sm font-semibold">{t("payment.details")}</span>
      </FieldSeparator>
      <FormRow label={t("payment.paidOn")} htmlFor="paidOn">
        <DateInput
          id="paidOn"
          required
          validate
          className="w-44"
          value={v.paid_on}
          onChange={(e) => set({ paid_on: e.target.value, local_amount: "" })}
        />
        {fieldError("paid_on")}
      </FormRow>
      <FormRow label={t("payment.amount")} htmlFor="amount">
        <Input
          id="amount"
          inputMode="decimal"
          className="w-44 text-right"
          aria-invalid={!!errors.amount}
          value={v.amount}
          onChange={(e) => {
            set({ amount: e.target.value, local_amount: "" });
          }}
        />
        <span className="text-sm text-muted-foreground">{currency}</span>
        {fieldError("amount")}
      </FormRow>
      <FormRow toggle label={t("payment.markAsPaid")} htmlFor="markPaid">
        <Switch
          id="markPaid"
          checked={markAsPaid}
          onCheckedChange={(checked) => set({ mark_as_paid: checked })}
        />
      </FormRow>
      {children}

      <FormRow
        label={reference.automatic ? t("payment.paymentReference") : reference.label}
        htmlFor="payment_reference"
      >
        <Input
          id="payment_reference"
          className="w-72 max-w-full"
          aria-invalid={!!errors.payment_reference}
          value={v.payment_reference}
          onChange={(e) => set({ payment_reference: e.target.value })}
        />
        {fieldError("payment_reference")}
      </FormRow>
      {accounts && (
        <FormRow label={t("payment.bankAccount")} htmlFor="bank">
          <NativeSelect
            id="bank"
            className="w-64"
            aria-invalid={!!errors.bank_account_id}
            value={v.bank_account_id ?? ""}
            onChange={(e) =>
              set({
                bank_account_id: e.target.value ? Number(e.target.value) : null,
                account_amount: "",
                local_amount: "",
              })
            }
          >
            {allowNoAccount && <NativeSelectOption value="">—</NativeSelectOption>}
            {accounts.map((a) => (
              <NativeSelectOption key={a.id} value={a.id}>
                {a.name} ({a.currency})
              </NativeSelectOption>
            ))}
          </NativeSelect>
          {fieldError("bank_account_id")}
        </FormRow>
      )}
      {foreignAccount && (
        <FormRow
          label={t("payment.accountAmount", { currency: foreignAccount.currency })}
          htmlFor="accountAmount"
        >
          <Input
            id="accountAmount"
            inputMode="decimal"
            className="w-44 text-right"
            aria-invalid={!!errors.account_amount}
            value={v.account_amount}
            onChange={(e) => set({ account_amount: e.target.value })}
          />
          <span className="text-sm text-muted-foreground">{foreignAccount.currency}</span>
          {fieldError("account_amount")}
        </FormRow>
      )}
      {currency !== localCurrency && foreignAccount?.currency !== localCurrency && (
        <FormRow
          label={t("payment.localAmount", { currency: localCurrency })}
          htmlFor="localAmount"
        >
          <Input
            id="localAmount"
            inputMode="decimal"
            placeholder={t("payment.automaticRate")}
            className="w-44 text-right"
            aria-invalid={!!errors.local_amount}
            value={v.local_amount}
            onChange={(e) => set({ local_amount: e.target.value })}
          />
          <span className="text-sm text-muted-foreground">{localCurrency}</span>
          {fieldError("local_amount")}
        </FormRow>
      )}
    </>
  );
}

export function PaymentFooter({
  ns,
  processing,
  paidToday,
  onDueDate,
  onClose,
}: {
  ns: PaymentNamespace;
  processing: boolean;
  paidToday: boolean;
  onDueDate?: () => void;
  onClose: () => void;
}) {
  const { t } = useTranslation(ns);
  const { t: tc } = useTranslation();
  return (
    <DialogFooter className="mt-2">
      <Button type="button" variant="ghost" onClick={onClose}>
        {tc("actions.cancel")}
      </Button>
      {onDueDate && (
        <Button type="button" variant="outline" disabled={processing} onClick={onDueDate}>
          {t("payment.paidOnDueDate")}
        </Button>
      )}
      <Button type="submit" variant="secondary" disabled={processing}>
        {processing && <Spinner data-icon="inline-start" />}
        {paidToday ? t("payment.paidToday") : t("payment.record")}
      </Button>
    </DialogFooter>
  );
}
