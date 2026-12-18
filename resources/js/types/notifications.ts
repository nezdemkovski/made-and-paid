export const NotificationCategory = {
  UnpairedPayments: "unpaired_payments",
  Reminders: "reminders",
  Others: "others",
} as const;
export type NotificationCategory = (typeof NotificationCategory)[keyof typeof NotificationCategory];

export const NotificationGroup = {
  UnpairedPaymentsIncoming: "unpaired_payments_incoming",
  UnpairedPaymentsOutgoing: "unpaired_payments_outgoing",
  ExpenseDueDateReminder: "expense_due_date_reminder",
  DealNextStepsDueToday: "deal_next_steps_due_today",
  InvoiceOverdue: "invoice_overdue",
  InsufficientInventory: "insufficient_inventory",
  VatTurnover: "vat_turnover",
  Emails: "emails",
  Subjects: "subjects",
  Integrations: "integrations",
  InvoiceGenerators: "invoice_generators",
  ExpenseGenerators: "expense_generators",
  Inbox: "inbox",
} as const;
export type NotificationGroup = (typeof NotificationGroup)[keyof typeof NotificationGroup];

export interface NotificationSettings {
  email: string;
  categories: {
    category: NotificationCategory;
    groups: { group: NotificationGroup; email: boolean }[];
  }[];
}
