import { request as playwrightRequest } from "@playwright/test";
import type { APIRequestContext, Browser, Page } from "@playwright/test";

import { app, unique } from "./app";
import { webUrl } from "../scripts/stack";

export const ACCOUNT_PASSWORD = "own-account-password-1";

export type Account = { email: string; request: APIRequestContext };

export const newSession = () =>
  playwrightRequest.newContext({ baseURL: webUrl, storageState: { cookies: [], origins: [] } });

export const signIn = (request: APIRequestContext, data: { email: string; password: string }) =>
  app(request).send("POST", "/login", data);

export const signedIn = async (email: string, password: string) => {
  const request = await newSession();
  const sent = await signIn(request, { email, password });
  return { ok: !!sent.location?.endsWith("/dashboard"), request, sent };
};

export async function renewLoginWithoutConfirmation(page: Page, account: Account) {
  const login = await signedIn(account.email, ACCOUNT_PASSWORD);
  try {
    if (!login.ok) throw new Error("Could not renew login");
    const { cookies } = await login.request.storageState();
    await page.context().addCookies(cookies);
  } finally {
    await login.request.dispose();
  }
}

export const COMPANY_FIELDS = [
  "name",
  "full_name",
  "street",
  "city",
  "zip",
  "country",
  "registration_no",
  "vat_no",
  "vat_mode",
  "registration_note",
  "email",
  "phone",
  "web",
] as const;

export const updateCompany = async (
  request: APIRequestContext,
  changes: Record<string, unknown>,
  password = ACCOUNT_PASSWORD,
) => {
  const client = app(request);
  await client.expectOk("POST", "/settings/user/confirm-password", { password });
  const { company } = await client.props("/settings/company");
  const current = Object.fromEntries(COMPANY_FIELDS.map((k) => [k, company?.[k] ?? null]));
  return client.expectOk("PUT", "/settings/company", { ...current, ...changes });
};

export const createAccount = async (
  label: string,
  company: Record<string, unknown> = {},
): Promise<Account> => {
  const request = await newSession();
  const email = `${unique(label).replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
  await app(request).expectOk("POST", "/register", {
    name: label,
    country: company.country ?? "CZ",
    email,
    password: ACCOUNT_PASSWORD,
  });
  await updateCompany(request, {
    name: `${label} s.r.o.`,
    country: "CZ",
    vat_mode: "non_vat_payer",
    ...company,
  });
  await app(request).expectOk("POST", "/logout");
  const again = await signIn(request, { email, password: ACCOUNT_PASSWORD });
  if (!again.location?.endsWith("/dashboard"))
    throw new Error(`sign-in of ${email}: ${again.text}`);
  return { email, request };
};

export const pageFor = async (browser: Browser, account: Account) => {
  const context = await browser.newContext({
    baseURL: webUrl,
    storageState: await account.request.storageState(),
    locale: "en-GB",
    timezoneId: "Europe/Prague",
  });
  return context.newPage();
};

export const invite = async (
  request: APIRequestContext,
  data: { email: string; role: string; sections?: string[] },
) => {
  const client = app(request);
  const flash = await client.flashAfter(await client.expectOk("POST", "/settings/members", data));
  return flash.invitation as { token: string; url: string; emailed: boolean };
};

export const acceptInvitation = async (
  token: string,
  data: { email: string; name: string; password: string },
) => {
  const request = await newSession();
  await app(request).expectOk("POST", "/register", { ...data, invitation: token });
  return request;
};
