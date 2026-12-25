export const EUPurchase = { Unclassified: "", Goods: "goods", Service: "service" } as const;
export type EUPurchase = (typeof EUPurchase)[keyof typeof EUPurchase];

import type {
  Attachment,
  DocumentContactOption,
  DocumentDefaults,
  DocumentLine,
  ExchangeRateLookup,
  LineSummary,
  NumberPreview,
  NumberSeriesOption,
  PartySnapshot,
  PaymentMethod,
  VatPriceMode,
  VatRow,
} from "@/types/documents";
import type { InboxFile } from "@/types/inbox";
import type { InventorySuggestion, PaymentAccount } from "@/types/invoices";
import type { Lookup, SummaryCard } from "@/types/shared";
import type { TagRef } from "@/types/tags";

export const ExpenseStatus = {
  Open: "open",
  Paid: "paid",
} as const;
export type ExpenseStatus = (typeof ExpenseStatus)[keyof typeof ExpenseStatus];
export const ExpenseDisplayStatus = {
  Open: "open",
  Overdue: "overdue",
  Paid: "paid",
} as const;
export type ExpenseDisplayStatus = (typeof ExpenseDisplayStatus)[keyof typeof ExpenseDisplayStatus];
export const ExpenseDocumentType = {
  Invoice: "invoice",
  Bill: "bill",
  Other: "other",
} as const;
export type ExpenseDocumentType = (typeof ExpenseDocumentType)[keyof typeof ExpenseDocumentType];
export const ExpenseFilter = {
  All: "all",
  ThisMonth: "this_month",
  LastMonth: "last_month",
  Unpaid: "unpaid",
  Overdue: "overdue",
  Unlocked: "unlocked",
  Paid: "paid",
} as const;
export type ExpenseFilter = (typeof ExpenseFilter)[keyof typeof ExpenseFilter];
export const ExpenseSort = {
  IssuedOn: "issued_on",
  ReceivedOn: "received_on",
  TaxableFulfillmentDue: "taxable_fulfillment_due",
  PaidOn: "paid_on",
  DueOn: "due_on",
  Number: "number",
} as const;
export type ExpenseSort = (typeof ExpenseSort)[keyof typeof ExpenseSort];

export interface Expense {
  id: number;
  contact_id: number | null;
  draft: boolean;
  generator_id: number | null;
  number: string | null;
  number_series_id: number | null;
  original_number: string | null;
  payment_reference: string | null;
  description: string | null;
  status: ExpenseStatus;
  document_type: ExpenseDocumentType;
  issued_on: string;
  received_on: string | null;
  taxable_fulfillment_due: string | null;
  due_on: string | null;
  paid_on: string | null;
  payment_method: PaymentMethod;
  custom_payment_method: string | null;
  remind_due_date: boolean;
  tax_deductible: boolean;
  income_tax_cost?: string | null;
  bank_account_number: string | null;
  iban: string | null;
  swift_bic: string | null;
  currency: string;
  exchange_rate: string;
  round_total: boolean;
  vat_price_mode: VatPriceMode;
  transferred_tax_liability: boolean;
  reverse_charge_code?: string | null;
  eu_purchase?: EUPurchase;
  vat_special_service?: boolean;
  vat_car_limit?: boolean;
  vat_car_used_on?: string | null;
  vat_coefficient?: number | null;
  vat_deduction_percent?: number | null;
  supplier: PartySnapshot | null;
  lines: DocumentLine[];
  line_summaries: LineSummary[];
  rounding: string;
  subtotal: string;
  vat_total: string;
  total: string;
  paid_amount: string;
  vat_rows: VatRow[];
  remaining: string;
  total_local: string;
  remaining_local: string;
  private_note: string | null;
  locked_at: string | null;
  deleted_at: string | null;
  created_at: string;
  updated_at: string;
}

export interface ExpenseActions {
  edit: boolean;
  delete: boolean;
  lock: boolean;
  unlock: boolean;
  record_payment: boolean;
  pay: boolean;
  unpay: boolean;
}

