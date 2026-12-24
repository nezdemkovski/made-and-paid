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
  EuCreditReview: "eu_credit_review",
  MixedTreatments: "mixed_zero_treatments",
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
  ExemptExportGoods: "exempt_export_goods",
  ExemptMixedGoods: "exempt_mixed_goods",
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

type VatRestriction = keyof typeof import("@/i18n/locales/en/vat.json").restrictions;

export interface VatPeriodSummary {
  group_quarter: number;
  can_supplement: boolean;
  supplement: {
    import_standard_base: string;
    import_standard_tax: string;
    import_reduced_base: string;
    import_reduced_tax: string;
    vehicle_base: string;
    vehicle_tax: string;
    additional_tax: string;
    customs_base: string;
    customs_claim: string;
    standard_base: string;
    standard_claim: string;
    reduced_base: string;
    reduced_claim: string;
    correction: string;
    asset_change: string;
  } | null;
  review_adjustment_only: boolean;
  review_empty_return: boolean;
  review_negative_tie: boolean;
  year: number;
  month: number | null;
  quarter: number | null;
  from: string;
  to: string;
  code: string;
  documents: number;
  excluded_count: number;
  issues: VatPeriodIssue[];
  settlement: {
    coefficient: string;
    previous_base: string;
    previous_claim: string;
    adjustment: string;
  } | null;
  settlement_change: string;
  can_settle: boolean;
  traveller_refunds: string;
  refund_line: string;
  can_record_refunds: boolean;
  output_vat: string;
  deduction: string;
  result: string;
  eu_services: string;
  own_tax: string;
  excess_deduction: string;
  recap_reviews:
    | { missing_notification: boolean; row: number; code: string; count: number; value: string }[]
    | null;
  has_recapitulative: boolean;
  restrictions: Partial<Record<VatFileKind, VatRestriction>>;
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
