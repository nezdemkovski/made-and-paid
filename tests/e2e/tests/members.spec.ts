import { expect, test } from "../fixtures/test";
import type { Browser } from "@playwright/test";

import { createAccount, invite as inviteMember, pageFor, signedIn } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, inDays, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createExpense } from "../fixtures/expenses";
import { settledMails } from "../fixtures/mail";
import { runJob } from "../fixtures/jobs";
import { createInvoice } from "../fixtures/invoices";
import { webUrl } from "../scripts/stack";

test.describe.configure({ mode: "serial" });

let owner: Account;

test.beforeAll(async () => {
  owner = await createAccount("Owner", { name: "Majitel s.r.o." });
});

type Member = { id: number; email: string; role: string; two_factor_enabled: boolean };

const membersOf = async () =>
  (await app(owner.request).props("/settings/members")).members as Member[];

const invite = async (role: string, sections: string[]) => {
  const email = `${unique("clen").replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
  const { url } = await inviteMember(owner.request, { email, role, sections });
  const member = (await membersOf()).find((m) => m.email === email)!;
  return { member, inviteUrl: url };
};

const accept = async (browser: Browser, inviteUrl: string) => {
  const context = await browser.newContext({
    baseURL: webUrl,
    locale: "en-GB",
    storageState: { cookies: [], origins: [] },
  });
  const page = await context.newPage();
  await page.goto(new URL(inviteUrl).pathname);
  await expect(
    page.getByRole("heading", { name: /Invitation to Majitel s\.r\.o\./ }),
  ).toBeVisible();
  await page.getByLabel("Full name").fill("Pavel Účetní");
  await page.getByLabel("Password", { exact: true }).fill("clen-password-123");
  await page.getByRole("button", { name: "Accept invitation" }).click();
  await expect(page).toHaveURL(`${webUrl}/dashboard`);
  return page;
};

test("checks an invitation email without sending the invitation", async ({ browser }) => {
  const page = await pageFor(browser, owner);
  await page.goto("/settings/members");
  await page.getByRole("button", { name: "Invite user" }).click();
  const input = page.getByLabel("Email");
  await input.fill("invalid");
  await input.blur();
  await expect(input).toHaveAttribute("aria-invalid", "true");
  const email = `${unique("check").replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
  await input.fill(email);
  await input.blur();
  await expect(input).toHaveAttribute("aria-invalid", "false");
  expect((await membersOf()).some((member) => member.email === email)).toBe(false);
  await page.context().close();
});

