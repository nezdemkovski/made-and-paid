import type auth from "@/i18n/locales/en/auth.json";

export type AssistantOperation = keyof typeof auth.operations;

export const WriteScope = {
  Contacts: "contacts:write",
  Deals: "deals:write",
  Expenses: "expenses:write",
  Inbox: "inbox:write",
  Inventory: "inventory:write",
  Invoices: "invoices:write",
  Payments: "payments:write",
  Tasks: "tasks:write",
  Templates: "templates:write",
  Schedules: "schedules:write",
  MailSend: "mail:send",
  InvoicesIssue: "invoices:issue",
} as const;

export type WriteScope = (typeof WriteScope)[keyof typeof WriteScope];

const writeScopes = new Set<string>(Object.values(WriteScope));

export const writeScope = (scope: string): scope is WriteScope => writeScopes.has(scope);
