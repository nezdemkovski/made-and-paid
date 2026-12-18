import { Link } from "@inertiajs/react";
import type { InertiaFormProps } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { CurrencyOptions } from "@/components/common/currency-options";
import { DateInput } from "@/components/common/date-input";
import { FormRow } from "@/components/common/form-row";
import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import type { DealValues } from "@/features/deals/lib/deal-values";
import { SubjectCombobox } from "@/features/subjects/components/subject-combobox";
import { useExchangeRate } from "@/lib/document-form";
import { cn } from "cn";
import type { DealFlow } from "@/types/deals";
import type { ContactOption } from "@/types/invoices";

export function DealForm({
  form,
  flows,
  contacts,
  currencies,
  localCurrency,
  submitLabel,
  withNote,
  onSubmit,
}: {
  form: InertiaFormProps<DealValues>;
  flows: DealFlow[];
  contacts: ContactOption[];
  currencies: string[];
  localCurrency: string;
  submitLabel: string;
  withNote?: boolean;
  onSubmit: () => void;
}) {
  const { t } = useTranslation("deals");
  const v = form.data;
  useExchangeRate(form, localCurrency, v.start_date);
  const errors = form.errors as Partial<Record<keyof DealValues, string>>;
  const set = (patch: Partial<DealValues>) => form.setData((prev) => ({ ...prev, ...patch }));
  const error = (key: keyof DealValues) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;

  return (
    <form
      className={cn(inner, "py-8")}
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit();
      }}
    >
      <FieldGroup className="mx-auto max-w-3xl gap-4">
        <FormRow label={t("form.subject")} htmlFor="deal-subject" required>
          <SubjectCombobox
            id="deal-subject"
            contacts={contacts}
            value={v.contact_id}
            onChange={(c) => set({ contact_id: c?.id ?? null })}
            invalid={!!errors.contact_id}
          />
          {error("contact_id")}
        </FormRow>
        <FormRow label={t("form.name")} htmlFor="deal-name" required>
          <Input
            id="deal-name"
            className="max-w-sm"
            value={v.name}
            aria-invalid={!!errors.name}
            onChange={(e) => set({ name: e.target.value })}
          />
          {error("name")}
        </FormRow>
        <FormRow label={t("form.flow")} htmlFor="deal-flow" hint={t("form.flowHint")}>
          <NativeSelect
            id="deal-flow"
            className="w-64"
            value={v.deal_flow_id ?? ""}
            onChange={(e) => set({ deal_flow_id: Number(e.target.value) })}
          >
            {flows.map((f) => (
              <NativeSelectOption key={f.id} value={f.id}>
                {f.name}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          <Link href="/settings/deal-flows/create" className="text-sm">
            {t("form.newFlow")}
          </Link>
          {error("deal_flow_id")}
        </FormRow>
        <FormRow label={t("form.amount")} htmlFor="deal-amount">
          <Input
            id="deal-amount"
            inputMode="decimal"
            className="w-40 text-right"
            value={v.amount}
            aria-invalid={!!errors.amount}
            onChange={(e) => set({ amount: e.target.value })}
          />
          <NativeSelect
            aria-label={t("form.currency")}
            className="w-28"
            value={v.currency}
            onChange={(e) => {
              const currency = e.target.value;
              set({ currency, exchange_rate: currency === localCurrency ? "1" : "" });
            }}
          >
            <CurrencyOptions currencies={currencies} />
          </NativeSelect>
          {error("amount")}
          {error("currency")}
        </FormRow>
        {v.currency !== localCurrency && (
          <FormRow label={t("form.exchangeRate")} htmlFor="deal-rate" required>
            <Input
              id="deal-rate"
              inputMode="decimal"
              className="w-32 text-right"
              value={v.exchange_rate}
              aria-invalid={!!errors.exchange_rate}
              onChange={(e) => set({ exchange_rate: e.target.value })}
            />
            {error("exchange_rate")}
          </FormRow>
        )}
        <FormRow label={t("form.startDate")} htmlFor="deal-start">
          <DateInput
            id="deal-start"
            className="w-44"
            value={v.start_date}
            onChange={(e) => set({ start_date: e.target.value })}
          />
          {error("start_date")}
        </FormRow>
        {withNote && (
          <FormRow label={t("form.note")} htmlFor="deal-note">
            <Textarea
              id="deal-note"
              className="max-w-xl"
              value={v.note}
              onChange={(e) => set({ note: e.target.value })}
            />
            {error("note")}
          </FormRow>
        )}
        <div className="mt-6 flex justify-center">
          <Button type="submit" variant="secondary" size="lg" disabled={form.processing}>
            {form.processing && <Spinner data-icon="inline-start" />}
            {submitLabel}
          </Button>
        </div>
      </FieldGroup>
    </form>
  );
}
