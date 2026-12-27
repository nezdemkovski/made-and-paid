import type { InvoiceEet } from "@/types/eet";
import type { BankAccountKind } from "@/types/bank";
import type { SortOrder } from "@/types/lists";
import type { ListFilters } from "@/types/lists";

import type { EmailKind } from "@/types/emails";
import type {
  Attachment,
  DocumentContactOption,
  DocumentDefaults,
  DocumentLine,
  ExchangeRateLookup,
  DocumentLanguage,
  LineSummary,
  NumberPreview,
  NumberSeriesOption,
  PartySnapshot,
  PaymentMethod,
  Theme,
  VatPriceMode,
  VatRow,
} from "@/types/documents";
import type { Lookup } from "@/types/shared";
import type { TagRef } from "@/types/tags";
import type { SupplyNote } from "@/types/vat";

export const VATTurnoverClass = {
  Included: "domestic_included",
  Excluded: "domestic_excluded",
  Outside: "outside_cz",
} as const;
export type VATTurnoverClass = (typeof VATTurnoverClass)[keyof typeof VATTurnoverClass];

export const DocumentType = {
  Invoice: "invoice",
  Proforma: "proforma",
  TaxDocument: "tax_document",
  Correction: "correction",
} as const;
export type DocumentType = (typeof DocumentType)[keyof typeof DocumentType];
export const InvoiceStatus = {
  Open: "open",
  Sent: "sent",
  Paid: "paid",
  Cancelled: "cancelled",
  Uncollectible: "uncollectible",
} as const;
export type InvoiceStatus = (typeof InvoiceStatus)[keyof typeof InvoiceStatus];
export const DisplayStatus = {
  Open: "open",
  Sent: "sent",
  Paid: "paid",
  Cancelled: "cancelled",
  Uncollectible: "uncollectible",
  Overdue: "overdue",
  Draft: "draft",
} as const;
export type DisplayStatus = (typeof DisplayStatus)[keyof typeof DisplayStatus];
export const ProformaFollowup = {
  FinalInvoicePaid: "final_invoice_paid",
  FinalInvoice: "final_invoice",
  TaxDocument: "tax_document",
  None: "none",
} as const;
export type ProformaFollowup = (typeof ProformaFollowup)[keyof typeof ProformaFollowup];
export const IbanVisibility = {
  Automatically: "automatically",
  Always: "always",
} as const;
export type IbanVisibility = (typeof IbanVisibility)[keyof typeof IbanVisibility];
export const InvoiceFilter = {
  All: "all",
  Unpaid: "unpaid",
  Overdue: "overdue",
  Paid: "paid",
  Proforma: "proforma",
  Cancelled: "cancelled",
  Drafts: "drafts",
} as const;
export type InvoiceFilter = (typeof InvoiceFilter)[keyof typeof InvoiceFilter];
export const InvoiceSort = {
  Issued: "issued",
  Taxable: "taxable",
  Paid: "paid",
  Due: "due",
  Number: "number",
} as const;
export type InvoiceSort = (typeof InvoiceSort)[keyof typeof InvoiceSort];

export interface AdvanceVatRow {
  rate: string;
  base: string;
  vat: string;
  base_local: string;
  vat_local: string;
}

export interface InvoiceAdvance {
  invoice_id: number;
  number: string | null;
  issued_on: string;
  payment_reference: string | null;
  total: string;
  exchange_rate: string;
  vat_rows: AdvanceVatRow[];
}

