import type { EetCertificateWarning } from "@/types/eet";
import type { RecentDraft } from "./drafts";
import type { BankAccountKind } from "@/types/bank";
import type { InvoiceListItem } from "@/types/invoices";
import type { ReportPeriod, Turnover } from "@/types/reports";
import type { TaxEstimate, UnavailableTaxYear } from "@/types/taxes";
import type { TodoCounts } from "@/types/todos";

export const DashboardPanel = {
  Drafts: "drafts",
  QuickLinks: "quick_links",
  Chart: "chart",
  UnpaidInvoicesAndExpenses: "unpaid_invoices_and_expenses",
  VatTurnover: "vat_turnover",
  TaxOverview: "tax_overview",
  BankAccountBalances: "bank_account_balances",
  Todos: "todos",
  LatestInvoices: "latest_invoices",
  ExpectedCashflow: "expected_cashflow",
} as const;
export type DashboardPanel = (typeof DashboardPanel)[keyof typeof DashboardPanel];
export const DashboardChart = {
  IssuedOn: "issued_on",
  TaxableFulfillmentDue: "taxable_fulfillment_due",
  PaidOn: "paid_on",
  Cashflow: "cashflow",
  IssuedOnWithUnpaid: "issued_on_with_unpaid",
} as const;
export type DashboardChart = (typeof DashboardChart)[keyof typeof DashboardChart];

export type DashboardLink = { href: string; label?: string };

export interface DashboardWidget {
  links?: DashboardLink[];
  cell?: DashboardCell;
  content: DashboardPanel;
  variant?: DashboardChart;
}

export interface DashboardLayout {
  widgets: DashboardWidget[];
  custom: boolean;
}

export interface DashboardBucket {
  key: string;
  income: string;
  expenses: string;
  profit: string;
  unpaid: string;
}

export interface DashboardChartData {
  variant: DashboardChart;
  period: ReportPeriod;
  buckets: DashboardBucket[];
}

export interface OwedSums {
  unpaid: string;
  unpaid_count: number;
  overdue: string;
  overdue_count: number;
}

export interface UnpaidOverview {
  invoices: OwedSums | null;
  refunds: OwedSums | null;
  expenses: OwedSums | null;
}

export interface BankBalance {
  id: number;
  name: string;
  currency: string;
  kind: BankAccountKind;
  balance: string;
  updated_at: string;
}

export interface Flow {
  from?: string;
  to?: string;
  income: string;
  expenses: string;
  net: string;
}

export interface CashflowForecast {
  from: string;
  to: string;
  overdue: Flow;
  weeks: Flow[];
  totals: Flow;
  recurring_count: number;
  recurring_expense_count: number;
  recurring_foreign: boolean;
}

export const WidgetSize = { Small: "small", Medium: "medium", Large: "large" } as const;
export type WidgetSize = (typeof WidgetSize)[keyof typeof WidgetSize];
export type WidgetSizes = Record<WidgetSize, { w: number; h: number; mobileRows: number }>;
export type WidgetCatalog = Record<DashboardPanel, WidgetSizes>;

export type ChartField = `chart_${DashboardChart}`;
export interface PanelData extends Partial<Record<ChartField, DashboardChartData>> {
  recentDrafts?: RecentDraft[];
  unpaid?: UnpaidOverview;
  vatTurnover?: Turnover;
  taxOverview?: TaxEstimate | UnavailableTaxYear;
  bankBalances?: BankBalance[];
  latestInvoices?: InvoiceListItem[];
  cashflow?: CashflowForecast;
  todoCounts?: TodoCounts;
}

export interface DashboardProps extends PanelData {
  widgetSizes: WidgetCatalog;
  defaultWidgets?: DashboardWidget[];
  panelPreview?: PanelData;
  layout: DashboardLayout;
  periods: ReportPeriod[];
  panelOptions: DashboardPanel[];
  chartVariants: DashboardChart[];
  goalYear: number;
  eetCertificate: EetCertificateWarning | null;
}
export type DashboardCell = { x: number; y: number; w: number; h: number };
