import { expect, test } from "../fixtures/test";

import {
  ACCOUNT_PASSWORD,
  acceptInvitation,
  createAccount,
  invite,
  pageFor,
  signedIn as signIn,
} from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";

const addMember = async (owner: Account) => {
  const email = `${unique("clen").replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
  const { token } = await invite(owner.request, { email, role: "read", sections: ["invoices"] });
  await acceptInvitation(token, { email, name: "Člen", password: "clen-password-123" });
  return email;
};

type AccountRow = { id: number; name: string };
const accountsOf = async (owner: Account) =>
  (await app(owner.request).props("/settings/accounts")).accounts as AccountRow[];

const closeCurrentAccount = async (owner: Account) => {
  const client = app(owner.request);
  await client.expectOk("POST", "/settings/user/confirm-password", { password: ACCOUNT_PASSWORD });
  const sent = await client.expectOk("DELETE", "/settings/current-account");
  return { signedOut: (sent.location ?? "").endsWith("/login") };
};

const addAccount = async (owner: Account, name: string) => {
  await app(owner.request).expectOk("POST", "/settings/accounts", {
    name,
    country: "CZ",
    vat_mode: "non_vat_payer",
  });
  return (await accountsOf(owner)).find((a) => a.name === name)!;
};

test("closes the account only after confirming the password and retrying deletion", async ({
  browser,
}) => {
  const owner = await createAccount("Rušení");
  await createContact(owner.request, { name: "Klient", country: "CZ" });
  const member = await addMember(owner);
  const page = await pageFor(browser, owner);

  await page.goto("/settings/accounts");
  await expect(page.getByRole("button", { name: "Close account" })).toHaveCount(0);
  await page.getByText(/Permanently delete/).click();
  await expect(page.getByText("Invited users lose access to the account.")).toBeVisible();
  const close = page.getByRole("button", { name: "Close account", exact: true });
  const decision = page.getByRole("region", { name: /Really close/ });
  const attempt = async () => {
    await close.click();
    await decision.getByRole("button", { name: "Close account" }).click();
  };
  await attempt();
  await expect(page.getByRole("heading", { name: "Password confirmation" })).toBeVisible();
  await expect(page).toHaveURL(/\/accounts$/);
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await page.keyboard.press("Escape");
  await expect(page.getByRole("heading", { name: "Password confirmation" })).toHaveCount(0);
  await attempt();
  await page.getByRole("textbox", { name: "Password" }).fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Confirm password" }).click();
  await expect(page).toHaveURL(/\/accounts$/);
  await expect(page.getByRole("heading", { name: "Password confirmation" })).toHaveCount(0);
  expect((await accountsOf(owner)).length).toBe(1);
  await attempt();

  await expect(page).toHaveURL(/\/login/);
  expect((await signIn(owner.email, ACCOUNT_PASSWORD)).ok).toBeFalsy();
  expect((await signIn(member, "clen-password-123")).ok).toBeFalsy();
});

test("refuses to close without the password", async () => {
  const owner = await createAccount("Bez potvrzení");
  const res = await app(owner.request).send("DELETE", "/settings/current-account");
  expect(res.status).toBe(423);
  expect((await accountsOf(owner)).length).toBe(1);
});

test("closing a second account keeps the login and its first account", async () => {
  const owner = await createAccount("Dvě firmy");
  const second = unique("Druhá s.r.o.");
  await addAccount(owner, second);

  const closed = await closeCurrentAccount(owner);

  expect(closed.signedOut).toBe(false);
  const accounts = await accountsOf(owner);
  expect(accounts.map((a) => a.name)).toEqual(["Dvě firmy s.r.o."]);
});

test("closing the first account keeps the login for its other accounts", async () => {
  const owner = await createAccount("První zrušená");
  const second = unique("Zůstává s.r.o.");
  const { id } = await addAccount(owner, second);
  const first = await accountsOf(owner);
  await app(owner.request).expectOk("PUT", "/settings/current-account", {
    account_id: first.find((a) => a.id !== id)!.id,
  });

  const closed = await closeCurrentAccount(owner);

  expect(closed.signedOut).toBe(true);
  const again = await signIn(owner.email, ACCOUNT_PASSWORD);
  expect(again.ok, again.sent.text).toBeTruthy();
  const accounts = await accountsOf({ email: owner.email, request: again.request });
  expect(accounts.map((a: { name: string }) => a.name)).toEqual([second]);
});
