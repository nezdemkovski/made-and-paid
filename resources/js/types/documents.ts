import type { DocumentTag } from "@/i18n/languages.gen";
import type { ContactType } from "@/types/contacts";
import type { Identity } from "@/lib/identities";

export type DocumentLanguage = DocumentTag;
export const VatPriceMode = {
  WithoutVat: "without_vat",
  FromTotalWithVat: "from_total_with_vat",
} as const;
export type VatPriceMode = (typeof VatPriceMode)[keyof typeof VatPriceMode];
export const PaymentMethod = {
  Bank: "bank",
  Card: "card",
  Cash: "cash",
  Cod: "cod",
  Custom: "custom",
} as const;
export type PaymentMethod = (typeof PaymentMethod)[keyof typeof PaymentMethod];
export type Theme = string;
export interface ThemeDesign {
  value: Theme;
  name: string;
  color: string;
  cover: boolean;
  footerSupplier: boolean;
  sample: string;
}
export const NumberSeriesType = {
  Invoice: "invoice",
  Proforma: "proforma",
  TaxDocument: "tax_document",
  Estimate: "estimate",
  Expense: "expense",
} as const;
export type NumberSeriesType = (typeof NumberSeriesType)[keyof typeof NumberSeriesType];

export const VatTreatment = {
  ExemptWithoutDeduction: "exempt-without-deduction",
  Export: "export",
  IntraCommunity: "intra-community",
} as const;
export type VatTreatment = (typeof VatTreatment)[keyof typeof VatTreatment];

export interface DocumentLine {
  id?: string;
  name: string;
  quantity: string;
  unit_name: string;
  unit_price: string;
  vat_rate: string;
  outside_vat?: boolean;
  vat_treatment?: VatTreatment;
  vat_rc_code?: string;
  acquisition_cost?: string;
  inventory_item_id?: number;
}

export interface PartySnapshot {
  name: string;
  street: string | null;
  city: string | null;
  zip: string | null;
  country: string | null;
  identities?: Identity[];
  vat_no: string | null;
  email?: string;
  phone?: string;
  web?: string;
  full_name?: string;
  vat_payer: boolean;
  vat_mode?: string;
}

export interface VatRow {
  rate: string;
  base: string;
  vat: string;
  total: string;
  base_local: string;
  vat_local: string;
}

export interface LineSummary {
  amount: string;
  base: string;
  net_unit_price: string;
  with_vat: string;
}

export interface NumberSeries {
  id: number;
  type: NumberSeriesType;
  format: string;
  is_default: boolean;
  created_at: string;
  updated_at: string;
}

export interface NumberPreview {
  number: string;
  payment_reference: string;
  series_id: number;
}

export interface Attachment {
  structured?: boolean;
  id: number;
  name: string;
  mime_type: string;
  size: number;
}

export const VatMode = {
  NonVatPayer: "non_vat_payer",
  IdentifiedPerson: "identified_person",
  VatPayer: "vat_payer",
} as const;
export type VatMode = (typeof VatMode)[keyof typeof VatMode];

export interface DocumentDefaults {
  vat_car_period?: { from: string; to: string };
  vat_payer: boolean;
  vat_mode: VatMode;
  can_reverse_charge: boolean;
  charges_vat: boolean;
  unit_name: string;
  vat_rate: number;
  fiscalization: boolean;
}

export interface DocumentContactOption {
  id: number;
  name: string;
  type: ContactType;
  street: string | null;
  city: string | null;
  zip: string | null;
  country: string;
  identities: Identity[];
  vat_no: string | null;
  due: number | null;
  currency: string | null;
  language: DocumentLanguage | null;
}

export interface NumberSeriesOption extends NumberSeries {
  first: string;
  next: string | null;
}

export interface ExchangeRateLookup {
  currency: string;
  rate: string | null;
  fixed: boolean;
  published_on?: string;
}

export interface CashVoucher {
  language: DocumentLanguage;
  amount: string;
  currency: string;
  amount_in_words: string;
  date: string;
  issuer: PartySnapshot;
  stamp: string | null;
}

export const DocumentDialog = { Payment: "payment", Email: "email" } as const;
export type DocumentDialog = (typeof DocumentDialog)[keyof typeof DocumentDialog];
