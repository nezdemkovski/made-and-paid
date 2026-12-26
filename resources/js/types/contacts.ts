import type { InvoiceAttachmentFormat } from "@/types/emails";
import type { EmailDocument, EmailPlaceholder } from "@/types/emails";
import type { Lookup } from "@/types/shared";
import type { Identity } from "@/lib/identities";
import type { RankingRow } from "@/types/reports";

export const RegistryUpdateMode = { Disabled: "disabled", On: "on", Off: "off" } as const;
export type RegistryUpdateMode = (typeof RegistryUpdateMode)[keyof typeof RegistryUpdateMode];

export const ContactType = {
  Customer: "customer",
  Supplier: "supplier",
  Both: "both",
} as const;
export type ContactType = (typeof ContactType)[keyof typeof ContactType];
export const WebinvoiceHistory = {
  None: "none",
  Last5: "last_5",
  Portal: "portal",
} as const;
export type WebinvoiceHistory = (typeof WebinvoiceHistory)[keyof typeof WebinvoiceHistory];

export interface Contact {
  id: number;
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
  archived: boolean;
  suggestion_enabled: boolean;
  update_from_ares: boolean | null;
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
  created_at: string;
  updated_at: string;
}

export interface ContactWithCounts extends Contact {
  invoice_count: number;
  expense_count: number;
  recurring_count: number;
}

export interface RegistrySuggestion {
  name: string;
  registration: string;
  address: string;
}

export interface RegistryCompany {
  name: string;
  street: string | null;
  city: string | null;
  zip: string | null;
  country: string;
  identities: Identity[];
  vat_no: string | null;
  vat_payer: boolean;
}

export type ContactFormProps = {
  countries: string[];
  types: ContactType[];
  currencies: string[];
  languages: string[];
  webinvoiceHistories: WebinvoiceHistory[];
  emailPlaceholders: Record<EmailDocument, EmailPlaceholder[]>;
  registrySuggestions?: Lookup<RegistrySuggestion[]>;
  registryCompany?: Lookup<RegistryCompany> | null;
  vies?: { vat_no: string; result: ViesResult } | null;
  duplicate?: {
    country: string;
    registration: string;
    contact: { id: number; name: string } | null;
  };
};

export interface UninvoicedContact {
  id: number;
  name: string;
  last_issued_on: string;
  days_since: number;
  average_interval: number;
  average_amount: string;
}

export interface ContactRankings {
  year: number;
  customers: RankingRow[];
  suppliers: RankingRow[];
}

export const ViesResult = {
  Valid: "valid",
  Invalid: "invalid",
  Unavailable: "unavailable",
} as const;
export type ViesResult = (typeof ViesResult)[keyof typeof ViesResult];
