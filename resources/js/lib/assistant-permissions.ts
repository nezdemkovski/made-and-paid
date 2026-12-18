import type auth from "@/i18n/locales/en/auth.json";

export type AssistantOperation = keyof typeof auth.operations;

const WriteScope = { MailSend: "mail:send", InvoicesIssue: "invoices:issue" } as const;

export const writeScope = (scope: string) =>
  scope.endsWith(":write") || scope === WriteScope.MailSend || scope === WriteScope.InvoicesIssue;
