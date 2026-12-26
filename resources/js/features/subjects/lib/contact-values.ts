import { useShellProps } from "@/features/navigation/lib/shell-props";
import type { InvoiceAttachmentFormat } from "@/types/emails";
import type { Contact, RegistryCompany, WebinvoiceHistory } from "@/types/contacts";
import { ContactType } from "@/types/contacts";
import type { Identity } from "@/lib/identities";

export type ContactValues = {
  type: ContactType;
  name: string;
  full_name: string | null;
  email: string | null;
  federal_recipient: boolean;
  federal_references_required: boolean;
  pdf_consent: boolean;
  invoice_email_format: InvoiceAttachmentFormat | null;
  email_copy: string | null;
  phone: string | null;
  web: string | null;
  street: string | null;
  city: string | null;
  zip: string | null;
  country: string;
  identities: Identity[];
  vat_no: string | null;
  payment_reference: string | null;
  due: number | null;
  currency: string | null;
  language: string | null;
  bank_account: string | null;
  iban: string | null;
  swift_bic: string | null;
  has_delivery_address: boolean;
  delivery_name: string | null;
  delivery_street: string | null;
  delivery_city: string | null;
  delivery_zip: string | null;
  delivery_country: string | null;
  private_note: string | null;
  suggestion_enabled: boolean;
  update_from_ares?: boolean | null;
  due_reminders: boolean | null;
  overdue_reminders: boolean | null;
  pdf_attachments: boolean | null;
  estimate_pdf_attachments: boolean | null;
  webinvoice_history: WebinvoiceHistory | null;
  custom_email_text: string | null;
  proforma_email_text: string | null;
  due_date_reminder_email_text: string | null;
  overdue_email_text: string | null;
  invoice_from_proforma_email_text: string | null;
  thank_you_email_text: string | null;
  custom_estimate_email_text: string | null;
};

const KEYS: (keyof ContactValues)[] = [
  "type",
  "name",
  "full_name",
  "email",
  "federal_recipient",
  "federal_references_required",
  "pdf_consent",
  "invoice_email_format",
  "email_copy",
  "phone",
  "web",
  "street",
  "city",
  "zip",
  "country",
  "identities",
  "vat_no",
  "payment_reference",
  "due",
  "currency",
  "language",
  "bank_account",
  "iban",
  "swift_bic",
  "has_delivery_address",
  "delivery_name",
  "delivery_street",
  "delivery_city",
  "delivery_zip",
  "delivery_country",
  "private_note",
  "suggestion_enabled",
  "update_from_ares",
  "due_reminders",
  "overdue_reminders",
  "pdf_attachments",
  "estimate_pdf_attachments",
  "webinvoice_history",
  "custom_email_text",
  "proforma_email_text",
  "due_date_reminder_email_text",
  "overdue_email_text",
  "invoice_from_proforma_email_text",
  "thank_you_email_text",
  "custom_estimate_email_text",
];

export function useContactRegistry(country: string) {
  const { account } = useShellProps();
  return account?.capabilities.companyRegistry && account.country === country;
}

export function useContactValues(contact?: Contact): ContactValues {
  const { account } = useShellProps();
  const empty = Object.fromEntries(KEYS.map((k) => [k, null])) as unknown as ContactValues;
  const base: ContactValues = {
    ...empty,
    federal_recipient: false,
    federal_references_required: false,
    pdf_consent: false,
    type: ContactType.Customer,
    name: "",
    country: account?.country ?? "",
    identities: [],
    has_delivery_address: false,
    suggestion_enabled: true,
  };
  const values = contact
    ? (Object.fromEntries(
        KEYS.map((k) => [k, (contact as unknown as ContactValues)[k] ?? base[k]]),
      ) as ContactValues)
    : base;
  if (!account?.capabilities.companyRegistry) delete values.update_from_ares;
  return values;
}

export const companyValues = (c: RegistryCompany): Partial<ContactValues> => ({
  name: c.name,
  street: c.street,
  city: c.city,
  zip: c.zip,
  country: c.country,
  identities: c.identities,
  vat_no: c.vat_no,
});
