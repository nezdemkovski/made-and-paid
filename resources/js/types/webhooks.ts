export const WebhookEvent = {
  InvoiceCreated: "invoice_created",
  InvoiceUpdated: "invoice_updated",
  InvoiceRemoved: "invoice_removed",
  InvoiceRestored: "invoice_restored",
  InvoiceOverdue: "invoice_overdue",
  InvoicePaid: "invoice_paid",
  InvoicePaymentAdded: "invoice_payment_added",
  InvoicePaymentRemoved: "invoice_payment_removed",
  InvoiceSent: "invoice_sent",
  InvoiceReminderSent: "invoice_reminder_sent",
  InvoiceLocked: "invoice_locked",
  InvoiceUnlocked: "invoice_unlocked",
  InvoiceCancelled: "invoice_cancelled",
  InvoiceCancellationRemoved: "invoice_cancellation_removed",
  InvoiceUncollectible: "invoice_uncollectible",
  InvoiceUncollectibleRemoved: "invoice_uncollectible_removed",
  GeneratorCreated: "generator_created",
  GeneratorUpdated: "generator_updated",
  GeneratorRemoved: "generator_removed",
  RecurringGeneratorCreated: "recurring_generator_created",
  RecurringGeneratorUpdated: "recurring_generator_updated",
  RecurringGeneratorRemoved: "recurring_generator_removed",
  RecurringGeneratorInvoiceCreated: "recurring_generator_invoice_created",
  RecurringGeneratorPaused: "recurring_generator_paused",
  ExpenseCreated: "expense_created",
  ExpenseUpdated: "expense_updated",
  ExpenseRemoved: "expense_removed",
  ExpenseRestored: "expense_restored",
  ExpenseOverdue: "expense_overdue",
  ExpensePaid: "expense_paid",
  ExpensePaymentAdded: "expense_payment_added",
  ExpensePaymentRemoved: "expense_payment_removed",
  ExpenseLocked: "expense_locked",
  ExpenseUnlocked: "expense_unlocked",
  SubjectCreated: "subject_created",
  SubjectUpdated: "subject_updated",
  SubjectRemoved: "subject_removed",
  InboxFileCreated: "inbox_file_created",
  InboxFileUpdated: "inbox_file_updated",
  InboxFileRemoved: "inbox_file_removed",
  InboxFileRemovedAll: "inbox_file_removed_all",
  InventoryItemCreated: "inventory_item_created",
  InventoryItemUpdated: "inventory_item_updated",
  InventoryItemRemoved: "inventory_item_removed",
  InventoryItemArchived: "inventory_item_archived",
  InventoryItemUnarchived: "inventory_item_unarchived",
  InventoryMoveCreated: "inventory_move_created",
  InventoryMoveUpdated: "inventory_move_updated",
  InventoryMoveRemoved: "inventory_move_removed",
} as const;
export type WebhookEvent = (typeof WebhookEvent)[keyof typeof WebhookEvent];

export const WebhookEventGroup = {
  Invoice: "invoice",
  Generator: "generator",
  RecurringGenerator: "recurring_generator",
  Expense: "expense",
  Subject: "subject",
  InboxFile: "inbox_file",
  InventoryItem: "inventory_item",
  InventoryMove: "inventory_move",
} as const;
export type WebhookEventGroup = (typeof WebhookEventGroup)[keyof typeof WebhookEventGroup];

export interface WebhookEventsOfGroup {
  group: WebhookEventGroup;
  events: WebhookEvent[];
}

export const WebhookDeliveryStatus = {
  Pending: "pending",
  Delivered: "delivered",
  Failed: "failed",
} as const;
export type WebhookDeliveryStatus =
  (typeof WebhookDeliveryStatus)[keyof typeof WebhookDeliveryStatus];

export interface Webhook {
  id: number;
  url: string;
  active: boolean;
  auth_header: string | null;
  events: WebhookEvent[];
  created_at: string;
  updated_at: string;
}

export interface WebhookListItem extends Pick<Webhook, "id" | "active" | "url" | "events"> {
  last_delivery_status: WebhookDeliveryStatus | null;
}

export interface WebhookDelivery {
  idempotency_key: string;
  id: number;
  webhook_id: number;
  event: WebhookEvent;
  payload: Record<string, unknown>;
  status: WebhookDeliveryStatus;
  attempts: number;
  next_attempt_at: string | null;
  response_status: number | null;
  error: string | null;
  delivered_at: string | null;
  created_at: string;
}
