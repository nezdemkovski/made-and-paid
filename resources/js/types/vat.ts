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

export interface VatPeriodSummary {
  year: number;
  month: number | null;
  quarter: number | null;
  from: string;
  to: string;
  code: string;
  documents: number;
  excluded_count: number;
  excluded_expenses: { id: number; number: string }[];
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
