import type {
  DocumentDefaults,
  DocumentLine,
  ExchangeRateLookup,
  DocumentLanguage,
  LineSummary,
  PaymentMethod,
  Theme,
  VatPriceMode,
} from "@/types/documents";
import type {
  AccountOption,
  ContactOption,
  DocumentType,
  IbanVisibility,
  InventorySuggestion,
  InvoicePreview,
  InvoiceValues,
} from "@/types/invoices";
import type { Lookup } from "@/types/shared";

export const RecurrenceUnit = {
  Day: "day",
  Month: "month",
} as const;
export type RecurrenceUnit = (typeof RecurrenceUnit)[keyof typeof RecurrenceUnit];
export const GeneratorState = {
  Active: "active",
  Paused: "paused",
  Finished: "finished",
} as const;
export type GeneratorState = (typeof GeneratorState)[keyof typeof GeneratorState];

export interface Generator {
  id: number;
  name: string;
  contact_id: number | null;
  document_type: DocumentType;
  payment_method: PaymentMethod;
  custom_payment_method: string | null;
  hide_bank_account: boolean;
  due: number;
  currency: string;
  exchange_rate: string;
  language: DocumentLanguage;
  bank_account_id: number | null;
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
  reverse_charge_code: string | null;
  lines: DocumentLine[];
  line_summaries: LineSummary[];
  subtotal: string;
  total: string;
  recurring: boolean;
  start_on: string | null;
  next_occurrence_on: string | null;
  end_on: string | null;
  active: boolean;
  period_unit: RecurrenceUnit;
  period_count: number;
  last_day_in_month: boolean;
  send_email: boolean;
  tax_date_at_end_of_last_month: boolean;
  created_at: string;
  updated_at: string;
}

export interface GeneratorView extends Generator {
  contact_name: string | null;
  state: GeneratorState | null;
  line_amounts: string[];
}

export interface RecurringInvoiceSum {
  count: number;
  net: string;
  gross: string;
}

export interface RecurringInvoiceStats {
  next_30_days: RecurringInvoiceSum;
  rest_of_year: RecurringInvoiceSum;
  year: RecurringInvoiceSum;
  active: number;
  months: { month: string; net: string }[];
}

export interface GeneratorFormProps {
  documentTypes: DocumentType[];
  paymentMethods: PaymentMethod[];
  currencies: string[];
  languages: DocumentLanguage[];
  ibanVisibilities: IbanVisibility[];
  vatPriceModes: VatPriceMode[];
  periodUnits: RecurrenceUnit[];
  contacts: ContactOption[];
  contactsLimited: boolean;
  bankAccounts: AccountOption[];
  documentDefaults: DocumentDefaults;
  vatRates: number[];
  preview?: Lookup<InvoicePreview>;
  exchangeRate?: Lookup<ExchangeRateLookup>;
  inventorySuggestions?: InventorySuggestion[];
}

export interface GeneratorValues extends InvoiceValues {
  name: string;
  recurring: boolean;
  start_on: string;
  period_unit: RecurrenceUnit;
  period_count: number;
  last_day_in_month: boolean;
  end_on: string | null;
  send_email: boolean;
  tax_date_at_end_of_last_month: boolean;
}
