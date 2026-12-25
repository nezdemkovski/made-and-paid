export const EventName = {
  InvoiceCreated: "invoice_created",
  InvoiceEmailed: "invoice_emailed",
  InvoiceCreatedFromTemplate: "invoice_created_from_template",
  InvoiceUpdated: "invoice_updated",
  InvoiceSent: "invoice_sent",
  InvoicePaid: "invoice_paid",
  InvoicePaymentAdded: "invoice_payment_added",
  InvoicePaymentRemoved: "invoice_payment_removed",
  InvoiceCancelled: "invoice_cancelled",
  InvoiceUncancelled: "invoice_uncancelled",
  InvoiceUncollectible: "invoice_uncollectible",
  InvoiceReopened: "invoice_reopened",
  InvoiceLocked: "invoice_locked",
  InvoiceUnlocked: "invoice_unlocked",
  InvoiceDeleted: "invoice_deleted",
  InvoiceRestored: "invoice_restored",
  InvoiceIssuedFromProforma: "invoice_issued_from_proforma",
  InvoiceCorrected: "invoice_corrected",
  ExpenseCreated: "expense_created",
  ExpenseUpdated: "expense_updated",
  ExpensePaid: "expense_paid",
  ExpensePaymentAdded: "expense_payment_added",
  ExpensePaymentRemoved: "expense_payment_removed",
  ExpenseUnpaid: "expense_unpaid",
  ExpenseLocked: "expense_locked",
  ExpenseUnlocked: "expense_unlocked",
  ExpenseDeleted: "expense_deleted",
  ExpenseRestored: "expense_restored",
  ExpenseCreatedRecurring: "expense_created_recurring",
  EstimateSent: "estimate_sent",
  EstimateOrdered: "estimate_ordered",
  EstimateOrderCancelled: "estimate_order_cancelled",
  EstimateRejected: "estimate_rejected",
  EstimateRejectionCancelled: "estimate_rejection_cancelled",
  EstimateInvoiced: "estimate_invoiced",
  BankStatementImported: "bank_statement_imported",
  ContactCreated: "contact_created",
  ContactUpdated: "contact_updated",
  ContactDeleted: "contact_deleted",
} as const;
export type EventName = (typeof EventName)[keyof typeof EventName];

export const EventCategory = {
  Payments: "payments",
  Changes: "changes",
  Deleted: "deleted",
} as const;
export type EventCategory = (typeof EventCategory)[keyof typeof EventCategory];

export const EventActorKind = {
  Member: "member",
  API: "api",
  System: "system",
} as const;
export type EventActorKind = (typeof EventActorKind)[keyof typeof EventActorKind];

type EventActor =
  | { kind: typeof EventActorKind.System }
  | {
      kind: typeof EventActorKind.Member | typeof EventActorKind.API;
      membership_id: number;
      name: string;
    };

export interface EventView {
  actor: EventActor | null;
  id: number;
  name: EventName;
  detail: string | null;
  created_at: string;
  invoice_id: number | null;
  invoice_number: string | null;
  expense_id: number | null;
  expense_number: string | null;
  estimate_id: number | null;
  estimate_number: string | null;
  contact_id: number | null;
  contact_name: string | null;
  document_total: string | null;
  document_currency: string | null;
}
