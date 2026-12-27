import { CountryFeature, Fiscalization } from "@/types/shared";
import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { usePreview } from "@/features/documents/lib/preview";
import { PaymentMethods } from "@/features/payments/components/payment-methods";
import { ContactType } from "@/types/contacts";
import { useMemo, useState } from "react";
import type { ReactNode } from "react";
import type { InertiaFormProps } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { VatPriceModeSwitch } from "@/components/common/vat-price-mode";
import { VatSummary } from "@/components/common/vat-summary";
import {
  EditorHeading,
  DocumentEditor,
  EditorActions,
  MoreOptionsButton,
  UnshownErrors,
} from "@/components/common/document-form";
import { EetSwitch } from "@/features/fiscalization/eet/components/eet-switch";
import { SupplyCode, MissingVatId } from "@/features/vat-reporting/components/supply-code";
import { supplyNoteText } from "@/features/vat-reporting/lib/supply-note";
import { SupplyNote } from "@/types/vat";
import { AttachmentsField } from "@/features/files/components/attachments-field";
import { LinesEditor } from "@/features/invoices/components/lines-editor";
import { TaxNumberDueIssue } from "@/features/settings/components/tax-number-due";
import { TagPicker } from "@/features/tags/components/tag-picker";
import { Segmented } from "@/components/common/segmented";
import { SubjectCombobox } from "@/features/subjects/components/subject-combobox";
import { CorrectionSummaryTable } from "@/features/invoices/components/correction-summary";
import { lookupValue, useLookup } from "@/lib/lookups";
import { useLocalCurrency, useAccess } from "@/features/navigation/lib/shell-props";
import { inner } from "@/components/layout/page";
import { TotalBar } from "@/features/documents/components/total-bar";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { CurrencyOptions } from "@/components/common/currency-options";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { Textarea } from "@/components/ui/textarea";
import { date, decimalInput, money } from "@/lib/format";
import { dueOptions, languageOptions } from "@/lib/labels";
import { identityText, registrationIdentity, useIdentityTypes } from "@/lib/identities";
import { decimalString, isZero } from "@/lib/amount";
import { emptyRate, useExchangeRate, useRevealOnError } from "@/lib/document-form";
import { DateInput } from "@/components/common/date-input";
import { Label } from "@/components/ui/label";
import { cn } from "cn";
import type { DocumentLanguage } from "@/types/documents";
import type {
  ContactOption,
  InvoiceFormProps,
  InvoicePreview,
  InvoiceValues,
} from "@/types/invoices";
import {
  advanceLabel,
  invoicePreviewQuery,
  useFollowupIssuesDocument,
} from "@/features/invoices/lib/invoice-values";
import { DocumentType, VATTurnoverClass } from "@/types/invoices";
import { NumberSeriesType, PaymentMethod, VatTreatment } from "@/types/documents";
import { SelectChoice } from "@/lib/select-choice";

const MORE_FIELDS = [
  "language",
  "bank_account_id",
  "hide_bank_account",
  "iban_visibility",
  "order_number",
  "payment_reference",
  "transferred_tax_liability",
  "reverse_charge_code",
  "vat_turnover_class",
  "vat_turnover_amount",
  "vat_domestic_rc",
  "vat_supply_count",
  "vat_adjustment_notified_on",
  "round_total",
  "show_already_paid_note",
  "fiscalization",
  "eet_transaction_at",
  "footer_note",
  "attachment_ids",
];
const SHOWN_FIELDS = new Set([
  ...MORE_FIELDS,
  "contact_id",
  "number_series_id",
  "number",
  "proforma_followup",
  "note",
  "tax_document_ids",
  "issued_on",
  "taxable_fulfillment_due",
  "payment_method",
  "custom_payment_method",
  "due",
  "due_on",
  "currency",
  "exchange_rate",
]);

