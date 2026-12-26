import type { ExportFormat } from "@/types/exports";
import type { DocumentLanguage } from "@/types/documents";

export const ElectronicEmailFormat = { XRechnung: "xrechnung", Zugferd: "zugferd" } as const;
export const ElectronicEmailFormats = Object.values(ElectronicEmailFormat);
export const PDFBasis = {
  Standard: "",
  Turnover: "turnover_2026",
  Outside: "outside_mandate",
  Exception: "exception",
} as const;
export type PDFBasis = (typeof PDFBasis)[keyof typeof PDFBasis];

export type InvoiceAttachmentFormat =
  | typeof ExportFormat.Pdf
  | (typeof ElectronicEmailFormats)[number];

export const EmailPlaceholder = {
  No: "no",
  Link: "link",
  PaymentReference: "payment_reference",
  Price: "price",
  Due: "due",
  Overdue: "overdue",
  Bank: "bank",
  Note: "note",
  Expiration: "expiration",
} as const;
export type EmailPlaceholder = (typeof EmailPlaceholder)[keyof typeof EmailPlaceholder];

export const EmailKind = {
  Invoice: "invoice",
  Proforma: "proforma",
  DueDateReminder: "due_date_reminder",
  Reminder: "reminder",
  InvoiceFromProforma: "invoice_from_proforma",
  ThankYou: "thank_you",
  TaxDocument: "tax_document",
  Estimate: "estimate",
} as const;
export type EmailKind = (typeof EmailKind)[keyof typeof EmailKind];
export const EmailStatus = {
  Scheduled: "scheduled",
  Sent: "sent",
  Failed: "failed",
  Cancelled: "cancelled",
} as const;
export type EmailStatus = (typeof EmailStatus)[keyof typeof EmailStatus];
export const PdfAttachmentMode = {
  Disabled: "disabled",
  Attach: "attach",
  DontAttach: "dont_attach",
} as const;
export type PdfAttachmentMode = (typeof PdfAttachmentMode)[keyof typeof PdfAttachmentMode];
export const AutomationMode = {
  Disabled: "disabled",
  Send: "send",
  DontSend: "dont_send",
} as const;
export type AutomationMode = (typeof AutomationMode)[keyof typeof AutomationMode];
export const EmailTrigger = {
  Automatic: "automatic",
  Manual: "manual",
} as const;
export type EmailTrigger = (typeof EmailTrigger)[keyof typeof EmailTrigger];

export interface EmailSettings {
  ozg_re_enabled?: boolean;
  ozg_re_address?: string | null;
  sender_name: string | null;
  reply_to: string | null;
  smtp_host: string | null;
  invoice_pdf_attachments: PdfAttachmentMode;
  estimate_pdf_attachments: PdfAttachmentMode;
  scheduled_emails_enabled: boolean;
  send_emails_since: string;
  send_emails_until: string;
  due_date_reminders: AutomationMode;
  due_date_reminder_days: number;
  overdue_reminders: AutomationMode;
  overdue_reminder_days: number;
  repeated_reminders: boolean;
  invoice_from_proforma_email: EmailTrigger;
  thank_you_email: EmailTrigger;
  own_smtp: boolean;
  sender_address: string;
  sender: string;
  reply_to_address: string | null;
  manual_kinds: EmailKind[];
  account_email: string | null;
  account_name: string;
  mailer: string;
}

export interface EmailTemplateSummary {
  kind: EmailKind;
  custom_languages: DocumentLanguage[];
}

export interface EmailTemplate {
  kind: EmailKind;
  language: DocumentLanguage;
  subject: string;
  body: string;
  custom: boolean;
  default_subject: string;
  default_body: string;
}

export interface SmtpSettings extends Pick<
  EmailSettings,
  "smtp_host" | "sender_name" | "account_email" | "account_name"
> {
  smtp_port: number | null;
  smtp_secure: boolean;
  smtp_user: string | null;
  smtp_from: string | null;
  smtp_domain: string | null;
  smtp_password_set: boolean;
}

export interface SmtpPreset {
  smtp_host: string | null;
  smtp_port: number | null;
  smtp_secure: boolean;
  smtp_user: string | null;
}

export interface EmailMessage {
  attachment_format?: InvoiceAttachmentFormat;
  id: number;
  invoice_id: number | null;
  estimate_id: number | null;
  kind: EmailKind;
  status: EmailStatus;
  to: string;
  cc: string | null;
  subject: string;
  body: string;
  attach_pdf: boolean;
  automatic: boolean;
  scheduled_for: string | null;
  sent_at: string | null;
  error: string | null;
  created_at: string;
}

export interface ScheduledEmail extends EmailMessage {
  ozg_re_unconfirmed?: boolean;
  invoice_number: string | null;
  estimate_number: string | null;
}

export interface EmailDraft {
  ozg_re_pending?: boolean;
  ozg_re_route?: boolean;
  ozg_re_enabled?: boolean;
  ozg_re_invoice?: Pick<
    import("@/types/invoices").InvoiceListItem,
    "number" | "client_name" | "total" | "currency"
  > & { reference: string };
  ozg_re_confirmation?: string;
  ozg_re_configured?: boolean;
  federal_recipient?: boolean;
  pdf_consent?: boolean;
  pdf_basis?: PDFBasis;
  consent_address?: string;
  link_attachment_format?: InvoiceAttachmentFormat;
  attachment_format?: InvoiceAttachmentFormat;
  kind: EmailKind;
  to: string;
  cc: string;
  subject: string;
  body: string;
  attach_pdf: boolean;
  links_work: boolean;
}

export const EmailDocument = {
  Invoice: "invoice",
  Estimate: "estimate",
} as const;
export type EmailDocument = (typeof EmailDocument)[keyof typeof EmailDocument];

export const Mailer = {
  Smtp: "smtp",
  Log: "log",
  Memory: "memory",
  Array: "array",
} as const;
export type Mailer = (typeof Mailer)[keyof typeof Mailer];