test("invites a user from the settings and lists the invitation", async ({ browser }) => {
  const page = await pageFor(browser, owner);
  const email = `${unique("pozvany").replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
  await page.goto("/settings/members");
  await expect(page.getByRole("heading", { name: "Users and permissions" })).toBeVisible();
  await page.getByRole("button", { name: "Invite user" }).click();
  await page.getByLabel("Email").fill(email);
  await page.getByRole("button", { name: "Read and write" }).click();
  await page.getByRole("switch", { name: "Reports and exports" }).click();
  await page.getByRole("button", { name: "Send invitation" }).click();

  await expect(page).toHaveURL(/\/members$/);
  const row = page.getByRole("listitem").filter({ hasText: email });
  await expect(row).toContainText("Invitation sent");
  await expect(row).toContainText("Read and write");
  await expect(row.getByRole("button")).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByRole("switch", { name: "Invoices" })).toBeChecked();
  await expect(page.getByRole("switch", { name: "Expenses" })).toBeChecked();
  await expect(page.getByRole("switch", { name: "Reports and exports" })).not.toBeChecked();
});

test("refuses a combination of sections that is not allowed", async ({ browser }) => {
  const page = await pageFor(browser, owner);
  await page.goto("/settings/members");
  await page.getByRole("button", { name: "Invite user" }).click();
  await page.getByLabel("Email").fill(`${unique("sekce").replace(/\W+/g, "-")}@fakturace.test`);
  await page.getByRole("switch", { name: "Expenses" }).click();
  await page.getByRole("button", { name: "Send invitation" }).click();
  await expect(
    page.getByText("To enable reports, grant access to both invoices and expenses.").first(),
  ).toBeVisible();

  await page.getByRole("switch", { name: "Invoices" }).click();
  await page.getByRole("switch", { name: "Reports and exports" }).click();
  await page.getByRole("button", { name: "Send invitation" }).click();
  await expect(
    page.getByText("Give this user access to invoices, expenses or both.").first(),
  ).toBeVisible();
});

test("reports the owner's 2FA state for the chip", async () => {
  const members = await membersOf();
  expect(members.find((m) => m.role === "owner")?.two_factor_enabled).toBe(false);
});

test("a read member works in the owner's account within its sections", async ({ browser }) => {
  const { member, inviteUrl } = await invite("read", ["invoices"]);
  const messages = await settledMails(member.email, (items) => items.length > 0);
  expect(messages).toHaveLength(1);
  const [message] = messages;
  expect(message.from).toBe("hello@example.com");
  expect(message.subject).toContain("Majitel s.r.o.");
  const link = message.text.split(/\s+/).find((word) => word.includes("/invitations/"));
  expect(link).toBe(inviteUrl);
  const page = await accept(browser, link!);
  const reused = await owner.request.get(new URL(link!).pathname);
  expect(reused.status()).toBe(404);

  const nav = page.getByRole("navigation", { name: "Main navigation" });
  await expect(nav.getByRole("link", { name: "Invoices" })).toBeVisible();
  await expect(nav.getByRole("link", { name: "Expenses" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "Quick create" })).toHaveCount(0);

  await page.keyboard.press("j");
  const hints = page.getByRole("status", { name: "Keyboard shortcuts" });
  await expect(hints).toContainText("Invoices");
  await expect(hints).not.toContainText("Expenses");
  await page.keyboard.press("ControlOrMeta+k");
  const palette = page.getByRole("dialog", { name: "Launcher" });
  await expect(palette.getByRole("option", { name: /User account/ })).toBeVisible();
  await expect(palette.getByRole("option", { name: /Bank accounts & matching/ })).toBeVisible();
  await expect(palette.getByRole("option", { name: /^Bank and cash/ })).toHaveCount(0);
  await expect(palette.getByRole("option", { name: /^Inbox/ })).toHaveCount(0);
  await expect(palette.getByRole("option", { name: /Taxes and accounting/ })).toHaveCount(0);
  await expect(palette.getByRole("option", { name: /Webhooks/ })).toHaveCount(0);
  await page.keyboard.press("Escape");

  await page.goto("/settings");
  const directory = page.getByRole("navigation", { name: "Company settings" });
  await expect(directory.getByRole("link", { name: "Bank accounts & matching" })).toBeVisible();
  await expect(directory.getByRole("link", { name: "API credentials" })).toHaveCount(0);
  await expect(
    directory.locator(
      'a[href^="/settings/taxes"],a[href^="/settings/smtp"],a[href^="/settings/eet"],a[href="/settings/members"],a[href="/settings/webhooks"]',
    ),
  ).toHaveCount(0);

  await expect(page.getByRole("link", { name: "API credentials" })).toBeVisible();
  const api = page.context().request;
  expect((await api.get("/invoices")).status()).toBe(200);
  expect((await api.get("/expenses")).status()).toBe(403);
  const create = await app(api).send("POST", "/contacts", {
    name: "Nový klient",
    country: "CZ",
    type: "customer",
  });
  expect(create.status).toBe(403);
  const me = (await app(api).page("/invoices")).props;
  expect(me.account.name).toBe("Majitel s.r.o.");
  expect(me.accounts.find((a: { current: boolean }) => a.current).role).toBe("read");
});

test("the accountant locks documents and exports but cannot create them", async ({ browser }) => {
  const { inviteUrl } = await invite("accountant", []);
  const page = await accept(browser, inviteUrl);
  const subject = await createContact(owner.request, { name: unique("Klient"), country: "CZ" });
  const invoice = await createInvoice(owner.request, {
    contact_id: subject.id,
    price: "1000",
    name: "Service",
  });

  const api = app(page.context().request);
  const lock = await api.send("POST", `/invoices/${invoice.id}/lock`);
  expect(lock.status).toBe(302);
  const create = await api.send("POST", "/invoices", {
    contact_id: subject.id,
    issued_on: "2026-12-01",
    lines: [],
  });
  expect(create.status).toBe(403);
});

test("a removed member can no longer sign in", async ({ browser }) => {
  const { member, inviteUrl } = await invite("write", ["invoices", "expenses", "reports"]);
  const page = await accept(browser, inviteUrl);
  await app(owner.request).expectOk("DELETE", `/settings/members/${member.id}`);

  const signIn = await signedIn(member.email, "clen-password-123");
  expect(signIn.ok, signIn.sent.text).toBeFalsy();
  const me = await page.context().request.get("/invoices", { maxRedirects: 0 });
  expect(me.headers()["location"]).toMatch(/\/login$/);
  await page.goto("/invoices");
  await expect(page).toHaveURL(/\/login/, { timeout: 15_000 });
});

test("an expense reader sees reminders without actions that change them", async ({ browser }) => {
  const { inviteUrl } = await invite("read", ["expenses"]);
  const page = await accept(browser, inviteUrl);
  const expense = await createExpense(owner.request, { issued_on: inDays(-10), due_on: inDays(3) });
  runJob("todos:scan");
  await page.goto("/todos");
  const item = page
    .getByRole("listitem")
    .filter({ hasText: `Expense ${expense.number} is due on` });
  await expect(item).toBeVisible();
  await expect(item.getByRole("button", { name: "Mark as resolved" })).toHaveCount(0);
  await expect(page.getByRole("button", { name: /Mark all/ })).toHaveCount(0);
  await page.context().close();
});
