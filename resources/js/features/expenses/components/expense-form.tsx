import { EUPurchase } from "@/types/expenses";
import { CountryFeature } from "@/types/shared";
import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { VatRateSelect } from "@/components/common/vat-rate-select";
import { usePreview } from "@/features/documents/lib/preview";
import { ContactType } from "@/types/contacts";
import { useMemo, useState } from "react";
import type { ReactNode } from "react";
import type { InertiaFormProps } from "@inertiajs/react";
import { EllipsisIcon, PaperclipIcon, XIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { DateInput } from "@/components/common/date-input";
import {
  EditorHeading,
  DocumentEditor,
  EditorActions,
  MoreOptionsButton,
  UnshownErrors,
} from "@/components/common/document-form";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { VatPriceModeSwitch } from "@/components/common/vat-price-mode";
import { VatSummary } from "@/components/common/vat-summary";
import { inner } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { ButtonGroup } from "@/components/ui/button-group";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Separator } from "@/components/ui/separator";
import { Spinner } from "@/components/ui/spinner";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { expensePreviewQuery, hasOtherAccount } from "@/features/expenses/lib/expense-values";
import { ExpenseSubmitNext } from "@/features/expenses/lib/submit-next";
import { AttachmentsField } from "@/features/files/components/attachments-field";
import { TotalBar } from "@/features/documents/components/total-bar";
import {
  CurrencyRateField,
  ExpensePaymentMethodFields,
  SupplierAccountFields,
} from "@/features/expenses/components/expense-payment-fields";
import { ExpenseVatFields } from "@/features/vat-reporting/components/expense-vat-fields";
import { ExpenseRounding } from "@/features/expenses/components/expense-rounding";
import { AmountInput, LinesEditor } from "@/features/invoices/components/lines-editor";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { SubjectCombobox } from "@/features/subjects/components/subject-combobox";
import { lookupValue, useLookup } from "@/lib/lookups";
import { TagPicker } from "@/features/tags/components/tag-picker";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { StructuredInvoiceComparison } from "@/features/expenses/components/structured-invoice-comparison";
import { expenseDocumentTypeOptions } from "@/lib/labels";
import { useExchangeRate, useRevealOnError } from "@/lib/document-form";
import { cn } from "cn";
import { PaymentMethod } from "@/types/documents";
import type {
  ExpenseDocumentType,
  ExpenseFormProps,
  IsdocTotals,
  ExpensePrefill,
  ExpensePreview,
  ExpenseValues,
} from "@/types/expenses";
import type { InboxFile } from "@/types/inbox";
import { VatPriceMode } from "@/types/documents";

const MORE_FIELDS = [
  "bank_account_number",
  "iban",
  "swift_bic",
  "payment_method",
  "custom_payment_method",
  "tax_deductible",
  "income_tax_cost",
  "reverse_charge_code",
  "vat_deduction_percent",
  "vat_car_limit",
  "vat_car_used_on",
  "vat_coefficient",
  "eu_purchase",
  "vat_special_service",
];
const SHOWN_FIELDS = new Set([
  ...MORE_FIELDS,
  "contact_id",
  "document_type",
  "attachment_ids",
  "inbox_file_id",
  "number_series_id",
  "number",
  "description",
  "original_number",
  "payment_reference",
  "issued_on",
  "received_on",
  "taxable_fulfillment_due",
  "due_on",
  "currency",
  "exchange_rate",
  "private_note",
]);

const emptyPreview = (v: ExpenseValues): ExpensePreview => ({
  isdoc_mismatch: false,
  rounding: "0",
  subtotal: "0",
  vat_total: "0",
  total: "0",
  vat_rows: [],
  line_amounts: [],
  transferred_tax_liability: v.transferred_tax_liability,
  vat_price_mode: v.vat_price_mode,
});

const EntryMode = {
  Lines: "lines",
  Total: "total",
} as const;
type EntryMode = (typeof EntryMode)[keyof typeof EntryMode];