export function InvoiceForm<T extends InvoiceValues>({
  form,
  options,
  vatPayer,
  template = false,
  recorded = false,
  headerFields = [],
  header,
  children,
}: {
  form: InertiaFormProps<T>;
  options: InvoiceFormProps;
  vatPayer: boolean;
  template?: boolean;
  recorded?: boolean;
  headerFields?: readonly string[];
  header?: ReactNode;
  children: ReactNode;
}) {
  const { t } = useTranslation("invoices");
  const { t: tc } = useTranslation();
  const { t: tt } = useTranslation("tags");
  const localCurrency = useLocalCurrency();
  const reference = usePaymentReference();
  const { supports } = useAccess();
  const issuesDocument = useFollowupIssuesDocument();
  const buyerReference = supports(CountryFeature.BuyerReference);
  const v = form.data;
  const errors = form.errors as Record<string, string>;
  const [more, setMore] = useRevealOnError(
    buyerReference ? MORE_FIELDS.filter((f) => f !== "order_number") : MORE_FIELDS,
    errors,
  );
  const [editNumber, setEditNumber] = useState(v.number !== null);
  const [editVs, setEditVs] = useState(v.payment_reference !== null);
  const [customDue, setCustomDue] = useState(v.due_on !== null);
  const loadedRates = useExchangeRate(form, localCurrency);
  const defaults = options.documentDefaults;
  const contact = options.contacts.find((c) => c.id === v.contact_id);
  const registration = registrationIdentity(
    useIdentityTypes(),
    contact?.identities,
    contact?.country,
  );

  const set = (patch: Partial<InvoiceValues>) => form.setData((prev) => ({ ...prev, ...patch }));

  const changeDate = (patch: Partial<InvoiceValues>) => {
    const after = { ...v, ...patch };
    const beforeDay = v.taxable_fulfillment_due || v.issued_on;
    const afterDay = after.taxable_fulfillment_due || after.issued_on;
    set(
      (supports(CountryFeature.DailyExchangeRates) ||
        supports(CountryFeature.MonthlyExchangeRates)) &&
        v.currency !== localCurrency &&
        beforeDay !== afterDay
        ? { ...patch, exchange_rate: "" }
        : patch,
    );
  };
  const changeCurrency = (currency: string, patch: Partial<InvoiceValues> = {}) => {
    set({ ...patch, currency, ...(currency !== v.currency ? { exchange_rate: "" } : {}) });
  };
  const pickContact = (c: ContactOption | null) => {
    if (!c) return set({ contact_id: null, tax_document_ids: [] });
    const patch: Partial<InvoiceValues> = {
      contact_id: c.id,
      ...(c.id !== v.contact_id ? { tax_document_ids: [] } : {}),
      ...(c.due != null ? { due: c.due } : {}),
      ...(c.language ? { language: c.language } : {}),
    };
    if (c.currency) changeCurrency(c.currency, patch);
    else set(patch);
  };
  const fieldError = (key: string) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;

  const seriesType =
    v.document_type === DocumentType.Proforma
      ? NumberSeriesType.Proforma
      : NumberSeriesType.Invoice;
  const series = options.numberSeries.filter((x) => x.type === seriesType);
  const next = lookupValue(options.nextNumber);

  useLookup(
    "nextNumber",
    template || v.number !== null
      ? null
      : {
          document_type: v.document_type,
          number_series_id: v.number_series_id ?? "",
          issued_on: v.issued_on,
        },
  );
  const { result, retry } = usePreview(
    useMemo(() => invoicePreviewQuery(v), [v]),
    options.preview,
  );
  useLookup(
    "unsettledTaxDocuments",
    v.settlement && v.contact_id ? { contact_id: v.contact_id } : null,
  );

  const totals = result ?? EMPTY_PREVIEW;
  const showTotals = !template || !!result || !!retry;
  const dueOn = customDue && v.due_on ? v.due_on : totals.due_on;
  const reverseCharge = totals.transferred_tax_liability;
  const supplyNote = supplyNoteText[totals.supply_note];
  const taxDocuments =
    options.unsettledTaxDocuments?.filter((d) => d.contact_id === v.contact_id) ?? [];

  const orderRow = (
    <FormRow
      label={buyerReference ? t("form.buyerReference") : t("form.orderNumber")}
      hint={buyerReference ? t("form.buyerReferenceHint") : undefined}
      htmlFor="order"
    >
      <Input
        id="order"
        className="w-44"
        aria-invalid={!!errors.order_number}
        value={v.order_number ?? ""}
        onChange={(e) => set({ order_number: e.target.value || null })}
      />
      {fieldError("order_number")}
    </FormRow>
  );
  return (
    <DocumentEditor>
      {header}
      <section className={cn(inner, "py-6")}>
        <div className="grid gap-6 lg:grid-cols-2 lg:gap-10">
          <FieldGroup className="min-w-0 gap-4">
            <EditorHeading step={1}>{tc("editor.document")}</EditorHeading>
            <FormRow label={t("form.client")} htmlFor="subject">
              <div className="flex flex-wrap items-center gap-x-4 gap-y-1">
                <div className="min-w-64 flex-1">
                  <SubjectCombobox
                    id="subject"
                    contacts={options.contacts}
                    search={{ limited: options.contactsLimited, kind: ContactType.Customer }}
                    value={v.contact_id}
                    invalid={!!errors.contact_id}
                    onChange={pickContact}
                  />
                </div>
              </div>
              {fieldError("contact_id")}
            </FormRow>
            {contact && (contact.street || registration) && (
              <FormRow label="">
                <span className="text-sm text-muted-foreground">
                  {[contact.street, [contact.zip, contact.city].filter(Boolean).join(" ")]
                    .filter(Boolean)
                    .join(", ")}
                  {registration && ` · ${identityText(registration)}`}
                </span>
              </FormRow>
            )}

            {!template && series.length > 1 && (
              <FormRow label={t("form.series")} htmlFor="series">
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

            {!template && (
              <FormRow
                label={
                  v.document_type === DocumentType.Proforma
                    ? t("form.proformaNumber")
                    : t("form.invoiceNumber")
                }
                htmlFor="number"
              >
                {editNumber ? (
                  <Input
                    id="number"
                    className="max-w-40"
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
            )}

            {!template && v.document_type === DocumentType.Proforma && (
              <FormRow label={t("form.proformaFollowup")} hint={t("form.proformaFollowupHint")}>
                <Segmented
                  aria-label={t("form.proformaFollowup")}
                  value={v.proforma_followup}
                  onChange={(proforma_followup) => set({ proforma_followup })}
                  options={options.proformaFollowups.map((value) => ({
                    value,
                    label: t(`followup.${value}`),
                  }))}
                />
                {issuesDocument(v.proforma_followup, true) && (
                  <TaxNumberDueIssue className="max-w-xl" />
                )}
                {fieldError("proforma_followup")}
              </FormRow>
            )}

            {v.document_type === DocumentType.Correction && (
              <FormRow label={t("form.correctionReason")} htmlFor="reason" required>
                <Textarea
                  id="reason"
                  className="max-w-xl"
                  aria-invalid={!!errors.note}
                  value={v.note ?? ""}
                  onChange={(e) => set({ note: e.target.value || null })}
                />
                {fieldError("note")}
              </FormRow>
            )}

            {v.settlement && (
              <FormRow label={t("form.taxDocuments")}>
                {!v.contact_id ? (
                  <span className="text-sm text-muted-foreground">{t("form.pickClientFirst")}</span>
                ) : taxDocuments.length === 0 ? (
                  <span className="text-sm text-muted-foreground">{t("form.noTaxDocuments")}</span>
                ) : (
                  <ul className="flex flex-col gap-2">
                    {taxDocuments.map((d) => (
                      <li key={d.id} className="flex items-center gap-2 text-sm">
                        <Checkbox
                          id={`taxdoc-${d.id}`}
                          checked={v.tax_document_ids.includes(d.id)}
                          onCheckedChange={(c) =>
                            set({
                              tax_document_ids: c
                                ? [...v.tax_document_ids, d.id]
                                : v.tax_document_ids.filter((x) => x !== d.id),
                            })
                          }
                        />
                        <Label htmlFor={`taxdoc-${d.id}`}>
                          {d.number} – {money(d.total, d.currency)} – {date(d.issued_on)}
                        </Label>
                      </li>
                    ))}
                  </ul>
                )}
                {fieldError("tax_document_ids")}
              </FormRow>
            )}

            {!template && (
              <>
                <FormRow label={t("form.issuedOn")} htmlFor="issuedOn">
                  <DateInput
                    validate
                    id="issuedOn"
                    className="w-44"
                    value={v.issued_on}
                    onChange={(e) =>
                      changeDate({
                        issued_on: e.target.value,
                        ...(v.taxable_fulfillment_due === v.issued_on
                          ? { taxable_fulfillment_due: e.target.value }
                          : {}),
                      })
                    }
                  />
                  {fieldError("issued_on")}
                </FormRow>
                {vatPayer && (
                  <FormRow label={t("form.taxableFulfillment")} htmlFor="taxable">
                    <DateInput
                      validate
                      id="taxable"
                      className="w-44"
                      value={v.taxable_fulfillment_due ?? ""}
                      onChange={(e) =>
                        changeDate({ taxable_fulfillment_due: e.target.value || null })
                      }
                    />
                    {fieldError("taxable_fulfillment_due")}
                  </FormRow>
                )}
              </>
            )}

            {!template && (
              <div role="group" aria-label={tt("label")} className="flex flex-col gap-1">
                <TagPicker all={options.tags} value={v.tags} onChange={(tags) => set({ tags })} />
                {v.tags.length > 1 && (
                  <p className="text-sm text-muted-foreground">{tt("primaryHint")}</p>
                )}
              </div>
            )}
          </FieldGroup>
          <FieldGroup className="min-w-0 gap-4">
            <EditorHeading step={2}>{tc("editor.payment")}</EditorHeading>
            <div className="flex flex-col gap-2">
              <PaymentMethods
                label={t("form.paymentMethod")}
                value={v.payment_method}
                methods={options.paymentMethods}
                onChange={(payment_method) => set({ payment_method })}
              />
              {fieldError("payment_method")}
            </div>
            {v.payment_method === PaymentMethod.Custom && (
              <FormRow label={t("form.customPaymentMethod")} htmlFor="customPayment">
                <Input
                  id="customPayment"
                  className="max-w-sm"
                  aria-invalid={!!errors.custom_payment_method}
                  value={v.custom_payment_method ?? ""}
                  onChange={(e) => set({ custom_payment_method: e.target.value })}
                />
                {fieldError("custom_payment_method")}
              </FormRow>
            )}

            <FormRow label={t("form.dueDate")} htmlFor="due">
              <NativeSelect
                id="due"
                className="w-44"
                value={customDue ? SelectChoice.Custom : String(v.due)}
                onChange={(e) => {
                  if (e.target.value === SelectChoice.Custom) {
                    setCustomDue(true);
                    set({ due_on: dueOn });
                  } else {
                    setCustomDue(false);
                    set({ due: Number(e.target.value), due_on: null });
                  }
                }}
              >
                {dueOptions().map((o) => (
                  <NativeSelectOption key={o.value} value={o.value}>
                    {o.label}
                  </NativeSelectOption>
                ))}
                {!dueOptions().some((o) => Number(o.value) === v.due) && (
                  <NativeSelectOption value={String(v.due)}>
                    {tc("count.days", { count: v.due })}
                  </NativeSelectOption>
                )}
                {!template && (
                  <NativeSelectOption value={SelectChoice.Custom}>
                    {tc("due.custom")}
                  </NativeSelectOption>
                )}
              </NativeSelect>
              {customDue ? (
                <DateInput
                  validate
                  aria-label={t("form.dueDateLabel")}
                  className="w-44"
                  value={v.due_on ?? dueOn}
                  onChange={(e) => set({ due_on: e.target.value })}
                />
              ) : (
                !template && (
                  <span className="text-xs text-muted-foreground">
                    {t("form.dueResolves", { date: date(dueOn) })}
                  </span>
                )
              )}
              {fieldError("due")}
              {fieldError("due_on")}
            </FormRow>

            <FormRow label={t("form.currency")} htmlFor="currency">
              <NativeSelect
                id="currency"
                className="w-28"
                value={v.currency}
                onChange={(e) => changeCurrency(e.target.value)}
              >
                <CurrencyOptions currencies={options.currencies} />
              </NativeSelect>
              {v.currency !== localCurrency && (
                <>
                  <span className="text-sm text-muted-foreground">{t("form.exchangeRate")}</span>
                  <Input
                    aria-label={t("form.exchangeRate")}
                    aria-invalid={!!errors.exchange_rate}
                    inputMode="decimal"
                    className="w-28 text-right"
                    key={`${v.currency}-${loadedRates}-${v.taxable_fulfillment_due || v.issued_on}`}
                    defaultValue={!emptyRate(v.exchange_rate) ? decimalInput(v.exchange_rate) : ""}
                    onChange={(e) => set({ exchange_rate: decimalString(e.target.value, "") })}
                  />
                  <span className="text-sm text-muted-foreground">
                    {t("form.exchangeRateUnit", { localCurrency, currency: v.currency })}
                  </span>
                </>
              )}
              {fieldError("currency")}
              {fieldError("exchange_rate")}
            </FormRow>
            {buyerReference && orderRow}
            <MoreOptionsButton open={more} onToggle={() => setMore((m) => !m)}>
              {t("form.moreOptions")}
            </MoreOptionsButton>
          </FieldGroup>
        </div>
      </section>

      <div hidden={!more}>
        <section className={cn(inner, "border-t bg-surface py-8")}>
          <FieldGroup className="mx-auto max-w-3xl gap-4">
            <FormRow label={t("form.language")} htmlFor="language">
              <NativeSelect
                id="language"
                className="w-44"
                value={v.language}
                onChange={(e) => set({ language: e.target.value as DocumentLanguage })}
              >
                {languageOptions(options.languages).map((l) => (
                  <NativeSelectOption key={l.value} value={l.value}>
                    {l.label}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
              {fieldError("language")}
            </FormRow>
            <FormRow label={t("form.bankAccount")} htmlFor="bank">
              <NativeSelect
                id="bank"
                className="w-full max-w-sm"
                value={v.bank_account_id ?? ""}
                onChange={(e) =>
                  set({ bank_account_id: e.target.value ? Number(e.target.value) : null })
                }
              >
                <NativeSelectOption value="">{t("form.defaultBankAccount")}</NativeSelectOption>
                {options.bankAccounts.map((a) => (
                  <NativeSelectOption key={a.id} value={a.id}>
                    {a.name} ({a.currency}){(a.number ?? a.iban) && `: ${a.number ?? a.iban}`}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
              {fieldError("bank_account_id")}
            </FormRow>
            <FormRow label={t("form.hideBankDetails")} htmlFor="hideBank">
              <Checkbox
                id="hideBank"
                checked={v.hide_bank_account}
                onCheckedChange={(c) => set({ hide_bank_account: !!c })}
              />
            </FormRow>
            <FormRow label={t("form.showIban")}>
              <Segmented
                value={v.iban_visibility}
                onChange={(iban_visibility) => set({ iban_visibility })}
                options={options.ibanVisibilities.map((value) => ({
                  value,
                  label: t(`form.iban.${value}`),
                }))}
              />
            </FormRow>
            {!buyerReference && orderRow}
            {!template && (
              <FormRow label={reference.label} htmlFor="payment_reference">
                {editVs || !reference.automatic ? (
                  <Input
                    id="payment_reference"
                    className="w-96 max-w-full"
                    aria-invalid={!!errors.payment_reference}
                    value={
                      v.payment_reference ??
                      (reference.automatic ? next?.payment_reference : null) ??
                      ""
                    }
                    onChange={(e) => set({ payment_reference: e.target.value || null })}
                  />
                ) : (
                  <>
                    <span>{v.payment_reference ?? next?.payment_reference ?? "…"}</span>
                    <Button
                      type="button"
                      variant="link-muted"
                      size="inline"
                      onClick={() => setEditVs(true)}
                    >
                      {tc("actions.change")}
                    </Button>
                  </>
                )}
                {fieldError("payment_reference")}
              </FormRow>
            )}
            {!template &&
              !vatPayer &&
              supports(CountryFeature.TurnoverExclusion) &&
              !supports(CountryFeature.VatThreshold) &&
              (v.document_type === DocumentType.Invoice ||
                v.document_type === DocumentType.Correction) && (
                <FormRow
                  label={t("form.excludeSmallBusinessTurnover")}
                  htmlFor="exclude-small-business-turnover"
                >
                  <Switch
                    id="exclude-small-business-turnover"
                    checked={v.vat_turnover_class === VATTurnoverClass.Excluded}
                    onCheckedChange={(exclude) =>
                      set({ vat_turnover_class: exclude ? VATTurnoverClass.Excluded : null })
                    }
                  />
                  {fieldError("vat_turnover_class")}
                </FormRow>
              )}
            {!template &&
              supports(CountryFeature.VatThreshold) &&
              (v.document_type === DocumentType.Invoice ||
                v.document_type === DocumentType.Correction) && (
                <>
                  {" "}
                  <FormRow label={t("form.turnoverClass")} htmlFor="vat_turnover_class">
                    <NativeSelect
                      id="vat_turnover_class"
                      value={v.vat_turnover_class ?? ""}
                      onChange={(e) =>
                        set({
                          vat_turnover_class: (e.target.value || null) as VATTurnoverClass | null,
                          vat_turnover_amount: null,
                        })
                      }
                    >
                      <NativeSelectOption value="">{t("form.turnoverPending")}</NativeSelectOption>
                      <NativeSelectOption value={VATTurnoverClass.Included}>
                        {t("form.turnoverIncluded")}
                      </NativeSelectOption>
                      <NativeSelectOption value={VATTurnoverClass.Excluded}>
                        {t("form.turnoverExcluded")}
                      </NativeSelectOption>
                      <NativeSelectOption value={VATTurnoverClass.Outside}>
                        {t("form.turnoverOutside")}
                      </NativeSelectOption>
                    </NativeSelect>
                    {fieldError("vat_turnover_class")}
                  </FormRow>
                  {v.vat_turnover_class === VATTurnoverClass.Included && (
                    <FormRow label={t("form.turnoverAmount")} htmlFor="vat_turnover_amount">
                      <Input
                        id="vat_turnover_amount"
                        className="w-44"
                        inputMode="decimal"
                        pattern="-?[0-9]+([.,][0-9]{1,2})?"
                        value={v.vat_turnover_amount ?? ""}
                        onChange={(e) =>
                          set({ vat_turnover_amount: e.target.value.replace(",", ".") || null })
                        }
                        aria-invalid={!!errors.vat_turnover_amount}
                      />
                      {fieldError("vat_turnover_amount")}
                    </FormRow>
                  )}
                </>
              )}
            {defaults.can_reverse_charge && (
              <FormRow label={tc("vat.reverseCharge")} htmlFor="reverseCharge">
                <Switch
                  id="reverseCharge"
                  checked={v.transferred_tax_liability}
                  onCheckedChange={(c) =>
                    set({
                      transferred_tax_liability: c,
                      vat_domestic_rc: false,
                      vat_supply_count: null,
                    })
                  }
                />
                {supplyNote && (
                  <span className="text-sm text-muted-foreground">{tc(supplyNote.detail)}</span>
                )}
              </FormRow>
            )}
            {!template &&
              supports(CountryFeature.VatReportingFields) &&
              v.transferred_tax_liability && (
                <FormRow label={tc("vat.domesticRC")} htmlFor="vat-domestic-rc">
                  <Switch
                    id="vat-domestic-rc"
                    checked={!!v.vat_domestic_rc}
                    onCheckedChange={(c) => set({ vat_domestic_rc: c, vat_supply_count: null })}
                  />
                  {fieldError("vat_domestic_rc")}
                </FormRow>
              )}
            {!template &&
              supports(CountryFeature.VatReportingFields) &&
              !v.vat_domestic_rc &&
              (v.transferred_tax_liability ||
                v.lines.some((l) => l.vat_treatment === VatTreatment.IntraCommunity)) && (
                <FormRow label={tc("vat.supplyCount")} htmlFor="vat-supply-count">
                  <Input
                    type="number"
                    min={1}
                    max={999999}
                    step={1}
                    placeholder="1"
                    id="vat-supply-count"
                    className="w-28"
                    value={v.vat_supply_count ?? ""}
                    onChange={(e) =>
                      set({
                        vat_supply_count: e.target.value === "" ? null : e.target.valueAsNumber,
                      })
                    }
                  />
                  {fieldError("vat_supply_count")}
                </FormRow>
              )}
            {!template &&
              supports(CountryFeature.VatReportingFields) &&
              v.document_type === DocumentType.Correction &&
              (v.vat_adjustment_notified_on ||
                (!v.vat_domestic_rc &&
                  (v.transferred_tax_liability
                    ? v.reverse_charge_code === "0"
                    : v.lines.some((l) => l.vat_treatment === VatTreatment.IntraCommunity)))) && (
                <FormRow label={tc("vat.adjustmentNotifiedOn")} htmlFor="vat-adjustment-notified">
                  <DateInput
                    validate
                    id="vat-adjustment-notified"
                    className="w-44"
                    value={v.vat_adjustment_notified_on ?? ""}
                    onChange={(e) => set({ vat_adjustment_notified_on: e.target.value || null })}
                  />
                  {fieldError("vat_adjustment_notified_on")}
                </FormRow>
              )}
            {supports(CountryFeature.VatReportingFields) && v.transferred_tax_liability && (
              <SupplyCode
                value={v.reverse_charge_code}
                error={errors.reverse_charge_code}
                onChange={(reverse_charge_code) => set({ reverse_charge_code })}
              />
            )}
            {supports(CountryFeature.VatReportingFields) &&
              reverseCharge &&
              contact &&
              !contact.vat_no && <MissingVatId />}
            <FormRow toggle label={t("form.roundTotal")} htmlFor="round">
              <Switch
                id="round"
                checked={v.round_total}
                onCheckedChange={(c) => set({ round_total: c })}
              />
            </FormRow>
            {supports({ fiscalization: Fiscalization.Eet }) &&
              defaults.fiscalization &&
              v.document_type !== DocumentType.Proforma && (
                <>
                  {" "}
                  <EetSwitch
                    checked={v.fiscalization}
                    onChange={(fiscalization) => set({ fiscalization, eet_transaction_at: "" })}
                  />
                  {!template && !recorded && v.fiscalization && (
                    <FormRow label={t("form.transactionAt")} htmlFor="eet_transaction_at">
                      <Input
                        id="eet_transaction_at"
                        placeholder="2027-01-15T10:30:00+01:00"
                        value={v.eet_transaction_at ?? ""}
                        onChange={(e) => set({ eet_transaction_at: e.target.value })}
                        aria-invalid={!!errors.eet_transaction_at}
                      />
                      {fieldError("eet_transaction_at")}
                    </FormRow>
                  )}
                </>
              )}
            <FormRow toggle label={t("form.alreadyPaidNote")} htmlFor="paidNote">
              <Switch
                id="paidNote"
                checked={v.show_already_paid_note}
                onCheckedChange={(c) => set({ show_already_paid_note: c })}
              />
            </FormRow>
            {!template && (
              <FormRow label={tc("attachments.forClient")} htmlFor="attachments">
                <AttachmentsField
                  id="attachments"
                  value={v.attachments}
                  url="/files"
                  onUploaded={({ uploadedFile: uploaded }) =>
                    uploaded &&
                    form.setData((prev) => ({
                      ...prev,
                      attachments: [...prev.attachments, uploaded],
                    }))
                  }
                  onRemove={(f) => set({ attachments: v.attachments.filter((x) => x.id !== f.id) })}
                />
                {fieldError("attachment_ids")}
              </FormRow>
            )}
            {v.document_type !== DocumentType.Correction && (
              <FormRow label={t("form.introNote")} htmlFor="note">
                <Textarea
                  id="note"
                  className="max-w-xl"
                  value={v.note ?? ""}
                  onChange={(e) => set({ note: e.target.value || null })}
                />
              </FormRow>
            )}
            <FormRow label={t("form.footer")} htmlFor="footer" hint={t("form.footerHint")}>
              <Textarea
                id="footer"
                className="max-w-xl"
                value={v.footer_note ?? ""}
                onChange={(e) => set({ footer_note: e.target.value || null })}
              />
              {fieldError("footer_note")}
            </FormRow>
          </FieldGroup>
        </section>
      </div>

      <Separator />
      <section className={cn(inner, "py-6")}>
        <div className="mb-4">
          <EditorHeading step={3}>{tc("editor.items")}</EditorHeading>
        </div>
        {vatPayer && !reverseCharge && (
          <div className="mb-4 flex justify-end">
            <VatPriceModeSwitch
              value={v.vat_price_mode}
              modes={options.vatPriceModes}
              onChange={(vat_price_mode) => set({ vat_price_mode })}
            />
          </div>
        )}
        <LinesEditor
          form={form}
          vatPayer={vatPayer}
          vatCode={
            !template &&
            supports(CountryFeature.VatReportingFields) &&
            reverseCharge &&
            v.currency === localCurrency &&
            (!!v.vat_domestic_rc || contact?.country === "CZ")
          }
          vatTreatment={supports(CountryFeature.CrossBorderGoods) && !reverseCharge}
          defaults={{ unit_name: defaults.unit_name, vat_rate: String(defaults.vat_rate) }}
          vatRates={options.vatRates}
          amounts={totals.line_amounts}
          currency={v.currency}
          discount={{ language: v.language }}
          inventory={!template}
        />
      </section>

      {showTotals && (
        <TotalBar retry={retry} total={totals.payable} currency={v.currency}>
          {vatPayer && totals.vat_rows.length > 0 && (
            <VatSummary
              rows={totals.vat_rows}
              currency={v.currency}
              className="mb-2 w-full max-w-md"
            />
          )}
          {supplyNote && <div className="text-sm font-medium">{tc(supplyNote.title)}</div>}
          {!isZero(totals.rounding) && (
            <div className="text-sm text-muted-foreground">
              {t("form.rounding", { amount: money(totals.rounding, v.currency) })}
            </div>
          )}
          {totals.advances.length > 0 && (
            <div className="flex w-full max-w-md flex-col gap-1 text-sm">
              <div className="flex justify-between">
                <span className="text-muted-foreground">{t("detail.total")}</span>
                <span>{money(totals.total, v.currency)}</span>
              </div>
              <div className="text-xs text-muted-foreground uppercase">{t("form.advances")}</div>
              {totals.advances.map((a) => (
                <div key={a.invoice_id} className="flex justify-between">
                  <span>{advanceLabel(t, a, reference.short)}</span>
                  <span>−{money(a.total, v.currency)}</span>
                </div>
              ))}
              <div className="text-right text-xs text-muted-foreground uppercase">
                {t("form.payable")}
              </div>
            </div>
          )}
        </TotalBar>
      )}

      {totals.correction_summary && (
        <section className={cn(inner, "flex justify-end border-b py-6")}>
          <CorrectionSummaryTable currency={v.currency} summary={totals.correction_summary} />
        </section>
      )}

      <EditorActions sticky={!template}>
        <UnshownErrors
          errors={errors}
          shown={(key) => SHOWN_FIELDS.has(key) || headerFields.includes(key)}
        />
        {children}
      </EditorActions>
    </DocumentEditor>
  );
}

const EMPTY_PREVIEW: InvoicePreview = {
  subtotal: "0",
  vat_total: "0",
  rounding: "0",
  total: "0",
  vat_rows: [],
  line_amounts: [],
  transferred_tax_liability: false,
  supply_note: SupplyNote.None,
  due_on: "",
  advances: [],
  advances_total: "0",
  payable: "0",
  correction_summary: null,
};
