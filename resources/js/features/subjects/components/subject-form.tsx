import { InvoiceAttachmentSelect } from "@/features/email/components/invoice-attachment-select";
import { CountryFeature } from "@/types/shared";
import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { BankSuggestion } from "@/features/bank-lookup/components/bank-suggestion";
import { SelectChoice } from "@/lib/select-choice";
import { EmailDocument, EmailPlaceholder, ElectronicEmailFormat } from "@/types/emails";
import { useState } from "react";
import type { InertiaPrecognitiveFormProps } from "@inertiajs/react";
import { flushSync } from "react-dom";
import { Initials } from "@/components/common/initials";
import { ArrowDownRightIcon, ChevronDownIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { RegistryLookup } from "@/features/company-registry/components/registry-lookup";
import { CountrySelect } from "@/components/common/country-select";
import { useWorkspacePage } from "@/lib/workspace";
import { SubjectFields } from "@/features/subjects/components/subject-fields";
import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { FieldGroup, FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { CurrencyOptions } from "@/components/common/currency-options";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { Spinner } from "@/components/ui/spinner";
import { Textarea } from "@/components/ui/textarea";
import { useContactRegistry, type ContactValues } from "@/features/subjects/lib/contact-values";
import type { ContactFormProps, WebinvoiceHistory } from "@/types/contacts";
import { dueOptions, languageOptions } from "@/lib/labels";
import { cn } from "cn";
import { ContactType } from "@/types/contacts";

const shortcuts = [
  "billing",
  "defaults",
  "bank",
  "delivery",
  "contactPerson",
  "emailCopy",
] as const;

const EMAIL_TEXTS = [
  "custom_email_text",
  "proforma_email_text",
  "due_date_reminder_email_text",
  "overdue_email_text",
  "invoice_from_proforma_email_text",
  "thank_you_email_text",
  "custom_estimate_email_text",
] as const;
type EmailTextKey = (typeof EMAIL_TEXTS)[number];

const camel = (key: string) => key.replace(/_(\w)/g, (_, c: string) => c.toUpperCase());

const EMAIL_TOGGLES = [
  "due_reminders",
  "overdue_reminders",
  "pdf_attachments",
  "estimate_pdf_attachments",
] as const;

const PRESET_DUES = new Set(dueOptions().map((o) => o.value));

function TriState({
  id,
  value,
  onChange,
}: {
  id: string;
  value: boolean | null | undefined;
  onChange: (value: boolean | null) => void;
}) {
  const { t } = useTranslation("subjects");
  const { t: tc } = useTranslation();
  return (
    <NativeSelect
      id={id}
      className="w-64"
      value={value === true ? "on" : value === false ? "off" : ""}
      onChange={(e) => onChange(e.target.value === "" ? null : e.target.value === "on")}
    >
      <NativeSelectOption value="">{tc("inheritFromSettings")}</NativeSelectOption>
      <NativeSelectOption value="on">{t("triState.on")}</NativeSelectOption>
      <NativeSelectOption value="off">{t("triState.off")}</NativeSelectOption>
    </NativeSelect>
  );
}

export function SubjectForm({
  form,
  submitLabel,
  onSubmit,
  currencies,
  languages,
  webinvoiceHistories,
  emailPlaceholders,
  lookup = false,
}: {
  form: InertiaPrecognitiveFormProps<ContactValues>;
  submitLabel: string;
  onSubmit: () => void;
  currencies: string[];
  languages: string[];
  webinvoiceHistories: WebinvoiceHistory[];
  emailPlaceholders: ContactFormProps["emailPlaceholders"];
  lookup?: boolean;
}) {
  const { t } = useTranslation("subjects");
  const { t: tc } = useTranslation();
  const reference = usePaymentReference();
  const { supports, invoiceFormats } = useAccess();
  const { t: mail } = useTranslation("email");
  const { countries } = useWorkspacePage<ContactFormProps>().props;
  const v = form.data;
  const registry = useContactRegistry(v.country);
  const errors = form.errors as Partial<Record<keyof ContactValues, string>>;
  const [expanded, setExpanded] = useState(false);
  const extendedErrors = Object.entries(errors).filter(
    ([key]) =>
      !key.startsWith("identities") &&
      !["name", "email", "country", "vat_no", "street", "city", "zip"].includes(key),
  );
  const more = expanded || extendedErrors.length > 0;
  const jump = (key: (typeof shortcuts)[number]) => {
    if (key !== "billing" && !more) flushSync(() => setExpanded(true));
    const section = document.getElementById(`contact-${key}`);
    section?.focus({ preventScroll: true });
    section?.scrollIntoView({ block: "start" });
  };
  const [customDue, setCustomDue] = useState(
    v.due != null && !PRESET_DUES.has(String(v.due) as never),
  );
  const [emailText, setEmailText] = useState<EmailTextKey>("custom_email_text");
  const set = (patch: Partial<ContactValues>) =>
    form.setData((prev) => ({
      ...prev,
      ...patch,
      ...("email" in patch && patch.email !== prev.email ? { pdf_consent: false } : {}),
    }));
  const text = (k: keyof ContactValues) => ({
    id: `s-${String(k)}`,
    value: (v[k] as string | null | undefined) ?? "",
    "aria-invalid": !!errors[k],
    onChange: (e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
      set({ [k]: e.target.value }),
  });

  return (
    <form
      className={cn(
        inner,
        "mx-auto grid max-w-6xl items-start gap-6 pt-5 md:pt-7 lg:grid-cols-[17rem_minmax(0,1fr)] xl:gap-10",
      )}
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit();
      }}
    >
      <aside className="flex min-w-0 flex-col gap-5 lg:sticky lg:top-20 desk:top-5">
        {lookup && registry && <RegistryLookup onPick={set} />}
        {v.name && (
          <div className="hidden items-center gap-3 border-b pb-4 lg:flex">
            <Initials name={v.name} />
            <div className="min-w-0">
              <p className="truncate font-bold">{v.name}</p>
              <p className="truncate text-sm text-muted-foreground">
                {v.email || t(`type.${v.type}`)}
              </p>
            </div>
          </div>
        )}
        <div className="lg:hidden">
          <NativeSelect
            aria-label={t("jump.title")}
            value=""
            onChange={(event) => {
              const key = shortcuts.find((entry) => entry === event.target.value);
              if (key) jump(key);
            }}
          >
            <NativeSelectOption value="" disabled>
              {t("jump.title")}…
            </NativeSelectOption>
            {shortcuts.map((key) => (
              <NativeSelectOption key={key} value={key}>
                {t(`jump.${key}`)}
              </NativeSelectOption>
            ))}
          </NativeSelect>
        </div>
        <nav className="hidden flex-col gap-1 lg:flex" aria-label={t("jump.title")}>
          <p className="index-caption">{t("jump.title")}</p>
          {shortcuts.map((key) => (
            <button
              type="button"
              key={key}
              onClick={() => jump(key)}
              className="flex items-center justify-between gap-2 rounded-lg px-3 py-2 text-left text-sm font-medium hover:bg-surface"
            >
              {t(`jump.${key}`)}
              <ArrowDownRightIcon aria-hidden className="size-4 text-muted-foreground" />
            </button>
          ))}
        </nav>
      </aside>
      <FieldGroup className="mx-auto min-w-0 max-w-3xl gap-4">
        <h2
          id="contact-billing"
          tabIndex={-1}
          className="scroll-mt-6 font-heading text-2xl font-bold tracking-tight"
        >
          {t("sections.billing")}
        </h2>
        <div className="mb-1 flex">
          <Segmented
            value={v.type}
            onChange={(type) => set({ type })}
            className="w-full *:flex-1"
            options={[
              { value: ContactType.Customer, label: t("typeShort.customer") },
              { value: ContactType.Supplier, label: t("typeShort.supplier") },
              { value: ContactType.Both, label: t("typeShort.both") },
            ]}
          />
        </div>
        <SubjectFields form={form} onChange={set} />

        <div className="flex justify-center py-2">
          <Button
            type="button"
            variant="outline"
            size="sm"
            aria-expanded={more}
            disabled={extendedErrors.length > 0}
            onClick={() => setExpanded((open) => !open)}
          >
            {t("sections.more")}
            <ChevronDownIcon data-icon="inline-end" className={cn(more && "rotate-180")} />
          </Button>
        </div>

        {more && (
          <>
            <h3
              id="contact-defaults"
              tabIndex={-1}
              className="mt-5 scroll-mt-6 border-t pt-5 font-heading text-xl font-bold tracking-tight"
            >
              {t("sections.defaults")}
            </h3>

            <FormRow
              label={reference.automatic ? t("fields.paymentReference") : reference.label}
              htmlFor="s-payment_reference"
              hint={reference.automatic ? t("hints.paymentReference") : undefined}
            >
              <Input {...text("payment_reference")} className="max-w-96" />
            </FormRow>
            <FormRow label={t("fields.due")} htmlFor="s-due">
              <NativeSelect
                id="s-due"
                className="w-64"
                value={customDue ? SelectChoice.Custom : (v.due ?? "")}
                onChange={(e) => {
                  const value = e.target.value;
                  setCustomDue(value === SelectChoice.Custom);
                  if (value === SelectChoice.Custom) set({ due: v.due ?? 14 });
                  else set({ due: value === "" ? null : Number(value) });
                }}
              >
                <NativeSelectOption value="">{tc("inheritFromSettings")}</NativeSelectOption>
                {dueOptions().map((o) => (
                  <NativeSelectOption key={o.value} value={o.value}>
                    {o.label}
                  </NativeSelectOption>
                ))}
                <NativeSelectOption value={SelectChoice.Custom}>
                  {tc("due.custom")}
                </NativeSelectOption>
              </NativeSelect>
              {customDue && (
                <Input
                  aria-label={t("fields.dueDays")}
                  type="number"
                  min={0}
                  className="w-24"
                  value={v.due ?? ""}
                  onChange={(e) =>
                    set({ due: e.target.value === "" ? null : Math.max(0, Number(e.target.value)) })
                  }
                />
              )}
            </FormRow>
            <FormRow label={t("fields.currency")} htmlFor="s-currency">
              <NativeSelect
                id="s-currency"
                className="w-64"
                value={v.currency ?? ""}
                onChange={(e) => set({ currency: e.target.value || null })}
              >
                <NativeSelectOption value="">{tc("inheritFromSettings")}</NativeSelectOption>
                <CurrencyOptions currencies={currencies} />
              </NativeSelect>
            </FormRow>
            <FormRow label={t("fields.language")} htmlFor="s-language">
              <NativeSelect
                id="s-language"
                className="w-64"
                value={v.language ?? ""}
                onChange={(e) => set({ language: e.target.value || null })}
              >
                <NativeSelectOption value="">{tc("inheritFromSettings")}</NativeSelectOption>
                {languageOptions(languages).map((l) => (
                  <NativeSelectOption key={l.value} value={l.value}>
                    {l.label}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </FormRow>
            {invoiceFormats.includes(ElectronicEmailFormat.XRechnung) && (
              <>
                <FormRow
                  label={mail("send.federal")}
                  htmlFor="federal-recipient"
                  hint={v.federal_recipient ? mail("send.portal") : undefined}
                >
                  <Checkbox
                    id="federal-recipient"
                    checked={v.federal_recipient}
                    onCheckedChange={(checked) =>
                      set({
                        federal_recipient: !!checked,
                        federal_references_required: false,
                        pdf_consent: false,
                        invoice_email_format: null,
                      })
                    }
                  />
                </FormRow>
                {v.federal_recipient ? (
                  <FormRow
                    label={mail("send.extraReferences")}
                    htmlFor="federal-references"
                    hint={v.federal_references_required ? mail("send.referencesHint") : undefined}
                  >
                    <Checkbox
                      id="federal-references"
                      checked={v.federal_references_required}
                      onCheckedChange={(checked) => set({ federal_references_required: !!checked })}
                    />
                  </FormRow>
                ) : (
                  <FormRow
                    label={mail("send.savedConsent")}
                    htmlFor="pdf-consent"
                    hint={mail("send.savedConsentHint")}
                  >
                    <Checkbox
                      id="pdf-consent"
                      checked={v.pdf_consent}
                      disabled={!v.email}
                      onCheckedChange={(checked) => set({ pdf_consent: !!checked })}
                    />
                  </FormRow>
                )}
              </>
            )}
            {!v.federal_recipient && (
              <InvoiceAttachmentSelect
                inherit
                value={v.invoice_email_format}
                error={errors.invoice_email_format}
                onChange={(format) => set({ invoice_email_format: format || null })}
              />
            )}
            {EMAIL_TOGGLES.map((key) => (
              <FormRow
                key={key}
                label={t(`fields.${camel(key)}` as "fields.dueReminders")}
                htmlFor={`s-${key}`}
                hint={t("hints.emailToggle")}
              >
                <TriState
                  id={`s-${key}`}
                  value={v[key]}
                  onChange={(value) => set({ [key]: value })}
                />
              </FormRow>
            ))}
            {registry && (
              <FormRow
                label={t("fields.updateFromAres")}
                htmlFor="s-update_from_ares"
                hint={t("hints.updateFromAres")}
              >
                <TriState
                  id="s-update_from_ares"
                  value={v.update_from_ares ?? null}
                  onChange={(value) => set({ update_from_ares: value })}
                />
              </FormRow>
            )}
            <FormRow
              label={t("fields.suggestionEnabled")}
              htmlFor="s-suggestion_enabled"
              hint={t("hints.suggestionEnabled")}
            >
              <Checkbox
                id="s-suggestion_enabled"
                checked={v.suggestion_enabled ?? true}
                onCheckedChange={(c) => set({ suggestion_enabled: !!c })}
              />
            </FormRow>
            <h3
              id="contact-webinvoice"
              tabIndex={-1}
              className="mt-5 scroll-mt-6 border-t pt-5 font-heading text-xl font-bold tracking-tight"
            >
              {t("sections.webinvoice")}
            </h3>
            <FormRow
              label={t("fields.webinvoiceHistory")}
              htmlFor="s-webinvoice_history"
              hint={t("hints.webinvoiceHistory")}
            >
              <NativeSelect
                id="s-webinvoice_history"
                className="w-64"
                value={v.webinvoice_history ?? ""}
                onChange={(e) =>
                  set({
                    webinvoice_history: (e.target.value as WebinvoiceHistory) || null,
                  })
                }
              >
                <NativeSelectOption value="">{tc("inheritFromSettings")}</NativeSelectOption>
                {webinvoiceHistories.map((h) => (
                  <NativeSelectOption key={h} value={h}>
                    {t(`webinvoiceHistory.${h}`)}
                  </NativeSelectOption>
                ))}
              </NativeSelect>
            </FormRow>
            <h3
              id="contact-bank"
              tabIndex={-1}
              className="mt-5 scroll-mt-6 border-t pt-5 font-heading text-xl font-bold tracking-tight"
            >
              {t("sections.bank")}
            </h3>
            <FormRow label={t("fields.bankAccount")} htmlFor="s-bank_account">
              <Input
                {...text("bank_account")}
                placeholder={
                  supports(CountryFeature.DomesticBankLookup)
                    ? t("placeholders.bankAccount")
                    : undefined
                }
                className="max-w-64"
              />
              <BankSuggestion number={v.bank_account} apply={(values) => set(values)} />
            </FormRow>
            <FormRow label="IBAN" htmlFor="s-iban">
              <Input {...text("iban")} onBlur={() => form.validate("iban")} className="max-w-sm" />
              <BankSuggestion iban number={v.iban} apply={(values) => set(values)} />
            </FormRow>
            <FormRow label="SWIFT/BIC" htmlFor="s-swift_bic">
              <Input
                {...text("swift_bic")}
                onBlur={() => form.validate("swift_bic")}
                className="max-w-40"
              />
            </FormRow>
            <h3
              id="contact-delivery"
              tabIndex={-1}
              className="mt-5 scroll-mt-6 border-t pt-5 font-heading text-xl font-bold tracking-tight"
            >
              {t("sections.delivery")}
            </h3>
            <FormRow label={t("fields.deliverElsewhere")} htmlFor="s-delivery">
              <Checkbox
                id="s-delivery"
                checked={!!v.has_delivery_address}
                onCheckedChange={(c) => set({ has_delivery_address: !!c })}
              />
            </FormRow>
            {v.has_delivery_address && (
              <>
                <FormRow label={t("fields.deliveryName")} htmlFor="s-delivery_name">
                  <Input {...text("delivery_name")} className="max-w-sm" />
                </FormRow>
                <FormRow label={t("fields.street")} htmlFor="s-delivery_street">
                  <Input {...text("delivery_street")} className="max-w-sm" />
                </FormRow>
                <FormRow label={t("fields.city")} htmlFor="s-delivery_city">
                  <Input {...text("delivery_city")} className="max-w-sm" />
                </FormRow>
                <FormRow label={t("fields.zip")} htmlFor="s-delivery_zip">
                  <Input {...text("delivery_zip")} className="max-w-32" />
                </FormRow>
                <FormRow label={t("fields.country")} htmlFor="s-delivery_country">
                  <CountrySelect
                    countries={countries}
                    id="s-delivery_country"
                    className="w-full max-w-sm"
                    value={v.delivery_country ?? ""}
                    onChange={(e) => set({ delivery_country: e.target.value || null })}
                  >
                    <NativeSelectOption value="">—</NativeSelectOption>
                  </CountrySelect>
                </FormRow>
              </>
            )}
            <h3
              id="contact-emailCopy"
              tabIndex={-1}
              className="mt-5 scroll-mt-6 border-t pt-5 font-heading text-xl font-bold tracking-tight"
            >
              {t("sections.emailCopy")}
            </h3>
            <FormRow
              label={t("fields.emailCopy")}
              htmlFor="s-email_copy"
              hint={t("hints.emailCopy")}
            >
              <Input {...text("email_copy")} className="max-w-sm" />
            </FormRow>
            <h3
              id="contact-contactPerson"
              tabIndex={-1}
              className="mt-5 scroll-mt-6 border-t pt-5 font-heading text-xl font-bold tracking-tight"
            >
              {t("sections.contactPerson")}
            </h3>
            <FormRow label={t("fields.fullName")} htmlFor="s-full_name">
              <Input
                {...text("full_name")}
                placeholder={t("placeholders.fullName")}
                className="max-w-sm"
              />
            </FormRow>
            <FormRow label={t("fields.phone")} htmlFor="s-phone">
              <Input {...text("phone")} type="tel" className="max-w-64" />
            </FormRow>
            <FormRow label={t("fields.web")} htmlFor="s-web">
              <Input {...text("web")} type="url" className="max-w-sm" />
            </FormRow>
            <h3
              id="contact-emailTexts"
              tabIndex={-1}
              className="mt-5 scroll-mt-6 border-t pt-5 font-heading text-xl font-bold tracking-tight"
            >
              {t("sections.emailTexts")}
            </h3>
            <p className="text-center text-sm text-muted-foreground">{t("hints.emailTexts")}</p>
            <div className="flex flex-col gap-3">
              <div className="overflow-x-auto">
                <Segmented
                  value={emailText}
                  onChange={setEmailText}
                  size="sm"
                  aria-label={t("sections.emailTexts")}
                  options={EMAIL_TEXTS.map((key) => ({
                    value: key,
                    label: t(`emailTexts.${camel(key)}` as "emailTexts.customEmailText"),
                  }))}
                />
              </div>
              <Textarea
                id={`s-${emailText}`}
                aria-label={t(`emailTexts.${camel(emailText)}` as "emailTexts.customEmailText")}
                rows={6}
                value={(v[emailText] as string | null) ?? ""}
                onChange={(e) => set({ [emailText]: e.target.value })}
              />
              <div className="flex flex-wrap gap-2 text-xs text-muted-foreground">
                {emailPlaceholders[
                  emailText === "custom_estimate_email_text"
                    ? EmailDocument.Estimate
                    : EmailDocument.Invoice
                ].map((p) => (
                  <Button
                    type="button"
                    key={p}
                    variant="outline"
                    size="xs"
                    onClick={() =>
                      set({ [emailText]: `${(v[emailText] as string | null) ?? ""}#${p}#` })
                    }
                  >
                    #{p}#{" "}
                    {p === EmailPlaceholder.PaymentReference
                      ? reference.label
                      : t(`placeholders.${p}`)}
                  </Button>
                ))}
              </div>
              {typeof v[emailText] === "string" && !(v[emailText] as string).includes("#link#") && (
                <p className="text-sm text-muted-foreground">{t("hints.missingLink")}</p>
              )}
            </div>
          </>
        )}

        <div className="editor-actions sticky bottom-0 z-10 mt-2 flex flex-wrap items-center justify-end gap-3 border-t bg-card py-4">
          {extendedErrors.map(([key, error]) => (
            <a key={key} href={`#s-${key}`}>
              <FieldError>{error}</FieldError>
            </a>
          ))}
          <Button type="submit" size="lg" disabled={form.processing || !v.name}>
            {form.processing && <Spinner data-icon="inline-start" />}
            {submitLabel}
          </Button>
        </div>
      </FieldGroup>
    </form>
  );
}