export interface ExpenseView extends Expense {
  display_status: ExpenseDisplayStatus;
  supplier_name: string;
  actions: ExpenseActions;
  tags?: TagRef[];
}

export interface ExpensePayment {
  id: number;
  paid_on: string;
  amount: string;
  payment_reference: string | null;
  bank_account_id: number | null;
  bank_account_name: string | null;
  cash?: boolean;
}

export interface ExpenseDetail extends ExpenseView {
  created_by_name: string | null;
  payments: ExpensePayment[];
  payment_accounts: PaymentAccount[];
  payment_bank_account_id: number | null;
  attachments: Attachment[];
  tags: TagRef[];
}

export interface ExpenseSummary {
  all: SummaryCard;
  this_month: SummaryCard;
  last_month: SummaryCard;
  unpaid: SummaryCard;
  overdue: SummaryCard;
  unlocked: SummaryCard;
  paid: SummaryCard;
  months: { current: string; previous: string };
}

export interface ExpenseMonth {
  value: string;
  year: number;
  no: number;
  from: string;
  to: string;
  previous: string;
  next: string;
}

export interface ExpenseValues {
  contact_id: number | null;
  number: string | null;
  number_series_id: number | null;
  document_type: ExpenseDocumentType;
  original_number: string | null;
  payment_reference: string | null;
  description: string | null;
  issued_on: string;
  received_on: string | null;
  taxable_fulfillment_due: string | null;
  due_on: string | null;
  payment_method: PaymentMethod;
  custom_payment_method: string | null;
  remind_due_date: boolean;
  tax_deductible: boolean;
  income_tax_cost?: string | null;
  bank_account_number: string | null;
  iban: string | null;
  swift_bic: string | null;
  currency: string;
  exchange_rate: string;
  round_total: boolean;
  vat_price_mode: VatPriceMode;
  transferred_tax_liability: boolean;
  reverse_charge_code?: string | null;
  eu_purchase?: EUPurchase;
  vat_special_service?: boolean;
  vat_car_limit?: boolean;
  vat_car_used_on?: string | null;
  vat_coefficient?: number | null;
  vat_deduction_percent?: number | null;
  private_note: string | null;
  lines: DocumentLine[];
  tags: string[];
  attachments: Attachment[];
  inbox_file_id: number | null;
}

export interface ExpensePrefill extends ExpenseValues {
  duplicate_number: string | null;
  inbox_file: InboxFile | null;
  isdoc: IsdocTotals | null;
  suggested_supplier:
    | (Pick<DocumentContactOption, "name" | "type" | "country"> &
        Partial<Pick<DocumentContactOption, "identities" | "vat_no" | "street" | "city" | "zip">>)
    | null;
}

export type IsdocTotals = {
  currency: string;
  total: string | null;
  vat_total: string | null;
};

export interface ExpensePreview {
  isdoc_mismatch: boolean;
  rounding: string;
  subtotal: string;
  vat_total: string;
  total: string;
  vat_rows: VatRow[];
  line_amounts: string[];
  transferred_tax_liability: boolean;
  vat_price_mode: VatPriceMode;
}

export interface ExpenseHints {
  previous_number: string | null;
  same_original_number: string | null;
}

export type ExpenseContactOption = DocumentContactOption;

export interface ExpenseFormProps {
  tags: TagRef[];
  documentTypes: ExpenseDocumentType[];
  paymentMethods: PaymentMethod[];
  currencies: string[];
  vatPriceModes: VatPriceMode[];
  contacts: ExpenseContactOption[];
  contactsLimited: boolean;
  numberSeries: NumberSeriesOption[];
  documentDefaults: DocumentDefaults;
  vatRates: number[];
  preview?: Lookup<ExpensePreview>;
  nextNumber?: Lookup<NumberPreview>;
  exchangeRate?: Lookup<ExchangeRateLookup>;
  inventorySuggestions?: InventorySuggestion[];
  hints?: ExpenseHints;
}
