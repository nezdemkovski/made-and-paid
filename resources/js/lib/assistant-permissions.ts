import type auth from "@/i18n/locales/en/auth.json";

export type AssistantOperation = keyof typeof auth.operations;

export const WriteScope = {
  Contacts: "contacts:write",
  Templates: "templates:write",
  Schedules: "schedules:write",
  MailSend: "mail:send",
  InvoicesIssue: "invoices:issue",
} as const;

export const writeScope = (scope: string) =>
  scope.endsWith(":write") || scope === WriteScope.MailSend || scope === WriteScope.InvoicesIssue;
