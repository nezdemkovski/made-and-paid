import type { VatMode } from "@/types/documents";
export const TaxpayerType = {
  NaturalPerson: "natural_person",
  LegalPerson: "legal_person",
} as const;
export type TaxpayerType = (typeof TaxpayerType)[keyof typeof TaxpayerType];
export const VatFileKind = {
  VatReturn: "vat-return",
  ControlStatement: "control-statement",
  RecapitulativeStatement: "recapitulative-statement",
} as const;
export type VatFileKind = (typeof VatFileKind)[keyof typeof VatFileKind];

export const VatDocumentKind = {
  Issued: "issued",
  Received: "received",
} as const;
export type VatDocumentKind = (typeof VatDocumentKind)[keyof typeof VatDocumentKind];

export const VatIssueCode = {
  MissingSupplierVatId: "missing_supplier_vat_id",
  UnknownRate: "unknown_rate",
  RateBeforeChange: "rate_before_change",
  ExemptSupply: "exempt_supply",
  ZeroRatedSupplyAbroad: "zero_rated_supply_abroad",
  ForeignPurchaseWithoutVat: "foreign_purchase_without_vat",
  EuSupplyCodeMissing: "eu_supply_code_missing",
} as const;
export type VatIssueCode = (typeof VatIssueCode)[keyof typeof VatIssueCode];

export const SupplyNote = {
  None: "",
  ReverseCharge: "reverse_charge",
  ExemptEuGoods: "exempt_eu_goods",
  Triangulation: "triangulation",
} as const;
export type SupplyNote = (typeof SupplyNote)[keyof typeof SupplyNote];

export interface VatPeriodIssue {
  code: VatIssueCode;
  omitted: boolean;
  count: number;
  documents: { id: number; kind: VatDocumentKind; number: string }[];
}

export interface VatPeriodSummary {
  year: number;
  month: number | null;
  quarter: number | null;
  from: string;
  to: string;
  code: string;
  documents: number;
  excluded_count: number;
  issues: VatPeriodIssue[];
  output_vat: string;
  deduction: string;
  result: string;
  eu_services: string;
  own_tax: string;
  excess_deduction: string;
  has_recapitulative: boolean;
}

export interface VatYear {
  has_vat_no: boolean;
  year: number;
  vat_mode: VatMode;
  periods: VatPeriodSummary[];
}

export interface VatFilingProfile {
  taxpayer_type: TaxpayerType | null;
  tax_office: string | null;
  tax_office_branch: string | null;
  activity_code: string | null;
  reverse_charge_code: string;
  effective_taxpayer_type: TaxpayerType;
}
