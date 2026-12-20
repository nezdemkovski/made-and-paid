import type auth from "@/i18n/locales/en/auth.json";

export type AssistantOperation = keyof typeof auth.operations;

const WriteScope = {
  Contacts: "contacts:write",
  Templates: "templates:write",
  Schedules: "schedules:write",
  MailSend: "mail:send",
  InvoicesIssue: "invoices:issue",
} as const;

export const writeScope = (scope: string) =>
  scope.endsWith(":write") || scope === WriteScope.MailSend || scope === WriteScope.InvoicesIssue;

export function changeSummary(scopes: string[]) {
  const writes = scopes.filter(writeScope);
  if (!writes.length) return undefined;
  if (writes.every((scope) => scope === WriteScope.MailSend)) return "connection.emailApproval";
  if (
    writes.some(
      (scope) =>
        scope === WriteScope.MailSend ||
        scope === WriteScope.Contacts ||
        scope === WriteScope.Templates ||
        scope === WriteScope.Schedules,
    )
  )
    return "connection.mixed";
  return "connection.direct";
}
