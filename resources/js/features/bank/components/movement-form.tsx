import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { FormMethod } from "@/types/shared";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { DateInput } from "@/components/common/date-input";
import { DocumentDialogShell } from "@/components/common/document-dialog-shell";
import { FormRow } from "@/components/common/form-row";
import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { decimalString } from "@/lib/amount";
import { currencySymbol, storedDecimalInput } from "@/lib/format";
import { cn } from "cn";
import type { LedgerAccount, Movement } from "@/types/bank";
import { useToday } from "@/features/navigation/lib/shell-props";
import { BankAccountKind } from "@/types/bank";

interface MovementValues {
  paid_on: string;
  amount: string;
  payment_reference: string;
  note: string;
}

export function MovementForm({
  account,
  initial,
  action,
  submitLabel,
  extra,
  className,
  onSuccess,
}: {
  account: Pick<LedgerAccount, "kind" | "currency">;
  initial?: Pick<Movement, "paid_on" | "amount" | "payment_reference" | "note">;
  action: { url: string; method: FormMethod };
  submitLabel?: string;
  extra?: React.ReactNode;
  className?: string;
  onSuccess?: () => void;
}) {
  const today = useToday();
  const reference = usePaymentReference();
  const { t } = useTranslation("bank");
  const form = useForm<MovementValues>({
    paid_on: initial?.paid_on ?? today,
    amount: initial ? storedDecimalInput(initial.amount) : "",
    payment_reference: initial?.payment_reference ?? "",
    note: initial?.note ?? "",
  });
  const { data, errors, processing } = form;
  return (
    <form
      className={cn(inner, "py-8", className)}
      onSubmit={(e) => {
        e.preventDefault();
        form.transform((v) => ({
          paid_on: v.paid_on,
          amount: decimalString(v.amount, v.amount),
          payment_reference: v.payment_reference || null,
          note: v.note || null,
        }));
        form.submit(action.method, action.url, { preserveScroll: true, onSuccess });
      }}
    >
      <FieldGroup className="mx-auto max-w-2xl gap-4">
        <FormRow label={t("movement.paidOn")} htmlFor="paidOn">
          <DateInput
            id="paidOn"
            required
            validate
            className="w-44"
            value={data.paid_on}
            onChange={(e) => form.setData("paid_on", e.target.value)}
          />
          {errors.paid_on && <FieldError className="w-full">{errors.paid_on}</FieldError>}
        </FormRow>
        <FormRow
          label={t("movement.amount", { currency: currencySymbol(account.currency) })}
          htmlFor="amount"
        >
          <div className="flex items-center gap-2">
            <Input
              id="amount"
              required
              inputMode="decimal"
              className="w-44 text-right"
              aria-invalid={!!errors.amount}
              value={data.amount}
              onChange={(e) => form.setData("amount", e.target.value)}
            />
            <span aria-hidden className="text-muted-foreground">
              {currencySymbol(account.currency)}
            </span>
          </div>
          {errors.amount && <FieldError className="w-full">{errors.amount}</FieldError>}
        </FormRow>
        {account.kind === BankAccountKind.Bank && (
          <FormRow label={reference.label} htmlFor="payment_reference">
            <Input
              id="payment_reference"
              className="w-72 max-w-full"
              aria-invalid={!!errors.payment_reference}
              value={data.payment_reference}
              onChange={(e) => form.setData("payment_reference", e.target.value)}
            />
            {errors.payment_reference && (
              <FieldError className="w-full">{errors.payment_reference}</FieldError>
            )}
          </FormRow>
        )}
        <FormRow label={t("movement.note")} htmlFor="note">
          <Textarea
            id="note"
            className="max-w-xl"
            aria-invalid={!!errors.note}
            value={data.note}
            onChange={(e) => form.setData("note", e.target.value)}
          />
          {errors.note && <FieldError className="w-full">{errors.note}</FieldError>}
        </FormRow>
        <div className="mt-4 flex justify-center gap-3">
          <Button type="submit" variant="secondary" size="lg" disabled={processing}>
            {processing && <Spinner data-icon="inline-start" />}
            {submitLabel ?? t("movement.save")}
          </Button>
          {extra}
        </div>
      </FieldGroup>
    </form>
  );
}

export function NewMovementDialog({
  account,
  onClose,
}: {
  account: Pick<LedgerAccount, "id" | "name" | "kind" | "currency">;
  onClose: () => void;
}) {
  const { t } = useTranslation("bank");
  return (
    <DocumentDialogShell onClose={onClose}>
      <DialogHeader>
        <DialogTitle className="mr-8">
          {t("movement.newTitle", { account: account.name })}
        </DialogTitle>
      </DialogHeader>
      <MovementForm
        account={account}
        action={{ url: `/bank/accounts/${account.id}/movements`, method: FormMethod.Post }}
        className="px-0 md:px-0 lg:px-0 py-4"
        onSuccess={onClose}
      />
    </DocumentDialogShell>
  );
}
