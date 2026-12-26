import type { ExpenseView } from "@/types/expenses";
import type { InvoiceListItem } from "@/types/invoices";
import type { Paginator } from "@/types/shared";
import type { TagRef } from "@/types/tags";

export const ReportBasis = {
  Issued: "issued",
  Taxable: "taxable",
  Paid: "paid",
  Cashflow: "cashflow",
} as const;
export type ReportBasis = (typeof ReportBasis)[keyof typeof ReportBasis];
export const GoalBasis = {
  Issued: "issued",
  Taxable: "taxable",
  Paid: "paid",
} as const;
export type GoalBasis = (typeof GoalBasis)[keyof typeof GoalBasis];
export const ReportPeriod = {
  Months: "months",
  Quarters: "quarters",
  Years: "years",
} as const;
export type ReportPeriod = (typeof ReportPeriod)[keyof typeof ReportPeriod];
export const ReportVat = {
  WithoutVat: "without_vat",
  WithVat: "with_vat",
  VatOnly: "vat_only",
} as const;
export type ReportVat = (typeof ReportVat)[keyof typeof ReportVat];
export const RankingKind = {
  Customers: "customers",
  Debtors: "debtors",
  Suppliers: "suppliers",
  Creditors: "creditors",
} as const;
export type RankingKind = (typeof RankingKind)[keyof typeof RankingKind];
export const VatThresholdList = {
  TotalInvoices: "total_invoices",
  Unreviewed: "unreviewed",
  CurrentPeriod: "current_period",
} as const;
export type VatThresholdList = (typeof VatThresholdList)[keyof typeof VatThresholdList];

export interface ReportFilters {
  year: number;
  period: ReportPeriod;
  basis: ReportBasis;
  vat: ReportVat;
}

export interface ReportRow {
  key: string;
  income: string;
  expenses: string;
  result: string;
  prev_income: string;
  prev_expenses: string;
  prev_result: string;
  income_yoy: string | null;
  expenses_yoy: string | null;
  result_yoy: string | null;
}

interface TurnoverAdjustment {
  amount: string;
  note: string;
}
export interface Turnover {
  adjustment_available: boolean;
  adjustment?: TurnoverAdjustment;
  confirmed: string;
  provisional: string;
  unreviewed: string;
  unreviewed_count: number;
  amount: string;
  exceeded: boolean;
  share: string;
  total: string;
  reverse_charge: string;
  abroad: string;
  limit: string;
  hard_limit: string;
}

export interface YearReport extends ReportFilters {
  vat_payer: boolean;
  rows: ReportRow[];
  headline: PeriodTotals;
  totals: ReportRow;
  turnover?: Turnover;
}

export interface PeriodTotals {
  income: string;
  expenses: string;
  result: string;
}

export interface TagSum {
  tag_id: number | null;
  name: string | null;
  color: string | null;
  income: string;
  expenses: string;
  income_share: string;
  expense_share: string;
}

export interface PeriodReport extends ReportFilters {
  no: number;
  key: string;
  from: string;
  to: string;
  totals: PeriodTotals;
  tags: TagSum[];
  history: (PeriodTotals & { year: number; key: string })[];
}

export interface RankingRow {
  contact_id: number | null;
  name: string;
  amount: string;
  count: number;
}

export interface Rankings {
  year: number;
  customers: RankingRow[];
  debtors: RankingRow[];
  suppliers: RankingRow[];
  creditors: RankingRow[];
}

export interface Ranking {
  year: number;
  kind: RankingKind;
  only: boolean;
  rows: RankingRow[];
}

export interface GoalMonth {
  month: number;
  incomes: string;
  expenses: string;
  note: string | null;
  actual_income: string;
  actual_expenses: string;
}

export interface GoalRow {
  plan: string;
  actual: string;
  difference: string;
  fulfilment: string | null;
  behind: boolean;
}

export interface GoalSeries {
  months: GoalRow[];
  total: GoalRow;
}

export interface Goals {
  year: number;
  basis: GoalBasis;
  planned: boolean;
  months: GoalMonth[];
  series: { invoices: GoalSeries; expenses: GoalSeries; profits: GoalSeries };
}

export interface GoalPlan {
  month: number;
  incomes: string;
  expenses: string;
}

export interface ReportSettings {
  goal_basis: GoalBasis;
  business_start_year?: number | null;
  vat_turnover_limit?: string;
  vat_turnover_hard_limit?: string;
}

export interface VatThresholdInvoices {
  adjustment_available: boolean;
  adjustment?: TurnoverAdjustment;
  year: number;
  list: VatThresholdList;
  invoices: Paginator<InvoiceListItem>;
  total: string;
}

export interface TagReportMonth {
  key: string;
  label: string;
  income: string;
  expenses: string;
  profit: string;
}

export interface TagReportDocument {
  kind: ReportEntryKind;
  id: number;
  date: string;
  amount_local: string;
}

export interface TagReport extends ReportFilters {
  tag: TagRef | null;
  months: TagReportMonth[];
  totals: PeriodTotals;
  tags: TagSum[];
  documents: TagReportDocument[];
  invoices: InvoiceListItem[];
  expenses: ExpenseView[];
}

export interface TagReportFilters extends ReportFilters {
  tag?: string;
}

export const ReportEntryKind = {
  Invoice: "invoice",
  Expense: "expense",
} as const;
export type ReportEntryKind = (typeof ReportEntryKind)[keyof typeof ReportEntryKind];

export const GoalTab = { Invoices: "invoices", Expenses: "expenses", Profits: "profits" } as const;
export type GoalTab = (typeof GoalTab)[keyof typeof GoalTab];
