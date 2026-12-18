import type { Movement } from "@/types/bank";

export const PaymentDirection = {
  Incoming: "incoming",
  Outgoing: "outgoing",
} as const;
export type PaymentDirection = (typeof PaymentDirection)[keyof typeof PaymentDirection];

export const TodoKind = {
  UnpairedPayment: "unpaired_payment",
  ExpenseDue: "expense_due",
  InvoiceOverdue: "invoice_overdue",
  ProformaPaid: "proforma_paid",
  RecurringExpense: "recurring_expense",
  DealNextStep: "deal_next_step",
  EetSaleRejected: "eet_sale_rejected",
  EetCertificate: "eet_certificate",
  EetSaleUnsent: "eet_sale_unsent",
} as const;
export type TodoKind = (typeof TodoKind)[keyof typeof TodoKind];
export const TodoCategory = {
  UnpairedPayments: "unpaired_payments",
  Reminders: "reminders",
  Others: "others",
} as const;
export type TodoCategory = (typeof TodoCategory)[keyof typeof TodoCategory];
export const TodoCompletion = {
  Open: "open",
  Completed: "completed",
} as const;
export type TodoCompletion = (typeof TodoCompletion)[keyof typeof TodoCompletion];

export interface TodoView {
  can_resolve: boolean;
  id: number;
  kind: TodoKind;
  category: TodoCategory;
  detail: string | null;
  created_as: TodoCreatedAs | null;
  created_at: string;
  resolved_at: string | null;
  movement: Movement | null;
  invoice_id: number | null;
  invoice_number: string | null;
  expense_id: number | null;
  expense_number: string | null;
  counterparty: string | null;
  due_on: string | null;
  amount: string | null;
  currency: string | null;
  expense_generator_id: number | null;
  expense_generator_name: string | null;
  deal_id: number | null;
  deal_name: string | null;
  step_name: string | null;
}

export interface TodoSummary {
  all: number;
  unpaired_payments: number;
  unpaired_incoming: number;
  unpaired_outgoing: number;
  reminders: number;
  others: number;
}

export interface TodoBadge {
  all: number;
}

export interface TodoCounts {
  unpaired_payments: number;
  reminders: number;
  others: number;
}

export interface TodoFilters {
  category?: TodoCategory;
  direction?: PaymentDirection;
  completion?: TodoCompletion;
}

export const TodoCreatedAs = {
  Draft: "draft",
  Expense: "expense",
} as const;
export type TodoCreatedAs = (typeof TodoCreatedAs)[keyof typeof TodoCreatedAs];
