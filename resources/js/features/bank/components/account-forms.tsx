import { router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { CurrencyOptions } from "@/components/common/currency-options";
import { DocumentDialogShell } from "@/components/common/document-dialog-shell";
import { FormRow } from "@/components/common/form-row";
import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { Spinner } from "@/components/ui/spinner";
import { decimalString } from "@/lib/amount";
import { storedDecimalInput } from "@/lib/format";
import { cn } from "cn";
import type { LedgerAccount } from "@/types/bank";

interface CashValues {
  name: string;
  currency: string;
  initial_balance: string;
}

function CashFields({
  form,
  currencies,
  locked,
}: {
  form: ReturnType<typeof useForm<CashValues>>;
  currencies: string[];
  locked: boolean;
}) {
  const { t } = useTranslation("bank");
  const { data, errors } = form;
  return (
    <>
      <FormRow label={t("settings.cash.name")} htmlFor="cash-name" required>
        <Input
          id="cash-name"
          required
          aria-invalid={!!errors.name}
          value={data.name}
          onChange={(e) => form.setData("name", e.target.value)}
        />
        {errors.name && <FieldError className="w-full">{errors.name}</FieldError>}
      </FormRow>
      <FormRow
        label={t("settings.cash.currency")}
        htmlFor="cash-currency"
        hint={locked ? t("settings.cash.currencyLocked") : undefined}
      >
        <NativeSelect
          id="cash-currency"
          className="w-28"
          disabled={locked}
          aria-invalid={!!errors.currency}
          value={data.currency}
          onChange={(e) => form.setData("currency", e.target.value)}
        >
          <CurrencyOptions currencies={currencies} />
        </NativeSelect>
        {errors.currency && <FieldError className="w-full">{errors.currency}</FieldError>}
      </FormRow>
      <FormRow label={t("settings.cash.initialBalance")} htmlFor="cash-initial">
        <Input
          id="cash-initial"
          inputMode="decimal"
          className="w-40 text-right"
          aria-invalid={!!errors.initial_balance}
          value={data.initial_balance}
          onChange={(e) => form.setData("initial_balance", e.target.value)}
        />
        {errors.initial_balance && (
          <FieldError className="w-full">{errors.initial_balance}</FieldError>
        )}
      </FormRow>
    </>
  );
}

const cashPayload = (v: CashValues) => ({
  name: v.name,
  currency: v.currency,
  initial_balance: decimalString(v.initial_balance),
});

export function CashAccountForm({
  account,
  currencies,
}: {
  account: LedgerAccount;
  currencies: string[];
}) {
  const { t } = useTranslation("bank");
  const [confirm, dialog] = useConfirm();
  const form = useForm<CashValues>({
    name: account.name,
    currency: account.currency,
    initial_balance: storedDecimalInput(account.initial_balance),
  });
  return (
    <form
      className={cn(inner, "py-8")}
      onSubmit={(e) => {
        e.preventDefault();
        form.transform(cashPayload);
        form.put(`/bank/accounts/${account.id}`, { preserveScroll: true });
      }}
    >
      {dialog}
      <FieldGroup className="mx-auto max-w-2xl gap-4">
        <CashFields form={form} currencies={currencies} locked={account.currency_locked} />
        <div className="mt-4 flex flex-wrap justify-center gap-3">
          <Button type="submit" variant="secondary" size="lg" disabled={form.processing}>
            {form.processing && <Spinner data-icon="inline-start" />}
            {t("settings.cash.save")}
          </Button>
          {account.deletable && (
            <Button
              type="button"
              variant="destructive"
              size="lg"
              onClick={() =>
                confirm({
                  title: t("settings.cash.confirmDelete"),
                  destructive: true,
                  onConfirm: () => router.delete(`/bank/cash-registers/${account.id}`),
                })
              }
            >
              {t("settings.cash.delete")}
            </Button>
          )}
        </div>
      </FieldGroup>
    </form>
  );
}

export function NewCashRegisterDialog({
  currencies,
  currency,
  onClose,
}: {
  currencies: string[];
  currency: string;
  onClose: () => void;
}) {
  const { t } = useTranslation("bank");
  const form = useForm<CashValues>({ name: "", currency, initial_balance: "0" });
  return (
    <DocumentDialogShell onClose={onClose}>
      <form
        className="grid gap-4"
        onSubmit={(e) => {
          e.preventDefault();
          form.transform(cashPayload);
          form.post("/bank/cash-registers", { onSuccess: onClose });
        }}
      >
        <DialogHeader>
          <DialogTitle className="mr-8">{t("settings.cash.newTitle")}</DialogTitle>
        </DialogHeader>
        <FieldGroup className="gap-4">
          <CashFields form={form} currencies={currencies} locked={false} />
          <div className="mt-4 flex flex-wrap justify-center gap-3">
            <Button type="submit" variant="secondary" size="lg" disabled={form.processing}>
              {form.processing && <Spinner data-icon="inline-start" />}
              {t("settings.cash.save")}
            </Button>
          </div>
        </FieldGroup>
      </form>
    </DocumentDialogShell>
  );
}
