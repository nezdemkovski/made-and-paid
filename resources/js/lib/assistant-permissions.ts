import type { TFunction } from "i18next";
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

export function changeSummary(scopes: string[], t: TFunction<"auth">) {
  const writes = scopes.filter(writeScope);
  if (!writes.length) return undefined;
  if (writes.every((scope) => scope === WriteScope.MailSend)) return t("connection.emailApproval");
  const approvals = [];
  if (writes.includes(WriteScope.MailSend)) approvals.push(t("connection.email"));
  if (writes.includes(WriteScope.Templates) || writes.includes(WriteScope.Schedules))
    approvals.push(t("connection.automation"));
  if (writes.includes(WriteScope.Contacts)) approvals.push(t("connection.recipients"));
  return approvals.length
    ? t("connection.mixed", { actions: approvals.join(", ") })
    : t("connection.changes");
}
