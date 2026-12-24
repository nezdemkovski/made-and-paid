import { usePreview } from "@/features/documents/lib/preview";
import { ContactType } from "@/types/contacts";
import { useMemo, useState } from "react";
import type { ReactNode } from "react";
import type { InertiaFormProps } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { CurrencyOptions } from "@/components/common/currency-options";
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
import { Button } from "@/components/ui/button";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Separator } from "@/components/ui/separator";
import { Textarea } from "@/components/ui/textarea";
import { estimatePreviewQuery } from "@/features/estimates/lib/estimate-values";
import { AttachmentsField } from "@/features/files/components/attachments-field";
import { TotalBar } from "@/features/documents/components/total-bar";
import { LinesEditor } from "@/features/invoices/components/lines-editor";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { SubjectCombobox } from "@/features/subjects/components/subject-combobox";
import { lookupValue, useLookup } from "@/lib/lookups";
import { TagPicker } from "@/features/tags/components/tag-picker";
import { decimalString, isPositive } from "@/lib/amount";
import { decimalInput, money } from "@/lib/format";
import { languageOptions } from "@/lib/labels";
import { useExchangeRate, useRevealOnError } from "@/lib/document-form";
import { cn } from "cn";
import type { DocumentLanguage } from "@/types/documents";
import type {
  EstimateContactOption,
  EstimateFormProps,
  EstimatePreview,
  EstimateValues,
} from "@/types/estimates";

const MORE_FIELDS = ["language", "order_number", "document_type", "footer_note"];
const SHOWN_FIELDS = new Set([
  ...MORE_FIELDS,
  "contact_id",
  "number_series_id",
  "number",
  "issued_on",
  "expires_on",
  "currency",
  "exchange_rate",
  "attachment_ids",
  "note",
]);

const EMPTY_PREVIEW: EstimatePreview = {
  subtotal: "0",
  vat_total: "0",
  rounding: "0",
  total: "0",
  vat_rows: [],
  line_amounts: [],
  expires_on: "",
};