export function ExpenseForm({
  form,
  options,
  vatPayer,
  chargesVat,
  inboxFile,
  header,
  submitLabel,
  withNextActions = false,
  onSubmit,
  isdoc,
  prefilling,
  onIsdoc,
  suggestedSupplier,
  onAddSupplier,
  supplierError,
}: {
  form: InertiaFormProps<ExpenseValues>;
  options: ExpenseFormProps;
  vatPayer: boolean;
  chargesVat: boolean;
  inboxFile?: InboxFile | null;
  header: ReactNode;
  submitLabel: string;
  withNextActions?: boolean;
  onSubmit: (next: ExpenseSubmitNext, otherAccount: boolean) => void;
  isdoc?: IsdocTotals | null;
  prefilling?: boolean;
  onIsdoc?: (fileId: number) => void;
  suggestedSupplier?: ExpensePrefill["suggested_supplier"];
  onAddSupplier?: () => void;
  supplierError?: string;
}) {
  const { t } = useTranslation("expenses");
  const { structuredFormat, supports } = useAccess();
  const { t: tc } = useTranslation();
  const { t: tt } = useTranslation("tags");
  const reference = usePaymentReference();
  const localCurrency = useLocalCurrency();
  const v = form.data;
  const errors = form.errors as Record<string, string>;
  const defaults = options.documentDefaults;
  const carPeriod = defaults.vat_car_period;
  const taxPoint = v.taxable_fulfillment_due || v.issued_on;
  const [initialNumber] = useState(v.number);
  const [editNumber, setEditNumber] = useState(v.number !== null);
  const [otherAccount, setOtherAccount] = useState(() => hasOtherAccount(v));
  const changedOptions = [
    otherAccount,
    v.payment_method !== PaymentMethod.Bank,
    !v.tax_deductible,
    v.income_tax_cost != null,
  ].filter(Boolean).length;
  const [more, setMore] = useRevealOnError(MORE_FIELDS, errors, changedOptions > 0);
  const [totalOnly, setTotalOnly] = useState(false);
  const loadedRates = useExchangeRate(form, localCurrency);

  const set = (patch: Partial<ExpenseValues>) => form.setData((prev) => ({ ...prev, ...patch }));
  const changeDate = (patch: Partial<ExpenseValues>) => {
    const after = { ...v, ...patch };
    set(
      supports(CountryFeature.MonthlyExchangeRates) &&
        v.currency !== localCurrency &&
        (after.taxable_fulfillment_due || after.issued_on) !== taxPoint
        ? { ...patch, exchange_rate: "" }
        : patch,
    );
  };

  const fieldError = (key: string) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;

  const series = options.numberSeries;
  const next = lookupValue(options.nextNumber);
  const hints = options.hints;

  useLookup(
    "nextNumber",
    v.number !== null
      ? null
      : { number_series_id: v.number_series_id ?? "", issued_on: v.issued_on },
  );
  useLookup("hints", { original_number: v.original_number?.trim() ?? "" });
  const { result, retry, current } = usePreview(
    useMemo(() => ({ ...expensePreviewQuery(v), ...(isdoc && { isdoc }) }), [v, isdoc]),
    options.preview,
  );
  const totals = result ?? emptyPreview(v);
  const reverseCharge = totals.transferred_tax_liability;
  const totalLine = v.lines[0];
  const totalLineVat = totalLine?.vat_rate ?? (chargesVat ? String(defaults.vat_rate) : "0");
  const submit = (then: ExpenseSubmitNext) => onSubmit(then, otherAccount);

  return (
    <DocumentEditor onSubmit={() => submit(ExpenseSubmitNext.Detail)}>
      {header}
      <section className={cn(inner, "py-6")}>
        <div className="grid gap-6 lg:grid-cols-2 lg:gap-10">
          <FieldGroup className="min-w-0 gap-4">
            <EditorHeading step={1}>{tc("editor.cost")}</EditorHeading>
            {isdoc && (
              <StructuredInvoiceComparison isdoc={isdoc} totals={totals} currency={v.currency} />
            )}
            <FormRow label={tt("label")} hint={v.tags.length > 1 ? tt("primaryHint") : undefined}>
              <TagPicker all={options.tags} value={v.tags} onChange={(tags) => set({ tags })} />
            </FormRow>
            {suggestedSupplier && !v.contact_id && (
              <Alert>
                <AlertDescription>
                  <span>{t("inbox.suggestedSupplier", { format: structuredFormat })}</span>
                  <strong>{suggestedSupplier.name}</strong>
                  <span>
                    {[
                      ...(suggestedSupplier.identities ?? []).map((identity) => identity.code),
                      suggestedSupplier.vat_no,
                      suggestedSupplier.street,
                      suggestedSupplier.city,
                      suggestedSupplier.zip,
                      suggestedSupplier.country,
                    ]
                      .filter(Boolean)
                      .join(" · ")}
                  </span>
                  <div>
                    <Button
                      type="button"
                      size="sm"
                      variant="outline"
                      disabled={prefilling || form.processing}
                      onClick={onAddSupplier}
                    >
                      {t("inbox.addSupplier")}
                    </Button>
                  </div>
                  {supplierError && <FieldError>{supplierError}</FieldError>}
                </AlertDescription>
              </Alert>
            )}
            <FormRow label={t("fields.supplier")} htmlFor="supplier">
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
            <FormRow label={t("fields.documentType")}>
              <Segmented
                aria-label={t("fields.documentType")}
                value={v.document_type as string}
                onChange={(documentType) =>
                  set({ document_type: documentType as ExpenseDocumentType })
                }
                options={expenseDocumentTypeOptions(options.documentTypes)}
              />
              {fieldError("document_type")}
            </FormRow>
            <FormRow label={tc("attachments.label")} htmlFor="attachments">
              <div className="flex w-full flex-col gap-2">
                {inboxFile && v.inbox_file_id === inboxFile.id && (
                  <span className="flex items-center gap-2 text-sm">
                    <PaperclipIcon className="size-4 text-muted-foreground" />
                    {inboxFile.name}
                    <Button
                      type="button"
                      variant="ghost"
                      size="icon-sm"
                      aria-label={tc("attachments.remove", { name: inboxFile.name })}
                      onClick={() => set({ inbox_file_id: null })}
                    >
                      <XIcon />
                    </Button>
                  </span>
                )}
                <AttachmentsField
                  id="attachments"
                  value={v.attachments}
                  url="/files"
                  onUploaded={({ uploadedFile }) => {
                    if (!uploadedFile) return;
                    form.setData((prev) => ({
                      ...prev,
                      attachments: [...prev.attachments, uploadedFile],
                    }));
                  }}
                  fileAction={(file) =>
                    file.structured &&
                    onIsdoc && (
                      <Button
                        type="button"
                        size="sm"
                        variant="outline"
                        disabled={prefilling}
                        onClick={() => onIsdoc(file.id)}
                      >
                        {t("inbox.prefill")}
                      </Button>
                    )
                  }
                  disabled={prefilling}
                  onRemove={(f) => set({ attachments: v.attachments.filter((x) => x.id !== f.id) })}
                />
              </div>
              {fieldError("attachment_ids")}
              {fieldError("inbox_file_id")}
            </FormRow>
            {series.length > 1 && initialNumber === null && (
              <FormRow label={t("fields.series")} htmlFor="series">
                <NativeSelect
                  id="series"
                  className="w-56"
                  value={v.number_series_id ?? series.find((x) => x.is_default)?.id ?? ""}
                  onChange={(e) => set({ number_series_id: Number(e.target.value) || null })}
                >
                  {series.map((x) => (
                    <NativeSelectOption key={x.id} value={x.id}>
                      {x.first} … ({x.format})
                    </NativeSelectOption>
                  ))}
                </NativeSelect>
                {fieldError("number_series_id")}
              </FormRow>
            )}
            <FormRow
              label={t("fields.number")}
              htmlFor="number"
              hint={
                hints?.previous_number
                  ? t("form.previousNumber", { number: hints.previous_number })
                  : undefined
              }
            >
              {editNumber ? (
                <Input
                  id="number"
                  className="w-44"
                  aria-invalid={!!errors.number}
                  value={v.number ?? next?.number ?? ""}
                  onChange={(e) => set({ number: e.target.value })}
                />
              ) : (
                <>
                  <span>{next?.number ?? "…"}</span>
                  <Button
                    type="button"
                    variant="link-muted"
                    size="inline"
                    onClick={() => setEditNumber(true)}
                  >
                    {tc("actions.change")}
                  </Button>
                </>
              )}
              {fieldError("number")}
            </FormRow>
            <FormRow label={t("fields.description")} htmlFor="description">
              <Input
                id="description"
                className="max-w-xl"
                aria-invalid={!!errors.description}
                value={v.description ?? ""}
                onChange={(e) => set({ description: e.target.value || null })}
              />
              {fieldError("description")}
            </FormRow>
            <FormRow
              label={t("fields.originalNumber")}
              htmlFor="orig"
              hint={
                hints?.same_original_number && v.original_number?.trim() ? (
                  <span role="status" className="text-warning">
                    {t("form.sameOriginalNumber", { number: hints.same_original_number })}
                  </span>
                ) : undefined
              }
            >
              <Input
                id="orig"
                className="w-44"
                aria-invalid={!!errors.original_number}
                value={v.original_number ?? ""}
                onChange={(e) => set({ original_number: e.target.value || null })}
              />
              {fieldError("original_number")}
            </FormRow>
          </FieldGroup>
          <FieldGroup className="min-w-0 gap-4">
            <EditorHeading step={2}>{tc("editor.timing")}</EditorHeading>

            <FormRow label={reference.label} htmlFor="payment_reference">
              <Input
                id="payment_reference"
                className="w-96 max-w-full"
                aria-invalid={!!errors.payment_reference}
                value={v.payment_reference ?? ""}
                onChange={(e) => set({ payment_reference: e.target.value || null })}
              />
              {fieldError("payment_reference")}
            </FormRow>
            <FormRow label={t("fields.issuedOn")} htmlFor="issued">
              <DateInput
                validate
                id="issued"
                className="w-44"
                value={v.issued_on}
                onChange={(e) => changeDate({ issued_on: e.target.value })}
              />
              {fieldError("issued_on")}
            </FormRow>
            <FormRow label={t("fields.receivedOn")} htmlFor="received" hint={t("hints.receivedOn")}>
              <DateInput
                validate
                id="received"
                className="w-44"
                value={v.received_on ?? ""}
                onChange={(e) => set({ received_on: e.target.value || null })}
              />
              {fieldError("received_on")}
            </FormRow>
            {vatPayer && (
              <FormRow label={t("fields.taxableFulfillment")} htmlFor="taxable">
                <DateInput
                  validate
                  id="taxable"
                  className="w-44"
                  value={v.taxable_fulfillment_due ?? ""}
                  onChange={(e) => changeDate({ taxable_fulfillment_due: e.target.value || null })}
                />
                {fieldError("taxable_fulfillment_due")}
              </FormRow>
            )}
            <FormRow label={t("fields.dueOn")} htmlFor="due">
              <DateInput
                validate
                id="due"
                className="w-44"
                value={v.due_on ?? ""}
                onChange={(e) => set({ due_on: e.target.value || null })}
              />
              {fieldError("due_on")}
            </FormRow>
            <FormRow
              label={t("fields.remindDueDate")}
              htmlFor="remind"
              hint={t("hints.remindDueDate")}
            >
              <Switch
                id="remind"
                checked={v.remind_due_date}
                onCheckedChange={(remind) => set({ remind_due_date: remind })}
              />
            </FormRow>
            <CurrencyRateField
              key={taxPoint}
              values={v}
              set={set}
              errors={errors}
              currencies={options.currencies}
              localCurrency={localCurrency}
              loadedRates={loadedRates}
            />
            {defaults.can_reverse_charge && (
              <FormRow label={tc("vat.reverseCharge")} htmlFor="reverseCharge">
                <Switch
                  id="reverseCharge"
                  checked={v.transferred_tax_liability}
                  onCheckedChange={(c) =>
                    set({
                      transferred_tax_liability: c,
                      vat_special_service: false,
                      eu_purchase: EUPurchase.Unclassified,
                    })
                  }
                />
                {reverseCharge && (
                  <span className="text-sm text-muted-foreground">
                    {tc("vat.reverseChargeReceived")}
                  </span>
                )}
              </FormRow>
            )}
            {supports(CountryFeature.VatReportingFields) && v.transferred_tax_liability && (
              <FormRow label={tc("vat.specialService")} htmlFor="vat-special-service">
                <Switch
                  id="vat-special-service"
                  checked={!!v.vat_special_service}
                  onCheckedChange={(checked) => set({ vat_special_service: checked })}
                />
                {fieldError("vat_special_service")}
              </FormRow>
            )}
            <ExpenseVatFields
              values={v}
              set={set}
              errors={errors}
              showDeduction={
                defaults.charges_vat &&
                (!supports(CountryFeature.AccountingReports) || defaults.vat_payer)
              }
              showCoefficient
              carPeriod={
                carPeriod &&
                (v.vat_car_limit || (taxPoint >= carPeriod.from && taxPoint <= carPeriod.to))
                  ? carPeriod
                  : undefined
              }
            />
            <FormRow label={t("fields.privateNote")} htmlFor="note">
              <Textarea
                id="note"
                className="max-w-xl"
                value={v.private_note ?? ""}
                onChange={(e) => set({ private_note: e.target.value || null })}
              />
              {fieldError("private_note")}
            </FormRow>
            <MoreOptionsButton open={more} onToggle={() => setMore((m) => !m)}>
              {t("form.moreOptions")}
              {changedOptions > 0 && (
                <Badge variant="secondary" className="ml-1">
                  {changedOptions}
                </Badge>
              )}
            </MoreOptionsButton>
          </FieldGroup>
        </div>
      </section>
      {more && (
        <section className={cn(inner, "border-t bg-surface py-8")}>
          <FieldGroup className="mx-auto max-w-3xl gap-4">
            <FormRow
              label={t("fields.otherBankAccount")}
              htmlFor="otherAccount"
              hint={t("hints.otherBankAccount")}
            >
              <Switch id="otherAccount" checked={otherAccount} onCheckedChange={setOtherAccount} />
            </FormRow>
            {otherAccount && (
              <>
                <SupplierAccountFields values={v} set={set} errors={errors} />
              </>
            )}
            <ExpensePaymentMethodFields
              values={v}
              set={set}
              errors={errors}
              methods={options.paymentMethods}
            />
            <FormRow
              label={t("fields.taxDeductible")}
              htmlFor="deductible"
              hint={t("hints.taxDeductible")}
            >
              <Switch
                id="deductible"
                checked={v.tax_deductible}
                onCheckedChange={(deductible) =>
                  set({
                    tax_deductible: deductible,
                    income_tax_cost: deductible ? v.income_tax_cost : null,
                  })
                }
              />
            </FormRow>
            {supports(CountryFeature.IncomeTax) && v.tax_deductible && !v.vat_car_limit && (
              <FormRow
                label={t("fields.incomeTaxCost")}
                htmlFor="income-tax-cost"
                hint={t("hints.incomeTaxCost")}
              >
                <div className="flex flex-col gap-1">
                  <Input
                    id="income-tax-cost"
                    inputMode="decimal"
                    pattern="-?[0-9]+([.,][0-9]{1,2})?"
                    value={v.income_tax_cost ?? ""}
                    onChange={(event) => set({ income_tax_cost: event.target.value || null })}
                  />
                  {errors.income_tax_cost && <FieldError>{errors.income_tax_cost}</FieldError>}
                </div>
              </FormRow>
            )}
          </FieldGroup>
        </section>
      )}
      <Separator />
      <section className={cn(inner, "py-6")}>
        <div className="mb-4">
          <EditorHeading step={3}>{tc("editor.items")}</EditorHeading>
        </div>
        <div className="mb-4 flex flex-wrap items-center justify-between gap-3">
          <Segmented
            aria-label={t("form.entry")}
            size="sm"
            value={totalOnly ? EntryMode.Total : EntryMode.Lines}
            onChange={(mode) => {
              const only = mode === EntryMode.Total;
              setTotalOnly(only);
              if (only) {
                set({
                  vat_price_mode: VatPriceMode.FromTotalWithVat,
                  lines: [
                    {
                      name: totalLine?.name || v.description || "",
                      quantity: "1",
                      unit_name: "",
                      unit_price: totals.total,
                      vat_rate: totalLineVat,
                    },
                  ],
                });
              }
            }}
            options={[
              { value: EntryMode.Lines, label: t("form.entryLines") },
              {
                value: EntryMode.Total,
                label: t("form.entryTotal"),
                disabled: !totalOnly && !current,
              },
            ]}
          />
          {chargesVat && !reverseCharge && !totalOnly && (
            <VatPriceModeSwitch
              value={v.vat_price_mode}
              modes={options.vatPriceModes}
              onChange={(mode) => set({ vat_price_mode: mode })}
            />
          )}
        </div>
        {totalOnly ? (
          <FieldGroup className="mx-auto max-w-3xl gap-4">
            <FormRow label={t("form.totalAmount")} htmlFor="totalAmount">
              <AmountInput
                id="totalAmount"
                className="w-44"
                value={totalLine?.unit_price ?? "0"}
                onChange={(unit_price) =>
                  set({
                    lines: [
                      {
                        name: totalLine?.name ?? "",
                        quantity: "1",
                        unit_name: "",
                        vat_rate: totalLineVat,
                        unit_price,
                      },
                    ],
                  })
                }
              />
              <span className="text-sm text-muted-foreground">{v.currency}</span>
            </FormRow>
            {chargesVat && (
              <FormRow label={tc("vat.rate")} htmlFor="totalVat">
                <VatRateSelect
                  id="totalVat"
                  className="w-28"
                  value={totalLineVat}
                  rates={options.vatRates}
                  onChange={(vat_rate) =>
                    set({
                      lines: [
                        {
                          name: totalLine?.name ?? "",
                          quantity: "1",
                          unit_name: "",
                          unit_price: totalLine?.unit_price ?? "0",
                          vat_rate,
                        },
                      ],
                    })
                  }
                />
              </FormRow>
            )}
          </FieldGroup>
        ) : (
          <LinesEditor
            vatCode={
              supports(CountryFeature.VatReportingFields) &&
              reverseCharge &&
              v.currency === localCurrency &&
              options.contacts.find((c) => c.id === v.contact_id)?.country === "CZ"
            }
            form={form}
            vatPayer={chargesVat}
            defaults={{ unit_name: defaults.unit_name, vat_rate: String(defaults.vat_rate) }}
            vatRates={options.vatRates}
            amounts={totals.line_amounts}
            currency={v.currency}
            inventory
          />
        )}
        {!totalOnly &&
          v.lines.map(
            (line, index) =>
              line.inventory_item_id && (
                <FormRow
                  key={index}
                  label={t("form.acquisitionCost", { name: line.name, currency: localCurrency })}
                  htmlFor={`acquisition-cost-${index}`}
                >
                  <Input
                    id={`acquisition-cost-${index}`}
                    className="w-40 text-right"
                    inputMode="decimal"
                    value={line.acquisition_cost ?? ""}
                    onChange={(event) =>
                      set({
                        lines: v.lines.map((l, i) =>
                          i === index
                            ? { ...l, acquisition_cost: event.target.value || undefined }
                            : l,
                        ),
                      })
                    }
                  />
                </FormRow>
              ),
          )}
        <ExpenseRounding
          checked={v.round_total}
          onChange={(round_total) => set({ round_total })}
          amount={totals?.rounding}
          currency={v.currency}
        />
      </section>
      <TotalBar retry={retry} total={totals.total} currency={v.currency}>
        {chargesVat && totals.vat_rows.length > 0 && (
          <VatSummary
            rows={totals.vat_rows}
            currency={v.currency}
            className="mb-2 w-full max-w-md"
          />
        )}
        {reverseCharge && <div className="text-sm font-medium">{tc("vat.reverseChargeLong")}</div>}
      </TotalBar>
      <EditorActions>
        <UnshownErrors errors={errors} shown={(key) => SHOWN_FIELDS.has(key)} />
        <div className="flex justify-end">
          <ButtonGroup shape="submit">
            <Button
              type="submit"
              variant="secondary"
              size="lg"
              disabled={form.processing || prefilling}
            >
              {form.processing && <Spinner data-icon="inline-start" />}
              {submitLabel}
            </Button>
            {withNextActions && (
              <DropdownMenu>
                <DropdownMenuTrigger
                  render={
                    <Button
                      type="button"
                      variant="secondary"
                      size="lg"
                      aria-label={t("form.moreActions")}
                      disabled={form.processing || prefilling}
                    />
                  }
                >
                  <EllipsisIcon />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuGroup>
                    <DropdownMenuItem onClick={() => submit(ExpenseSubmitNext.Another)}>
                      {t("form.addAnother")}
                    </DropdownMenuItem>
                    <DropdownMenuItem onClick={() => submit(ExpenseSubmitNext.Payment)}>
                      {t("form.addAndPay")}
                    </DropdownMenuItem>
                  </DropdownMenuGroup>
                </DropdownMenuContent>
              </DropdownMenu>
            )}
          </ButtonGroup>
        </div>
      </EditorActions>
    </DocumentEditor>
  );
}