export interface Invoice {
  id: number;
  contact_id: number | null;
  document_type: DocumentType;
  draft: boolean;
  autosaved: boolean;
  number: string | null;
  number_series_id: number | null;
  payment_reference: string | null;
  status: InvoiceStatus;
  issued_on: string;
  taxable_fulfillment_due: string | null;
  due_on: string;
  paid_on: string | null;
  sent_at: string | null;
  viewed_at: string | null;
  cancelled_at: string | null;
  locked_at: string | null;
  deleted_at: string | null;
  payment_method: PaymentMethod;
  custom_payment_method: string | null;
  hide_bank_account: boolean;
  due: number;
  currency: string;
  exchange_rate: string;
  language: DocumentLanguage;
  bank_account_id: number | null;
  bank_account_number: string | null;
  iban: string | null;
  swift_bic: string | null;
  iban_visibility: IbanVisibility;
  order_number: string | null;
  theme: Theme;
  show_already_paid_note: boolean;
  fiscalization: boolean;
  note: string | null;
  footer_note: string | null;
  round_total: boolean;
  vat_price_mode: VatPriceMode;
  transferred_tax_liability: boolean;
  reverse_charge_code?: string | null;
  vat_domestic_rc?: boolean;
  vat_supply_count?: number | null;
  vat_adjustment_notified_on?: string | null;
  vat_turnover_amount?: string | null;
  vat_turnover_class?: VATTurnoverClass | null;
  lines: DocumentLine[];
  line_summaries: LineSummary[];
  supplier: PartySnapshot;
  client: PartySnapshot;
  subtotal: string;
  vat_total: string;
  rounding: string;
  total: string;
  vat_rows: VatRow[];
  vat_rows_after_advances: AdvanceVatRow[] | null;
  paid_amount: string;
  proforma_followup: ProformaFollowup | null;
  proforma_id: number | null;
  settled_by_id: number | null;
  corrected_invoice_id: number | null;
  estimate_id: number | null;
  generator_id: number | null;
  advances: InvoiceAdvance[];
  advances_total: string;
  payable: string;
  remaining: string;
  overpayment: string;
  total_local: string;
  remaining_local: string;
  paid_percent: number;
  token: string;
  private_note: string | null;
  created_at: string;
  updated_at: string;
}

export interface InvoiceView extends Invoice {
  display_status: DisplayStatus;
  overdue_days: number;
  days_until_due: number | null;
  due_is_custom: boolean;
  public_url: string;
}

export interface InvoiceListItem {
  vat_turnover_amount?: string | null;
  id: number;
  document_type: DocumentType;
  number: string | null;
  status: InvoiceStatus;
  display_status: DisplayStatus;
  issued_on: string;
  due_on: string;
  paid_on: string | null;
  overdue_days: number;
  days_until_due: number | null;
  contact_id: number | null;
  client_name: string;
  currency: string;
  subtotal: string;
  vat_total: string;
  total: string;
  total_local: string;
  paid_amount: string;
  paid_percent: number;
  partially_paid: boolean;
  remaining: string;
  unpaid: boolean;
  proforma_id: number | null;
  proforma_followup: ProformaFollowup | null;
  corrected_invoice_id: number | null;
  token: string;
  sent: boolean;
  viewed: boolean;
  locked: boolean;
  actions: InvoiceActions;
  deleted_at: string | null;
  tags?: TagRef[];
  eet_sale?: InvoiceEet;
}

export interface InvoicePayment {
  id: number;
  paid_on: string;
  amount: string;
  payment_reference: string | null;
  bank_account_id: number | null;
  bank_account_name: string | null;
  cash?: boolean;
  unspecified_advance?: boolean;
  tax_document_id: number | null;
  can_issue_tax_document: boolean;
  can_remove: boolean;
}

export interface RelatedInvoice {
  id: number;
  number: string | null;
  document_type: DocumentType;
  issued_on: string;
  total: string;
  currency: string;
  display_status: DisplayStatus;
}

export interface InvoiceActions {
  restore: boolean;
  email: boolean;
  email_kind: EmailKind | null;
  record_payment: boolean;
  edit: boolean;
  lock: boolean;
  unlock: boolean;
  unpay: boolean;
  pay: boolean;
  correct: boolean;
  correct_after_unlock: boolean;
  undo_cancel: boolean;
  cancel: boolean;
  undo_uncollectible: boolean;
  uncollectible: boolean;
  delete: boolean;
}

export interface CorrectionFigures {
  base: string;
  vat: string;
  total: string;
}

export interface CorrectionSummary {
  original_number: string | null;
  original: CorrectionFigures;
  correction: CorrectionFigures;
  after: CorrectionFigures;
}

export interface EInvoiceBlock {
  context?: string;
}

interface ProformaPaymentFields {
  supply_date?: boolean;
  advance_vat_rate?: boolean;
  unspecified_advance?: boolean;
}

export interface InvoiceDetail extends InvoiceView {
  proforma_payment_fields?: Partial<Record<ProformaFollowup, ProformaPaymentFields>>;
  payments: InvoicePayment[];
  related: RelatedInvoice[];
  actions: InvoiceActions;
  correction_summary: CorrectionSummary | null;
  attachments: Attachment[];
  tags: TagRef[];
  eet_sale: InvoiceEet | null;
  eet_payment_available: boolean;
  supply_note: SupplyNote;
}

