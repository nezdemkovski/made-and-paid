import type { DocumentType } from "@/types/invoices";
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
  VatPriceMode,
  VatRow,
} from "@/types/documents";
import type { Lookup, SummaryCard } from "@/types/shared";
import type { TagRef } from "@/types/tags";

export const EstimateStatus = {
  Open: "open",
  Ordered: "ordered",
  Invoiced: "invoiced",
  Rejected: "rejected",
} as const;
export type EstimateStatus = (typeof EstimateStatus)[keyof typeof EstimateStatus];
export const EstimateDisplayStatus = {
  Draft: "draft",
  Open: "open",
  Sent: "sent",
  Ordered: "ordered",
  Invoiced: "invoiced",
  Expired: "expired",
  Rejected: "rejected",
} as const;
export type EstimateDisplayStatus =
  (typeof EstimateDisplayStatus)[keyof typeof EstimateDisplayStatus];
export const EstimateDocumentType = {
  Estimate: "estimate",
  Quote: "quote",
} as const;
export type EstimateDocumentType = (typeof EstimateDocumentType)[keyof typeof EstimateDocumentType];

export interface Estimate {
  id: number;
  contact_id: number | null;
  draft: boolean;
  autosaved: boolean;
  number: string | null;
  number_series_id: number | null;
  status: EstimateStatus;
  document_type: EstimateDocumentType;
  issued_on: string;
  expires_on: string;
  sent_at: string | null;
  ordered_at: string | null;
  rejected_at: string | null;
  invoiced_at: string | null;
  viewed_at: string | null;
  invoice_id: number | null;
  deal_id: number | null;
  currency: string;
  exchange_rate: string;
  language: DocumentLanguage;
  order_number: string | null;
  note: string | null;
  footer_note: string | null;
  round_total: boolean;
  vat_price_mode: VatPriceMode;
  lines: DocumentLine[];
  line_summaries: LineSummary[];
  supplier: PartySnapshot;
  client: PartySnapshot;
  subtotal: string;
  vat_total: string;
  rounding: string;
  total: string;
  total_local: string;
  vat_rows: VatRow[];
  token: string;
  private_note: string | null;
  deleted_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface EstimateActions {
  mark_as_sent: boolean;
  order: boolean;
  cancel_order: boolean;
  reject: boolean;
  undo_reject: boolean;
  email: boolean;
  invoice: boolean;
}

export interface EstimateView extends Estimate {
  display_status: EstimateDisplayStatus;
  status_date: string;
  actions: EstimateActions;
  public_url: string;
}

export const EstimateFilter = {
  All: "all",
  Active: "active",
  Ordered: "ordered",
  Invoiced: "invoiced",
  Expired: "expired",
  Rejected: "rejected",
} as const;
export type EstimateFilter = (typeof EstimateFilter)[keyof typeof EstimateFilter];
export const EstimateSort = {
  Issued: "issued",
  Expires: "expires",
  Number: "number",
} as const;
export type EstimateSort = (typeof EstimateSort)[keyof typeof EstimateSort];

export interface EstimateListItem {
  id: number;
  number: string | null;
  status: EstimateStatus;
  display_status: EstimateDisplayStatus;
  document_type: EstimateDocumentType;
  issued_on: string;
  expires_on: string;
  status_date: string;
  viewed: boolean;
  contact_id: number | null;
  client_name: string;
  currency: string;
  total: string;
  invoice_id: number | null;
  token: string;
  actions: EstimateActions;
  deleted_at: string | null;
  tags?: TagRef[];
}

export interface EstimateSummary {
  all: SummaryCard;
  active: SummaryCard;
  ordered: SummaryCard;
  invoiced: SummaryCard;
  expired: SummaryCard;
  rejected: SummaryCard;
  drafts: { count: number };
}

export interface EstimateRelatedDocument {
  id: number;
  number: string | null;
  document_type: DocumentType;
  issued_on: string;
  description: string;
  subtotal: string;
  total: string;
  currency: string;
}

export interface EstimateDetail extends EstimateView {
  invoice_number: string | null;
  invoice_document_type: DocumentType | null;
  related: EstimateRelatedDocument[];
  attachments: Attachment[];
  tags: TagRef[];
}

export interface EstimateValues {
  contact_id: number | null;
  deal_id: number | null;
  document_type: EstimateDocumentType;
  number: string | null;
  number_series_id: number | null;
  issued_on: string;
  expires_on?: string;
  currency: string;
  exchange_rate: string;
  language: DocumentLanguage;
  order_number: string | null;
  note: string | null;
  footer_note: string | null;
  round_total: boolean;
  vat_price_mode: VatPriceMode;
  lines: DocumentLine[];
  tags: string[];
  attachments: Attachment[];
}

export interface EstimatePreview {
  subtotal: string;
  vat_total: string;
  rounding: string;
  total: string;
  vat_rows: VatRow[];
  line_amounts: string[];
  expires_on: string;
}

export type EstimateContactOption = DocumentContactOption;

export interface EstimateFormProps {
  tags: TagRef[];
  documentTypes: EstimateDocumentType[];
  currencies: string[];
  languages: DocumentLanguage[];
  vatPriceModes: VatPriceMode[];
  contacts: EstimateContactOption[];
  contactsLimited: boolean;
  numberSeries: NumberSeriesOption[];
  documentDefaults: DocumentDefaults;
  vatRates: number[];
  preview?: Lookup<EstimatePreview>;
  nextNumber?: Lookup<NumberPreview>;
  exchangeRate?: Lookup<ExchangeRateLookup>;
}
