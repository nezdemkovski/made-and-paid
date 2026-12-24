import { useTranslation } from "react-i18next";

import { CurrencyOptions } from "@/components/common/currency-options";
import { FormRow } from "@/components/common/form-row";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import { PaymentMethods } from "@/features/payments/components/payment-methods";
import { decimalString, isPositive } from "@/lib/amount";
import { decimalInput } from "@/lib/format";
import { PaymentMethod } from "@/types/documents";
import type { ExpenseValues } from "@/types/expenses";

type PaymentValues = Pick<
  ExpenseValues,
  | "bank_account_number"
  | "iban"
  | "swift_bic"
  | "payment_method"
  | "custom_payment_method"
  | "currency"
  | "exchange_rate"
>;

interface Props {
  values: PaymentValues;
  set: (patch: Partial<PaymentValues>) => void;
  errors: Record<string, string>;
}

const fieldErrorOf = (errors: Record<string, string>) => (key: string) =>
  errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;

export function SupplierAccountFields({ values: v, set, errors }: Props) {
  const { t } = useTranslation("expenses");
  const fieldError = fieldErrorOf(errors);
  return (
    <>
      <FormRow label={t("fields.bankAccountNumber")} htmlFor="accountNumber">
        <Input
          id="accountNumber"
          className="w-56"
          aria-invalid={!!errors.bank_account_number}
          value={v.bank_account_number ?? ""}
          onChange={(e) => set({ bank_account_number: e.target.value || null })}
        />
        {fieldError("bank_account_number")}
      </FormRow>
      <FormRow label="IBAN" htmlFor="iban">
        <Input
          id="iban"
          className="w-72"
          aria-invalid={!!errors.iban}
          value={v.iban ?? ""}
          onChange={(e) => set({ iban: e.target.value || null })}
        />
        {fieldError("iban")}
      </FormRow>
      <FormRow label="SWIFT/BIC" htmlFor="swift">
        <Input
          id="swift"
          className="w-44"
          aria-invalid={!!errors.swift_bic}
          value={v.swift_bic ?? ""}
          onChange={(e) => set({ swift_bic: e.target.value || null })}
        />
        {fieldError("swift_bic")}
      </FormRow>
    </>
  );
}

export function ExpensePaymentMethodFields({
  values: v,
  set,
  errors,
  methods,
}: Props & { methods: PaymentMethod[] }) {
  const { t } = useTranslation("expenses");
  const fieldError = fieldErrorOf(errors);
  return (
    <>
      <FormRow label={t("fields.paymentMethod")}>
        <div className="flex w-full min-w-0 flex-col gap-2">
          <PaymentMethods
            label={t("fields.paymentMethod")}
            value={v.payment_method}
            methods={methods}
            onChange={(payment_method) => set({ payment_method })}
          />
          {fieldError("payment_method")}
        </div>
      </FormRow>
      {v.payment_method === PaymentMethod.Custom && (
        <FormRow label={t("fields.customPaymentMethod")} htmlFor="customPayment">
          <Input
            id="customPayment"
            className="w-56"
            aria-invalid={!!errors.custom_payment_method}
            value={v.custom_payment_method ?? ""}
            onChange={(e) => set({ custom_payment_method: e.target.value || null })}
          />
          {fieldError("custom_payment_method")}
        </FormRow>
      )}
    </>
  );
}

export function CurrencyRateField({
  values: v,
  set,
  errors,
  currencies,
  localCurrency,
  loadedRates,
}: Props & { currencies: string[]; localCurrency: string; loadedRates: number }) {
  const { t } = useTranslation("expenses");
  const fieldError = fieldErrorOf(errors);
  return (
    <FormRow label={t("fields.currency")} htmlFor="currency">
      <NativeSelect
        id="currency"
        className="w-28"
        value={v.currency}
        onChange={(e) => {
          const currency = e.target.value;
          if (currency !== v.currency) set({ currency, exchange_rate: "" });
        }}
      >
        <CurrencyOptions currencies={currencies} />
      </NativeSelect>
      {v.currency !== localCurrency && (
        <Input
          key={`${v.currency}-${loadedRates}`}
          aria-label={t("fields.exchangeRate")}
          aria-invalid={!!errors.exchange_rate}
          inputMode="decimal"
          className="w-28 text-right"
          defaultValue={isPositive(v.exchange_rate) ? decimalInput(v.exchange_rate) : ""}
          onChange={(e) => set({ exchange_rate: decimalString(e.target.value, "") })}
        />
      )}
      {fieldError("currency")}
      {fieldError("exchange_rate")}
    </FormRow>
  );
}
