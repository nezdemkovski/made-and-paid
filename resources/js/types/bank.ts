export const BankAccountKind = {
  Bank: "bank",
  Cash: "cash",
} as const;
export type BankAccountKind = (typeof BankAccountKind)[keyof typeof BankAccountKind];
export const BalanceVisibility = {
  DoNotRecord: "do_not_record",
  Owner: "owner",
  Everyone: "everyone",
} as const;
export type BalanceVisibility = (typeof BalanceVisibility)[keyof typeof BalanceVisibility];
export const MovementOrigin = {
  Manual: "manual",
  Payment: "payment",
  Import: "import",
} as const;
export type MovementOrigin = (typeof MovementOrigin)[keyof typeof MovementOrigin];
export const PairingState = {
  None: "none",
  Paired: "paired",
  Unpaired: "unpaired",
  Dismissed: "dismissed",
} as const;
export type PairingState = (typeof PairingState)[keyof typeof PairingState];
export const StatementFormat = {
  Csv: "csv",
  Gpc: "gpc",
  CAMT: "camt.053",
  MT940: "mt940",
} as const;
export type StatementFormat = (typeof StatementFormat)[keyof typeof StatementFormat];
export const PaymentDocumentType = {
  Invoice: "invoice",
  Expense: "expense",
} as const;
export type PaymentDocumentType = (typeof PaymentDocumentType)[keyof typeof PaymentDocumentType];

export interface LedgerAccount {
  id: number;
  name: string;
  number: string | null;
  iban: string | null;
  swift_bic: string | null;
  currency: string;
  is_default: boolean;
  kind: BankAccountKind;
  initial_balance: string;
  balance_visibility: BalanceVisibility;
  pairing: boolean;
  expense_pairing: boolean;
  payment_adjustment: boolean;
  active: boolean;
  created_at: string;
  updated_at: string;
  balance: string;
  movement_count: number;
  currency_locked: boolean;
  deletable: boolean;
}

export interface Movement {
  id: number;
  bank_account_id: number;
  bank_account_name: string;
  kind: BankAccountKind;
  currency: string;
  origin: MovementOrigin;
  paid_on: string;
  amount: string;
  payment_reference: string | null;
  note: string | null;
  counterparty: string | null;
  counterparty_account: string | null;
  pairing_state: PairingState;
  unpaired: boolean;
  contact_id: number | null;
  contact_name: string | null;
  document: { type: PaymentDocumentType; id: number; number: string } | null;
}

export interface PairingCandidate {
  type: PaymentDocumentType;
  id: number;
  number: string;
  counterparty: string;
  payment_reference: string | null;
  total: string;
  remaining: string;
  currency: string;
  due_on: string | null;
  exact: boolean;
}

export interface StatementColumns {
  date_column?: number;
  amount_column?: number;
  credit_column?: number;
  debit_column?: number;
  payment_reference_column?: number;
  counterparty_column?: number;
  counterparty_account_column?: number;
  note_column?: number;
  external_id_column?: number;
}

export interface StatementLine {
  paid_on: string;
  amount: string;
  payment_reference: string | null;
  counterparty: string | null;
  counterparty_account: string | null;
  note: string | null;
}

export interface StatementPreview {
  format: StatementFormat;
  headers: string[];
  rows: string[][];
  columns: StatementColumns;
  lines: StatementLine[];
  line_count: number;
}
