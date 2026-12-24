export const AccountingType = {
  FlatTax: "flat_tax",
  FlatRate: "flat_rate",
  SingleEntry: "single_entry",
  DoubleEntry: "double_entry",
} as const;
export type AccountingType = (typeof AccountingType)[keyof typeof AccountingType];
export const FlatTaxBand = {
  First: "first",
  Second: "second",
  Third: "third",
} as const;
export type FlatTaxBand = (typeof FlatTaxBand)[keyof typeof FlatTaxBand];
export const OssMode = {
  UnderLimit: "under_limit",
  OverLimit: "over_limit",
} as const;
export type OssMode = (typeof OssMode)[keyof typeof OssMode];
export const TaxKind = {
  Social: "social",
  Health: "health",
  IncomeTax: "income_tax",
} as const;
export type TaxKind = (typeof TaxKind)[keyof typeof TaxKind];

export interface TaxReturnDetails {
  first_name?: string | null;
  last_name?: string | null;
  birth_name?: string | null;
  title?: string | null;
  street?: string | null;
  house_number?: string | null;
  orientation_number?: string | null;
  city?: string | null;
  zip?: string | null;
  phone?: string | null;
  email?: string | null;
}

export interface TaxPreparer {
  first_name?: string | null;
  last_name?: string | null;
  phone?: string | null;
}

export interface TaxSettings {
  accounting_type: AccountingType;
  flat_rate: number | null;
  flat_tax_band: FlatTaxBand | null;
  oss_mode: OssMode;
  tax_office: string | null;
  main_activity: string | null;
  data_box_number: string | null;
  nationality: string;
  accounting_software: string | null;
  fiscal_year_start_month: number;
  tax_return_use_billing_details: boolean;
  tax_return_details: TaxReturnDetails;
  tax_preparer: TaxPreparer;
}

export interface TaxAdvance {
  month: number;
  social: string;
  health: string;
  income_tax: string;
  side_activity: boolean;
  inactive?: boolean;
  insured_leave?: boolean;
  health_minimum?: boolean;
  health_advance_waived?: boolean;
  pension_discount?: boolean;
  outside_flat_tax?: boolean;
}

export const TaxFXMethod = { Unspecified: "", Daily: "daily", Uniform: "uniform" } as const;
export type TaxFXMethod = (typeof TaxFXMethod)[keyof typeof TaxFXMethod];
export interface TaxDeductions {
  adjustment_month: number;
  fx_method: TaxFXMethod;
  chosen_social_base: string;
  employment_income: string;
  other_base: string;
  accrual_adjustment: string;
  fx_income_adjustment: string;
  fx_expense_adjustment: string;
  expense_adjustment: string;
  rate_shares?: { rate: number; receipts: string }[];
  student_months: number;
  preschool?: string[];
  registration_credit: boolean;
  gifts: string[];
  mortgages: {
    amount: string;
    months: number;
    paid_months?: number[];
    acquired_after_2021: boolean;
  }[];
  pension: string[];
  life_insurance: string[];
  long_term_care: string[];
  investment: string[];
}

export interface TaxChild {
  months: number;
  handicapped: boolean;
}

export interface TaxYear {
  flat_rates: number[];
  year: number;
  years: number[];
  flat_rate: number | null;
  accounting_type: AccountingType;
  reduced_social_insurance: boolean;
  voluntary_social_insurance: boolean;
  employment_social_base: string;
  eet_off: boolean;
  flat_tax_band: FlatTaxBand | null;
  advances: TaxAdvance[];
  income_tax_months: number[];
  deductions: TaxDeductions;
  apply_basic_discount: boolean;
  spouse_months: number;
  spouse_handicapped_months: number;
  children: TaxChild[];
  details: unknown;
}

export type UnavailableTaxYear = Pick<TaxYear, "year" | "years">;

export interface TaxEstimate {
  mixed_rates?: boolean;
  year: number;
  accounting_type: AccountingType;
  flat_rate: number | null;
  applied_flat_rate: number;
  income: string;
  expenses: string;
  profit: string;
  side_activity: boolean;
  rows: {
    kind: TaxKind;
    due: string;
    paid: string;
    balance: string;
    owed: boolean;
    difference: string;
    underpayment: string;
    underpaid: boolean;
  }[];
}

export const TaxTab = { Advances: "advances", Deductions: "deductions" } as const;
export type TaxTab = (typeof TaxTab)[keyof typeof TaxTab];