export interface InvoiceValues {
  eet_transaction_at?: string;
  contact_id: number | null;
  document_type: DocumentType;
  number: string | null;
  number_series_id: number | null;
  issued_on: string;
  taxable_fulfillment_due: string | null;
  due: number;
  due_on: string | null;
  payment_method: PaymentMethod;
  custom_payment_method: string | null;
  hide_bank_account: boolean;
  currency: string;
  exchange_rate: string;
  language: DocumentLanguage;
  bank_account_id: number | null;
  iban_visibility: IbanVisibility;
  order_number: string | null;
  payment_reference: string | null;
  theme: Theme;
  show_already_paid_note: boolean;
  fiscalization: boolean;
  note: string | null;
  footer_note: string | null;
  round_total: boolean;
  vat_price_mode: VatPriceMode;
  transferred_tax_liability: boolean;
  reverse_charge_code?: string | null;
  vat_domestic_rc?: boolean;
  vat_supply_count?: number | null;
  vat_adjustment_notified_on?: string | null;
  vat_turnover_amount?: string | null;
  vat_turnover_class?: VATTurnoverClass | null;
  lines: DocumentLine[];
  proforma_followup: ProformaFollowup;
  proforma_id: number | null;
  settlement: boolean;
  tax_document_ids: number[];
  corrected_invoice_id: number | null;
  estimate_id: number | null;
  generator_id: number | null;
  tags: string[];
  attachments: Attachment[];
}

export interface InvoicePrefill extends InvoiceValues {
  proforma_number: string | null;
  corrected_number: string | null;
}

export interface InvoicePreview {
  subtotal: string;
  vat_total: string;
  rounding: string;
  total: string;
  vat_rows: VatRow[];
  line_amounts: string[];
  transferred_tax_liability: boolean;
  supply_note: SupplyNote;
  due_on: string;
  advances: InvoiceAdvance[];
  advances_total: string;
  payable: string;
  correction_summary: CorrectionSummary | null;
}

export interface UnsettledTaxDocument {
  id: number;
  contact_id: number;
  number: string | null;
  issued_on: string;
  payment_reference: string | null;
  total: string;
  currency: string;
  vat_rows: VatRow[];
}

export interface InventorySuggestion {
  id: number;
  name: string;
  sku: string | null;
  article_number: string | null;
  unit_name: string | null;
  unit_price: string;
  unit_price_defined_for_currency: boolean;
  track_quantity: boolean;
  quantity: string | null;
}

export interface AccountOption {
  id: number;
  name: string;
  currency: string;
  kind: BankAccountKind;
  is_default: boolean;
  number: string | null;
  iban: string | null;
}

export interface PaymentAccount {
  id: number;
  name: string;
  currency: string;
  kind: BankAccountKind;
  number: string | null;
  iban: string | null;
  foreign: boolean;
}

export type ContactOption = DocumentContactOption;

export const InvoiceNextStep = {
  NewInvoice: "new_invoice",
  Payment: "payment",
  Email: "email",
} as const;
export type InvoiceNextStep = (typeof InvoiceNextStep)[keyof typeof InvoiceNextStep];

export interface InvoiceFormProps {
  tags: TagRef[];
  documentTypes: DocumentType[];
  paymentMethods: PaymentMethod[];
  currencies: string[];
  languages: DocumentLanguage[];
  ibanVisibilities: IbanVisibility[];
  vatPriceModes: VatPriceMode[];
  proformaFollowups: ProformaFollowup[];
  nextSteps: InvoiceNextStep[];
  contacts: ContactOption[];
  contactsLimited: boolean;
  bankAccounts: AccountOption[];
  numberSeries: NumberSeriesOption[];
  documentDefaults: DocumentDefaults;
  vatRates: number[];
  preview?: Lookup<InvoicePreview>;
  nextNumber?: Lookup<NumberPreview>;
  exchangeRate?: Lookup<ExchangeRateLookup>;
  unsettledTaxDocuments?: UnsettledTaxDocument[];
  inventorySuggestions?: InventorySuggestion[];
}

export type InvoiceTabs = Record<InvoiceFilter, { count: number; amount: string }>;

export type InvoiceListFilters = ListFilters & {
  filter: InvoiceFilter;
  sort: InvoiceSort;
  order?: SortOrder;
};
