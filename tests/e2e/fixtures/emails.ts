import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type EmailDraft = {
  kind: string;
  to: string;
  cc: string;
  subject: string;
  body: string;
  attach_pdf: boolean;
};

export const emailDraftOf = async (
  request: APIRequestContext,
  document: "invoices" | "estimates",
  id: number,
  kind?: string,
) => {
  const query = kind ? `?email_kind=${kind}` : "";
  const props = await app(request).partial(`/${document}/${id}${query}`, ["emailDraft"]);
  return props.emailDraft as EmailDraft;
};

export const sendEmail = (
  request: APIRequestContext,
  document: "invoices" | "estimates",
  id: number,
  email: Partial<EmailDraft>,
) => app(request).expectOk("POST", `/${document}/${id}/emails`, email);

export const emailSettingsOf = async (request: APIRequestContext) =>
  (await app(request).props("/settings/emails/edit")).settings as Record<string, any>;

export const updateEmailSettings = async (
  request: APIRequestContext,
  changes: Record<string, unknown>,
) =>
  app(request).expectOk("PUT", "/settings/emails", {
    ...(await emailSettingsOf(request)),
    ...changes,
  });
