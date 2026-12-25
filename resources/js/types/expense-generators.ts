import type {
  DocumentDefaults,
  DocumentLine,
  ExchangeRateLookup,
  LineSummary,
  PaymentMethod,
  VatPriceMode,
  VatRow,
} from "@/types/documents";
import type {
  EUPurchase,
  ExpenseContactOption,
  ExpenseDocumentType,
  ExpensePreview,
} from "@/types/expenses";
import type { RecurrenceUnit } from "@/types/generators";
import type { InventorySuggestion } from "@/types/invoices";
import type { Lookup } from "@/types/shared";
import type { TagRef } from "@/types/tags";

export interface ExpenseGenerator {
  id: number;
  name: string;
  contact_id: number | null;
  draft: boolean;
  document_type: ExpenseDocumentType;
  original_number: string | null;
  payment_reference: string | null;
  description: string | null;
  start_on: string;
  last_day_in_month: boolean;
  period_count: number;
  period_unit: RecurrenceUnit;
  end_on: string | null;
  due: number;
  remind_due_date: boolean;
  tax_deductible: boolean;
  payment_method: PaymentMethod;
  custom_payment_method: string | null;
  bank_account_number: string | null;
  iban: string | null;
  swift_bic: string | null;
  currency: string;
  exchange_rate: string;
  round_total: boolean;
  rounding: string;
  vat_price_mode: VatPriceMode;
  transferred_tax_liability: boolean;
  reverse_charge_code: string | null;
  eu_purchase?: EUPurchase;
  vat_deduction_percent: number | null;
  lines: DocumentLine[];
  line_summaries: LineSummary[];
  vat_rows: VatRow[];
  tags: string[];
  subtotal: string;
  total: string;
  occurrences: number;
  next_occurrence_on: string | null;
  active: boolean;
  created_at: string;
  updated_at: string;
}

export interface ExpenseGeneratorView extends ExpenseGenerator {
  contact_name: string | null;
}

export type ExpenseGeneratorValues = Omit<
  ExpenseGenerator,
  | "id"
  | "line_summaries"
  | "vat_rows"
  | "rounding"
  | "subtotal"
  | "total"
  | "occurrences"
  | "next_occurrence_on"
  | "created_at"
  | "updated_at"
>;

export interface RecurringExpenseSum {
  count: number;
  net: string;
}

export interface RecurringExpenseStats {
  next_30_days: RecurringExpenseSum;
  rest_of_year: RecurringExpenseSum;
  year: RecurringExpenseSum;
  active: number;
}

export interface ExpenseGeneratorFormProps {
  tags: TagRef[];
  documentTypes: ExpenseDocumentType[];
  paymentMethods: PaymentMethod[];
  currencies: string[];
  vatPriceModes: VatPriceMode[];
  periodUnits: RecurrenceUnit[];
  contacts: ExpenseContactOption[];
  contactsLimited: boolean;
  documentDefaults: DocumentDefaults;
  vatRates: number[];
  preview?: Lookup<ExpensePreview>;
  exchangeRate?: Lookup<ExchangeRateLookup>;
  inventorySuggestions?: InventorySuggestion[];
}
