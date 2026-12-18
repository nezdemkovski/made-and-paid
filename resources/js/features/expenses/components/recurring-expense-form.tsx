import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { usePreview } from "@/features/documents/lib/preview";
import { PaymentMethods } from "@/features/payments/components/payment-methods";
import { SelectChoice } from "@/lib/select-choice";
import { TodoCreatedAs } from "@/types/todos";
import { ContactType } from "@/types/contacts";
import { useMemo, useState } from "react";
import type { InertiaFormProps } from "@inertiajs/react";
import { InfoIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { CurrencyOptions } from "@/components/common/currency-options";
import { DateInput } from "@/components/common/date-input";
import {
  EditorHeading,
  EditorActions,
  MoreOptionsButton,
  UnshownErrors,
} from "@/components/common/document-form";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { VatPriceModeSwitch } from "@/components/common/vat-price-mode";
import { inner } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Popover, PopoverContent, PopoverTrigger } from "@/components/ui/popover";
import { Separator } from "@/components/ui/separator";
import { Spinner } from "@/components/ui/spinner";
import { Switch } from "@/components/ui/switch";
import { hasOtherAccount } from "@/features/expenses/lib/expense-values";
import { recurringPreviewQuery } from "@/features/expenses/lib/recurring-input";
import { TotalBar } from "@/features/invoices/components/invoice-form";
import { ExpenseVatFields } from "@/features/countries/cz/vat/components/expense-vat-fields";
import { ExpenseRounding } from "@/features/expenses/components/expense-rounding";
import { LinesEditor } from "@/features/invoices/components/lines-editor";
import { useToday, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { SubjectCombobox } from "@/features/subjects/components/subject-combobox";

import { TagPicker } from "@/features/tags/components/tag-picker";
import { PERIOD_PRESETS, PeriodPreset, presetOf } from "@/features/templates/lib/generator-values";
import { decimalString } from "@/lib/amount";
import { decimalInput } from "@/lib/format";
import { dueOptions, expenseDocumentTypeOptions } from "@/lib/labels";
import { useExchangeRate, useRevealOnError } from "@/lib/document-form";
import { cn } from "cn";
import { PaymentMethod } from "@/types/documents";
import type { ExpenseGeneratorFormProps, ExpenseGeneratorValues } from "@/types/expense-generators";
import type { ExpenseDocumentType } from "@/types/expenses";
import type { RecurrenceUnit } from "@/types/generators";

const MORE_FIELDS = [
  "bank_account_number",
  "iban",
  "swift_bic",
  "payment_method",
  "custom_payment_method",
  "transferred_tax_liability",
  "reverse_charge_code",
  "vat_deduction_percent",
];
const SHOWN_FIELDS = new Set([
  ...MORE_FIELDS,
  "tags",
  "name",
  "contact_id",
  "draft",
  "document_type",
  "original_number",
  "payment_reference",
  "start_on",
  "period_count",
  "period_unit",
  "end_on",
  "due",
  "currency",
  "exchange_rate",
]);

export function RecurringExpenseForm({
  form,
  options,
  submitLabel,
  onSubmit,
}: {
  form: InertiaFormProps<ExpenseGeneratorValues>;
  options: ExpenseGeneratorFormProps;
  submitLabel: string;
  onSubmit: (otherAccount: boolean, wantEnd: boolean) => void;
}) {
  const today = useToday();
  const { t } = useTranslation("expenses");
  const { t: tc } = useTranslation();
  const { t: tt } = useTranslation("tags");
  const reference = usePaymentReference();
  const localCurrency = useLocalCurrency();
  const v = form.data;
  const errors = form.errors as Record<string, string>;
  const set = (patch: Partial<ExpenseGeneratorValues>) =>
    form.setData((prev) => ({ ...prev, ...patch }));
  const [preset, setPreset] = useState<PeriodPreset>(presetOf(v.period_count, v.period_unit));
  const [wantEnd, setWantEnd] = useState(!!v.end_on);
  const dueValues = dueOptions().map((o) => o.value as string);
  const [customDue, setCustomDue] = useState(!dueValues.includes(String(v.due)));
  const [otherAccount, setOtherAccount] = useState(() => hasOtherAccount(v));
  const [more, setMore] = useRevealOnError(
    MORE_FIELDS,
    errors,
    v.transferred_tax_liability || v.vat_deduction_percent != null,
  );
  const loadedRates = useExchangeRate(form, localCurrency, v.start_on);
  const defaults = options.documentDefaults;
  const chargesVat = defaults.charges_vat;
  const canReverseCharge = defaults.can_reverse_charge;

  const { result: totals, retry } = usePreview(
    useMemo(() => recurringPreviewQuery(v), [v]),
    options.preview,
  );
  const reverseCharge = totals?.transferred_tax_liability ?? false;

  const fieldError = (key: string) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit(otherAccount, wantEnd);
      }}
    >
      <section className={cn(inner, "py-6")}>
        <Alert className="mx-auto mb-6 max-w-3xl">
          <InfoIcon />
          <AlertDescription>{t("recurring.intro")}</AlertDescription>
        </Alert>
        <div className="grid gap-6 lg:grid-cols-2 lg:gap-10">
          <FieldGroup className="min-w-0 gap-4">
            <EditorHeading step={1}>{tc("editor.cost")}</EditorHeading>
            <FormRow label={tt("label")}>
              <TagPicker all={options.tags} value={v.tags} onChange={(tags) => set({ tags })} />
              {fieldError("tags")}
            </FormRow>
            <FormRow label={t("recurring.fields.name")} htmlFor="name" required>
              <Input
                id="name"
                required
                className="max-w-md"
                aria-invalid={!!errors.name}
                placeholder={t("recurring.fields.namePlaceholder")}
                value={v.name}
                onChange={(e) => set({ name: e.target.value })}
              />
              {fieldError("name")}
            </FormRow>
            <FormRow label={t("fields.supplier")} htmlFor="supplier" required>
              <div className="min-w-64 flex-1">
                <SubjectCombobox
                  id="supplier"
                  contacts={options.contacts}
                  search={{ limited: options.contactsLimited, kind: ContactType.Supplier }}
                  placeholder={t("fields.selectSupplier")}
                  value={v.contact_id}
                  invalid={!!errors.contact_id}
                  onChange={(c) => set({ contact_id: c?.id ?? null })}
                />
              </div>
              {fieldError("contact_id")}
            </FormRow>
            <FormRow label={t("recurring.fields.createAs")} hint={t("recurring.createAsHint")}>
              <Segmented
                aria-label={t("recurring.fields.createAs")}
                value={v.draft ? TodoCreatedAs.Draft : TodoCreatedAs.Expense}
                onChange={(x) => set({ draft: x === TodoCreatedAs.Draft })}
                options={[
                  { value: TodoCreatedAs.Draft, label: t("recurring.createAs.draft") },
                  { value: TodoCreatedAs.Expense, label: t("recurring.createAs.expense") },
                ]}
              />
            </FormRow>
            <FormRow label={t("fields.documentType")}>
              <Segmented
                aria-label={t("fields.documentType")}
                value={v.document_type as string}
                onChange={(type) => set({ document_type: type as ExpenseDocumentType })}
                options={expenseDocumentTypeOptions(options.documentTypes)}
              />
              {fieldError("document_type")}
            </FormRow>
            <FormRow label={t("fields.originalNumber")} htmlFor="orig">
              <Input
                id="orig"
                className="w-44"
                aria-invalid={!!errors.original_number}
                value={v.original_number ?? ""}
                onChange={(e) => set({ original_number: e.target.value || null })}
              />
              {fieldError("original_number")}
            </FormRow>

            <FormRow label={reference.label} htmlFor="payment_reference">
              <Input
                id="payment_reference"
                className="w-44"
                aria-invalid={!!errors.payment_reference}
                value={v.payment_reference ?? ""}
                onChange={(e) => set({ payment_reference: e.target.value || null })}
              />
              {fieldError("payment_reference")}
            </FormRow>
          </FieldGroup>
          <FieldGroup className="min-w-0 gap-4">
            <EditorHeading step={2}>{tc("editor.recurrence")}</EditorHeading>
            <FormRow label={t("recurring.fields.start")} htmlFor="start">
              <DateInput
                id="start"
                className="w-44"
                min={today}
                aria-invalid={!!errors.start_on}
                value={v.start_on}
                onChange={(e) => set({ start_on: e.target.value })}
              />
              {fieldError("start_on")}
            </FormRow>
            <FormRow toggle label={t("recurring.fields.lastDayInMonth")} htmlFor="lastDay">
              <Switch
                id="lastDay"
                checked={v.last_day_in_month}
                onCheckedChange={(last_day_in_month) => set({ last_day_in_month })}
              />
            </FormRow>
            <FormRow label={t("recurring.fields.period")} htmlFor="period">
              <NativeSelect
                id="period"
                className="w-40"
                value={preset}
                onChange={(e) => {
                  const p = e.target.value as PeriodPreset;
                  setPreset(p);
                  if (p !== PeriodPreset.Custom) {
                    const [n, unit] = p.split("_");
                    set({ period_count: Number(n), period_unit: unit as RecurrenceUnit });
                  }
                }}
              >
                {[...PERIOD_PRESETS, PeriodPreset.Custom].map((p) => (
                  <NativeSelectOption key={p} value={p}>
                    {t(`recurring.periods.${p}`)}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
              {preset === PeriodPreset.Custom && (
                <>
                  <Input
                    aria-label={t("recurring.fields.periodCount")}
                    type="number"
                    min={1}
                    className="w-20"
                    value={v.period_count}
                    onChange={(e) =>
                      set({ period_count: Math.max(1, Number(e.target.value) || 1) })
                    }
                  />
                  <NativeSelect
                    aria-label={t("recurring.fields.period")}
                    className="w-32"
                    value={v.period_unit}
                    onChange={(e) => set({ period_unit: e.target.value as RecurrenceUnit })}
                  >
                    {options.periodUnits.map((u) => (
                      <NativeSelectOption key={u} value={u}>
                        {t(`recurring.units.${u}`, { count: v.period_count })}
                      </NativeSelectOption>
                    ))}
                  </NativeSelect>
                </>
              )}
              {fieldError("period_count")}
              {fieldError("period_unit")}
            </FormRow>
            <FormRow label={t("recurring.fields.wantEndDate")} htmlFor="wantEnd">
              <Checkbox id="wantEnd" checked={wantEnd} onCheckedChange={setWantEnd} />
              {wantEnd && (
                <DateInput
                  aria-label={t("recurring.fields.end")}
                  className="w-44"
                  min={v.start_on}
                  aria-invalid={!!errors.end_on}
                  value={v.end_on ?? ""}
                  onChange={(e) => set({ end_on: e.target.value || null })}
                />
              )}
              {fieldError("end_on")}
            </FormRow>
            <FormRow label={t("recurring.fields.due")} htmlFor="due">
              <NativeSelect
                id="due"
                className="w-40"
                value={customDue ? SelectChoice.Custom : String(v.due)}
                onChange={(e) => {
                  if (e.target.value === SelectChoice.Custom) return setCustomDue(true);
                  setCustomDue(false);
                  set({ due: Number(e.target.value) });
                }}
              >
                {dueOptions().map((o) => (
                  <NativeSelectOption key={o.value} value={o.value}>
                    {o.label}
                  </NativeSelectOption>
                ))}
                <NativeSelectOption value={SelectChoice.Custom}>
                  {t("recurring.periods.custom")}
                </NativeSelectOption>
              </NativeSelect>
              {customDue && (
                <Input
                  aria-label={t("recurring.fields.due")}
                  type="number"
                  min={0}
                  className="w-20"
                  value={v.due}
                  onChange={(e) => set({ due: Math.max(0, Number(e.target.value) || 0) })}
                />
              )}
              {fieldError("due")}
            </FormRow>
            <FormRow toggle label={t("fields.remindDueDate")} htmlFor="remind">
              <Switch
                id="remind"
                checked={v.remind_due_date}
                onCheckedChange={(remind_due_date) => set({ remind_due_date })}
              />
            </FormRow>
            <FormRow label={t("fields.currency")} htmlFor="currency">
              <NativeSelect
                id="currency"
                className="w-28"
                value={v.currency}
                onChange={(e) => {
                  const currency = e.target.value;
                  set({ currency, exchange_rate: "" });
                }}
              >
                <CurrencyOptions currencies={options.currencies} />
              </NativeSelect>
              {v.currency !== localCurrency && (
                <Input
                  aria-label={t("fields.exchangeRate")}
                  aria-invalid={!!errors.exchange_rate}
                  inputMode="decimal"
                  className="w-28 text-right"
                  key={`${v.currency}-${loadedRates}`}
                  defaultValue={Number(v.exchange_rate) > 0 ? decimalInput(v.exchange_rate) : ""}
                  onChange={(e) => set({ exchange_rate: decimalString(e.target.value, "") })}
                />
              )}
              {fieldError("currency")}
              {fieldError("exchange_rate")}
            </FormRow>
            <FormRow toggle label={t("fields.taxDeductible")} htmlFor="deductible">
              <Switch
                id="deductible"
                checked={v.tax_deductible}
                onCheckedChange={(tax_deductible) => set({ tax_deductible })}
              />
            </FormRow>
            <MoreOptionsButton open={more} onToggle={() => setMore((m) => !m)}>
              {t("form.moreOptions")}
            </MoreOptionsButton>
          </FieldGroup>
        </div>
      </section>
      {more && (
        <section className={cn(inner, "border-t bg-surface py-8")}>
          <FieldGroup className="mx-auto max-w-3xl gap-4">
            <FormRow toggle label={t("fields.otherBankAccount")} htmlFor="otherAccount">
              <Switch id="otherAccount" checked={otherAccount} onCheckedChange={setOtherAccount} />
            </FormRow>
            {otherAccount && (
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
            )}
            <FormRow label={t("fields.paymentMethod")}>
              <div className="flex w-full min-w-0 flex-col gap-2">
                <PaymentMethods
                  label={t("fields.paymentMethod")}
                  value={v.payment_method}
                  methods={options.paymentMethods}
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
            {canReverseCharge && (
              <FormRow toggle label={tc("vat.reverseCharge")} htmlFor="reverseCharge">
                <Switch
                  id="reverseCharge"
                  checked={v.transferred_tax_liability}
                  onCheckedChange={(checked) =>
                    set({
                      transferred_tax_liability: checked,
                      reverse_charge_code: null,
                      vat_deduction_percent: null,
                    })
                  }
                />
              </FormRow>
            )}
            <ExpenseVatFields
              values={v}
              set={set}
              errors={errors}
              showDeduction={
                chargesVat && (!v.transferred_tax_liability || v.vat_deduction_percent != null)
              }
            />
          </FieldGroup>
        </section>
      )}
      <Separator />
      <section className={cn(inner, "py-6")}>
        <div className="mb-4">
          <EditorHeading step={3}>{tc("editor.items")}</EditorHeading>
        </div>
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          <Popover>
            <PopoverTrigger render={<Button type="button" variant="link-muted" size="inline" />}>
              {t("recurring.variables")}
            </PopoverTrigger>
            <PopoverContent className="max-w-sm">{t("recurring.variablesHelp")}</PopoverContent>
          </Popover>
          {chargesVat && !reverseCharge && (
            <VatPriceModeSwitch
              value={v.vat_price_mode}
              modes={options.vatPriceModes}
              onChange={(vat_price_mode) => set({ vat_price_mode })}
            />
          )}
        </div>
        <LinesEditor
          form={form}
          vatPayer={chargesVat}
          defaults={{
            unit_name: defaults.unit_name,
            vat_rate: String(defaults.vat_rate),
          }}
          vatRates={options.vatRates}
          amounts={totals?.line_amounts}
          currency={v.currency}
        />
        <ExpenseRounding
          checked={v.round_total}
          onChange={(round_total) => set({ round_total })}
          amount={totals?.rounding}
          currency={v.currency}
        />
      </section>
      {(totals || retry) && (
        <TotalBar retry={retry} total={totals?.total ?? ""} currency={v.currency} />
      )}
      <EditorActions>
        <UnshownErrors errors={errors} shown={(key) => SHOWN_FIELDS.has(key)} />
        <div className="flex justify-end">
          <Button
            type="submit"
            variant="secondary"
            size="lg"
            disabled={form.processing || !v.contact_id || !v.name.trim()}
          >
            {form.processing && <Spinner data-icon="inline-start" />}
            {submitLabel}
          </Button>
        </div>
      </EditorActions>
    </form>
  );
}