export function EstimateForm({
  form,
  options,
  vatPayer,
  header,
  children,
}: {
  form: InertiaFormProps<EstimateValues>;
  options: EstimateFormProps;
  vatPayer: boolean;
  header: ReactNode;
  children: ReactNode;
}) {
  const { t } = useTranslation("estimates");
  const { t: tc } = useTranslation();
  const { t: ti } = useTranslation("invoices");
  const { t: tt } = useTranslation("tags");
  const localCurrency = useLocalCurrency();
  const v = form.data;
  const errors = form.errors as Record<string, string>;
  const [more, setMore] = useRevealOnError(MORE_FIELDS, errors);
  const [editNumber, setEditNumber] = useState(v.number !== null);
  const loadedRates = useExchangeRate(form, localCurrency);
  const defaults = options.documentDefaults;

  const set = (patch: Partial<EstimateValues>) => form.setData((prev) => ({ ...prev, ...patch }));

  const changeCurrency = (currency: string, patch: Partial<EstimateValues> = {}) => {
    set({ ...patch, currency, ...(currency !== v.currency ? { exchange_rate: "" } : {}) });
  };
  const pickContact = (c: EstimateContactOption | null) => {
    if (!c) return set({ contact_id: null });
    const patch: Partial<EstimateValues> = {
      contact_id: c.id,
      ...(c.language ? { language: c.language } : {}),
    };
    if (c.currency) changeCurrency(c.currency, patch);
    else set(patch);
  };
  const fieldError = (key: string) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;

  const series = options.numberSeries;
  const next = lookupValue(options.nextNumber);

  useLookup(
    "nextNumber",
    v.number !== null
      ? null
      : { number_series_id: v.number_series_id ?? "", issued_on: v.issued_on },
  );
  const { result, retry } = usePreview(
    useMemo(() => estimatePreviewQuery(v), [v]),
    options.preview,
  );
  const totals = result ?? EMPTY_PREVIEW;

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
            {series.length > 1 && (
              <FormRow label={ti("form.series")} htmlFor="series">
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
            <FormRow label={t("form.number")} htmlFor="number">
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
            <FormRow label={t("form.issuedOn")} htmlFor="issuedOn">
              <DateInput
                validate
                id="issuedOn"
                className="w-44"
                value={v.issued_on}
                onChange={(e) => set({ issued_on: e.target.value })}
              />
              {fieldError("issued_on")}
            </FormRow>
            <div role="group" aria-label={tt("label")} className="flex flex-col gap-1">
              <TagPicker all={options.tags} value={v.tags} onChange={(tags) => set({ tags })} />
              {v.tags.length > 1 && (
                <p className="text-sm text-muted-foreground">{tt("primaryHint")}</p>
              )}
            </div>
          </FieldGroup>
          <FieldGroup className="min-w-0 gap-4">
            <EditorHeading step={2}>{tc("editor.validity")}</EditorHeading>
            <FormRow label={t("form.expiresOn")} htmlFor="expiresOn">
              <DateInput
                validate
                id="expiresOn"
                className="w-44"
                value={v.expires_on ?? totals.expires_on}
                onChange={(e) => set({ expires_on: e.target.value })}
              />
              {fieldError("expires_on")}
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
                <Input
                  aria-label={t("form.exchangeRate")}
                  aria-invalid={!!errors.exchange_rate}
                  inputMode="decimal"
                  className="w-28 text-right"
                  key={`${v.currency}-${loadedRates}`}
                  defaultValue={isPositive(v.exchange_rate) ? decimalInput(v.exchange_rate) : ""}
                  onChange={(e) => set({ exchange_rate: decimalString(e.target.value, "") })}
                />
              )}
              {fieldError("currency")}
              {fieldError("exchange_rate")}
            </FormRow>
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
            <FormRow label={t("form.note")} htmlFor="note">
              <Textarea
                id="note"
                className="max-w-xl"
                value={v.note ?? ""}
                onChange={(e) => set({ note: e.target.value || null })}
              />
              {fieldError("note")}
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
            <FormRow label={t("form.orderNumber")} htmlFor="order">
              <Input
                id="order"
                className="w-44"
                aria-invalid={!!errors.order_number}
                value={v.order_number ?? ""}
                onChange={(e) => set({ order_number: e.target.value || null })}
              />
              {fieldError("order_number")}
            </FormRow>
            <FormRow label={t("form.documentType")}>
              <Segmented
                aria-label={t("form.documentType")}
                value={v.document_type}
                onChange={(document_type) => set({ document_type })}
                options={options.documentTypes.map((value) => ({
                  value,
                  label: t(`documentType.${value}`),
                }))}
              />
              {fieldError("document_type")}
            </FormRow>
            <FormRow label={t("form.footer")} htmlFor="footer">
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
      )}

      <Separator />
      <section className={cn(inner, "py-6")}>
        <div className="mb-4">
          <EditorHeading step={3}>{tc("editor.items")}</EditorHeading>
        </div>
        {vatPayer && (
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
          defaults={{ unit_name: defaults.unit_name, vat_rate: String(defaults.vat_rate) }}
          vatRates={options.vatRates}
          amounts={totals.line_amounts}
          currency={v.currency}
          discount={{ language: v.language }}
        />
      </section>
      <TotalBar retry={retry} total={totals.total} currency={v.currency}>
        {vatPayer && totals.vat_rows.length > 0 && (
          <VatSummary
            rows={totals.vat_rows}
            currency={v.currency}
            className="mb-2 w-full max-w-md"
          />
        )}
        {v.round_total ? (
          <div className="flex items-center gap-2 text-sm text-muted-foreground">
            {t("form.rounding", { amount: money(totals.rounding, v.currency) })}
            <Button
              type="button"
              variant="link-muted"
              size="inline"
              onClick={() => set({ round_total: false })}
            >
              {t("form.unround")}
            </Button>
          </div>
        ) : (
          <Button
            type="button"
            variant="link-muted"
            size="inline"
            onClick={() => set({ round_total: true })}
          >
            {t("form.round")}
          </Button>
        )}
      </TotalBar>
      <EditorActions>
        <UnshownErrors errors={errors} shown={(key) => SHOWN_FIELDS.has(key)} />
        {children}
      </EditorActions>
    </DocumentEditor>
  );
}
