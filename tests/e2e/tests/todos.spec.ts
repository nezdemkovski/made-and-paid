import { request as playwrightRequest } from "@playwright/test";
import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { ACCOUNT_PASSWORD, createAccount, pageFor } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, inDays, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { addNextStep, createDeal, createFlow, dealOf } from "../fixtures/deals";
import { line as documentLine } from "../fixtures/documents";
import { createExpense, deleteExpense, recordExpensePayment } from "../fixtures/expenses";
import { createInvoice, recordInvoicePayment } from "../fixtures/invoices";
import { runJob } from "../fixtures/jobs";
import {
  createBankAccount,
  sendStatement,
  unpairedMovements,
  updateLedgerAccount,
} from "../fixtures/bank";

test.describe.configure({ mode: "serial" });

let account: Account;
let api: APIRequestContext;
const day = inDays;
const line = (unit_price: string) => documentLine(unit_price, "Service");

test.beforeAll(async () => {
  account = await createAccount("Upozornění");
  api = account.request;
  await app(api).expectOk("PUT", "/settings/interface", { app_theme: "auto", language: "cz" });
});

test.afterAll(async () => {
  await api?.dispose();
});

test.describe("notification centre and events", () => {
  test.beforeEach(async ({ context }) => {
    await context.clearCookies();
    await context.addCookies((await api.storageState()).cookies);
  });

  test("the bell keeps the filtered list and selection behind the drawer", async ({ page }) => {
    const contact = await createContact(api);
    const invoice = await createInvoice(api, { contact_id: contact.id });
    const path = "/invoices?q=" + encodeURIComponent(invoice.number!);
    await page.goto(path);
    const selected = page.getByRole("checkbox", {
      name: `Select ${invoice.number} for a bulk action`,
    });
    await selected.check();
    await page.getByRole("link", { name: "Notifications", exact: true }).click();
    const drawer = page.getByRole("dialog", { name: "Notifications", exact: true });
    await expect(drawer).toBeVisible();
    await expect(
      page.locator(`[inert] main a[href="/invoices/${invoice.id}"]`).first(),
    ).toBeVisible();
    await drawer.getByRole("button", { name: "Events" }).click();
    await expect(page).toHaveURL(/\/events$/);
    await expect(page.getByRole("dialog")).toHaveCount(1);
    await page.getByRole("button", { name: /To do/ }).click();
    await expect(page).toHaveURL(/\/todos$/);
    await page.getByRole("button", { name: "Filter by type" }).click();
    await page.getByRole("menuitem", { name: "Show resolved" }).click();
    await expect(page).toHaveURL(/completion=completed/);
    await page.getByRole("button", { name: "Filter by type" }).click();
    await page.getByRole("menuitem", { name: /Open \(/ }).click();
    await page.keyboard.press("Escape");
    await expect(page).toHaveURL(path);
    await expect(selected).toBeChecked();
  });

  test("on a phone the drawer fills the screen and closes to the dashboard", async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 710 });
    await page.goto("/todos");
    const drawer = page.getByRole("dialog", { name: "Notifications", exact: true });
    await expect(drawer).toBeVisible();
    await expect(drawer).toHaveCSS("width", "375px");
    await expect(
      page.locator("[inert] main").getByText("Latest invoices", { exact: true }),
    ).toBeVisible();
    await page.evaluate(() => Object.defineProperty(navigator, "clipboard", { value: undefined }));
    await drawer.getByRole("button", { name: "RSS", exact: true }).click();
    await page.getByRole("button", { name: /Copy To do RSS link/ }).click();
    const manual = page.getByRole("textbox", { name: "To do" });
    await expect(manual).toBeInViewport();
    await expect(manual).toHaveValue(/^https?:.*\/public\/feeds\/todos\.rss\?token=/);
    await page.keyboard.press("Escape");
    const tasks = drawer.getByRole("button", { name: /To do/ });
    const events = drawer.getByRole("button", { name: "Events" });
    expect((await tasks.boundingBox())!.y).toBeCloseTo((await events.boundingBox())!.y, 0);
    await events.click();
    await expect(page.getByRole("dialog", { name: "Events" })).toHaveCSS("width", "375px");
    await page.reload();
    await expect(
      page.locator("[inert] main").getByText("Latest invoices", { exact: true }),
    ).toBeVisible();
    await page.getByRole("button", { name: "Close" }).click();
    await expect(page).toHaveURL(/\/dashboard$/);
  });

  test("starts with nothing to resolve", async ({ page }) => {
    await page.goto("/todos");
    await expect(page.getByText("Nothing to resolve")).toBeVisible();
    await expect(page.getByRole("dialog", { name: "Notifications", exact: true })).toBeVisible();
    await page.goto("/todos?category=unpaired_payments");
    await expect(page.getByText("No unmatched payments to resolve")).toBeVisible();
    await expect(page.getByRole("link", { name: "bank payment matching" })).toHaveAttribute(
      "href",
      "/bank/accounts",
    );
  });

  test("reminds an expense three days before it is due", async ({ page }) => {
    const expense = await createExpense(api, {
      issued_on: day(-10),
      due_on: day(3),
      lines: [line("990")],
    });
    runJob("todos:scan");
    await page.goto("/todos?category=reminders");

    const item = page
      .getByRole("listitem")
      .filter({ hasText: `Expense ${expense.number} is due on` });
    await expect(item).toContainText("excl. VAT");
    await expect(page.getByRole("button", { name: /To do/ })).toContainText("1");
    await item.getByRole("button", { name: "Mark as resolved" }).click();
    await expect(item).toHaveCount(0);

    await page.getByRole("button", { name: "Filter by type" }).click();
    await page.getByRole("menuitem", { name: "Show resolved" }).click();
    await expect(page.getByRole("heading", { name: "Resolved reminders" })).toBeVisible();
    const done = page
      .getByRole("listitem")
      .filter({ hasText: `Expense ${expense.number} is due on` });
    await done.getByRole("button", { name: "Mark as unresolved" }).click();
    await expect(done).toHaveCount(0);

    await page.goto("/todos?category=reminders");
    await expect(page.getByRole("heading", { name: "Reminders" })).toBeVisible();
    await expect(item).toBeVisible();
    await item.getByRole("button", { name: "Mark as resolved" }).click();
    await expect(item).toHaveCount(0);
  });

  test("reminds a deal's next step past its date until it is done", async ({ page }) => {
    const flow = await createFlow(api);
    const deal = await createDeal(api, { deal_flow_id: flow.id, name: unique("Deal") });
    await addNextStep(api, deal.id, { name: "Zavolat klientovi", due_on: day(-1) });
    runJob("todos:scan");
    await page.goto("/todos?category=reminders");

    const item = page.getByRole("listitem").filter({ hasText: `${deal.name} · Zavolat klientovi` });
    await expect(item.getByRole("link")).toHaveAttribute("href", `/deals/${deal.id}`);

    const step = (await dealOf(api, deal.id)).next_step;
    await app(api).expectOk("POST", `/deals/${deal.id}/next-steps/${step.id}/completion`);
    await page.reload();
    await expect(item).toHaveCount(0);
  });

  test("keeps the paid proforma notice until manually resolved", async ({ page }) => {
    const subject = await createContact(api, { name: unique("Klient") });
    const overdue = await createInvoice(api, {
      contact_id: subject.id,
      issued_on: day(-30),
      due: 14,
      lines: [line("1500")],
    });
    const proforma = await createInvoice(api, {
      contact_id: subject.id,
      document_type: "proforma",
      proforma_followup: "none",
      lines: [line("2000")],
    });
    await recordInvoicePayment(api, proforma.id, { paid_on: day(0), amount: "2000" });

    await page.goto("/todos?category=reminders");
    await expect(page.getByRole("listitem").filter({ hasText: overdue.number! })).toHaveCount(0);
    await page.goto("/todos?category=others");
    const item = page.getByRole("listitem").filter({ hasText: `Proforma ${proforma.number} paid` });
    await expect(item.getByRole("link", { name: "Issue the invoice" })).toHaveAttribute(
      "href",
      `/invoices/create?proforma_id=${proforma.id}`,
    );

    await createInvoice(api, {
      contact_id: subject.id,
      proforma_id: proforma.id,
      lines: [line("2000")],
    });
    await page.reload();
    await expect(item).toHaveCount(1);
    await item.getByRole("button", { name: "Mark as resolved" }).click();
    await expect(item).toHaveCount(0);
  });

  test("lists unpaired payments, pairs one and resolves another", async ({ page }) => {
    const bank = await createBankAccount(
      api,
      { name: unique("Account"), currency: "CZK" },
      ACCOUNT_PASSWORD,
    );
    const expense = await createExpense(api, { issued_on: day(0), lines: [line("320")] });
    const csv = `Datum;Částka;Protistrana\n${day(0)};120;Neznámý dárce\n${day(0)};-320;Dodavatel X\n`;
    const mapping = { date: 0, amount: 1, counterparty: 2 };
    const res = await sendStatement(api, bank.id, "v.csv", csv, mapping);
    expect(res.status, res.text).toBeLessThan(400);
    await updateLedgerAccount(api, bank.id, { expense_pairing: true });
    const res2 = await sendStatement(
      api,
      bank.id,
      "v2.csv",
      `Datum;Částka;Protistrana\n${day(0)};-320;Dodavatel Y\n`,
      mapping,
    );
    expect(res2.status, res2.text).toBeLessThan(400);

    await page.goto("/todos?category=unpaired_payments");
    await expect(page.getByRole("link", { name: "Incoming 1" })).toBeVisible();
    await expect(page.getByRole("link", { name: "Outgoing 1" })).toBeVisible();

    const outgoing = page.getByRole("listitem").filter({ hasText: "Dodavatel Y" });
    await expect(outgoing).toHaveCount(0);
    const incoming = page.getByRole("listitem").filter({ hasText: "Neznámý dárce" });
    await incoming.getByRole("button", { name: "Mark as resolved" }).click();
    await expect(incoming).toHaveCount(0);

    await page.getByRole("link", { name: "Outgoing 1" }).click();
    await outgoing.getByRole("link", { name: "Match" }).click();
    await page.getByRole("button", { name: `Choose ${expense.number}` }).click();
    await expect(page.getByText("Payment matched.")).toBeVisible();
    await page.goto("/todos?category=unpaired_payments&direction=outgoing");
    await expect(outgoing).toHaveCount(0);
    const unpaired = await unpairedMovements(api);
    expect(unpaired).toHaveLength(0);
  });

  test("reports recurring expenses under Ostatní and resolves all at once", async ({ page }) => {
    const subject = await createContact(api, { name: unique("Rent"), type: "supplier" });
    const name = unique("Kancelář");
    await app(api).expectOk("POST", "/expense-generators", {
      name,
      contact_id: subject.id,
      start_on: day(0),
      lines: [line("9000")],
    });
    await page.goto("/todos?category=others");
    await expect(
      page.getByRole("listitem").filter({ hasText: `New draft for recurring expense ${name}` }),
    ).toBeVisible();

    await expect(page.getByRole("heading", { name: "Other notifications" })).toBeVisible();
    await expect(page.getByRole("button", { name: /Mark all/ })).toHaveCount(0);
    await expect(page.getByRole("button", { name: "More", exact: true })).toHaveCount(0);

    await page.goto("/todos");
    await page.getByRole("button", { name: "RSS", exact: true }).click();
    const href = await page.getByRole("link", { name: "To do", exact: true }).getAttribute("href");
    const reader = await playwrightRequest.newContext({
      storageState: { cookies: [], origins: [] },
    });
    const feed = await (await reader.get(href!)).text();
    expect(feed).toContain("<description>Poslední důležité události</description>");
    expect(feed).toContain(`Nový koncept pravidelného nákladu ${name}`);
    await reader.dispose();
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("menuitem", { name: /Mark all \(\d+\) as resolved/ }).click();
    await expect(page.getByText("Nothing to resolve")).toBeVisible();
    await expect(page.getByRole("dialog", { name: "Notifications", exact: true })).toBeVisible();
  });

  test("filters the event log by payments, changes and deleted", async ({ page }) => {
    const expense = await createExpense(api, { issued_on: day(0), lines: [line("50")] });
    await recordExpensePayment(api, expense.id, { paid_on: day(0), amount: "50" });
    const doomed = await createExpense(api, { issued_on: day(0), lines: [line("60")] });
    await deleteExpense(api, doomed.id);

    await page.goto("/events");
    await expect(page.getByRole("heading", { name: "Events" })).toBeVisible();
    await expect(page.getByRole("dialog").getByRole("button", { name: /To do/ })).toBeVisible();
    await page.getByRole("button", { name: /^Filter by type/ }).click();
    await page.getByRole("menuitem", { name: "Payments" }).click();
    await expect(page).toHaveURL(/category=payments/);
    await expect(page.getByRole("heading", { name: "Payments" })).toBeVisible();
    await expect(
      page.getByRole("listitem").filter({ hasText: expense.number }).filter({
        hasText: "Expense paid",
      }),
    ).toContainText(/for CZK\s?50\.00/);
    await expect(
      page
        .getByRole("listitem")
        .filter({ hasText: expense.number })
        .filter({ hasText: "Expense paid" }),
    ).toContainText("Upozornění");
    await expect(page.getByText("Expense deleted")).toHaveCount(0);

    await page.getByRole("button", { name: /^Filter by type/ }).click();
    await page.getByRole("menuitem", { name: "Deleted" }).click();
    await expect(page).toHaveURL(/category=deleted/);
    await expect(page.getByRole("heading", { name: "Deleted" })).toBeVisible();
    await expect(page.getByRole("listitem").filter({ hasText: doomed.number })).toHaveText(
      /Expense deleted/,
    );

    await page.getByRole("button", { name: /^Filter by type/ }).click();
    await page.getByRole("menuitem", { name: "Changes" }).click();
    await expect(page).toHaveURL(/category=changes/);
    await expect(page.getByRole("heading", { name: "Changes" })).toBeVisible();
    await expect(page.getByText("Expense paid")).toHaveCount(0);
    await expect(page.getByText("Expense created").first()).toBeVisible();
  });

  test("pages the event log fifteen at a time", async ({ page }) => {
    for (let i = 0; i < 16; i++) {
      await createContact(api, { name: `Stránkování ${i}` });
    }
    await page.goto("/events");
    const pager = page.getByRole("navigation", { name: "Pagination" });
    await expect(page.getByRole("listitem").filter({ hasText: "Stránkování 15" })).toBeVisible();
    await expect(page.getByRole("listitem").filter({ hasText: "Stránkování 0" })).toHaveCount(0);
    await expect(pager.getByRole("link", { name: "Newer" })).toBeDisabled();
    await pager.getByRole("link", { name: "Older" }).click();
    await expect(page).toHaveURL(/page=2/);
    await expect(pager.getByText("2", { exact: true })).toHaveAttribute("aria-current", "page");
    await expect(page.getByRole("listitem").filter({ hasText: "Stránkování 15" })).toHaveCount(0);
    await pager.getByRole("link", { name: "Newer" }).click();
    await expect(page.getByRole("listitem").filter({ hasText: "Stránkování 15" })).toBeVisible();
  });

  test("offers the event log as RSS behind a secret link", async ({ page }) => {
    const expense = await createExpense(api, { issued_on: day(0), lines: [line("70")] });
    await page.goto("/events");
    await page.getByRole("button", { name: "RSS", exact: true }).click();
    const href = await page.getByRole("link", { name: "Events", exact: true }).getAttribute("href");
    await page.keyboard.press("Escape");
    expect(href).toMatch(/\/public\/feeds\/events\.rss\?token=\w+/);
    await page.getByRole("button", { name: /^Filter by type/ }).click();
    await page.getByRole("menuitem", { name: "Payments" }).click();
    await expect(page.getByRole("button", { name: "More", exact: true })).toHaveCount(0);

    await page.context().grantPermissions(["clipboard-read", "clipboard-write"]);
    await page.getByRole("button", { name: "RSS", exact: true }).click();
    await page.getByRole("button", { name: /Copy Events RSS link/ }).click();
    await expect(page.getByText("Copied", { exact: true })).toBeVisible();
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(
      new URL(href!, page.url()).href,
    );
    const reader = await playwrightRequest.newContext({
      storageState: { cookies: [], origins: [] },
    });
    const feed = await reader.get(href!);
    expect(feed.headers()["content-type"]).toContain("application/rss+xml");
    const xml = await feed.text();
    expect(xml).toContain("<description>Poslední události</description>");
    expect(xml).toContain(`<title>${expense.number}</title>`);
    expect(xml).toContain(`/expenses/${expense.id}</link>`);
    expect((await reader.get(href!.replace(/token=\w+/, "token=nope"))).status()).toBe(404);
    await reader.dispose();
  });
});

test("pages completed payments without losing category or direction", async ({ browser }) => {
  const team = await createAccount("History");
  const page = await pageFor(browser, team);
  try {
    const bank = await createBankAccount(
      team.request,
      { name: unique("Account"), currency: "CZK" },
      ACCOUNT_PASSWORD,
    );
    await updateLedgerAccount(team.request, bank.id, { expense_pairing: true });
    const rows = Array.from(
      { length: 42 },
      (_, i) => `${day(0)};-${100 + i};Dodavatel ${String(i).padStart(2, "0")}`,
    );
    const csv = ["Datum;Částka;Protistrana", ...rows, ""].join("\n");
    const result = await sendStatement(team.request, bank.id, "v.csv", csv, {
      date: 0,
      amount: 1,
      counterparty: 2,
    });
    expect(result.status, result.text).toBeLessThan(400);
    await app(team.request).expectOk("POST", "/resolved-todos", { category: "unpaired_payments" });
    await page.goto("/todos?category=unpaired_payments&direction=outgoing");
    await page.getByRole("button", { name: "Filter by type" }).click();
    await page.getByRole("menuitem", { name: "Show resolved" }).click();
    const pager = page.getByRole("navigation", { name: "Pagination" });
    const rowsOnPage = page.getByRole("listitem").filter({ hasText: "Dodavatel" });
    await expect(rowsOnPage).toHaveCount(40);
    await pager.getByRole("link", { name: "Older" }).click();
    await expect(page).toHaveURL(
      (url) =>
        url.searchParams.get("page") === "2" &&
        url.searchParams.get("completion") === "completed" &&
        url.searchParams.get("category") === "unpaired_payments" &&
        url.searchParams.get("direction") === "outgoing",
    );
    await expect(rowsOnPage).toHaveCount(2);
    const oldest = rowsOnPage.filter({ hasText: "Dodavatel 00" });
    await oldest.getByRole("button", { name: "Mark as unresolved" }).click();
    await expect(oldest).toHaveCount(0);
    await expect(rowsOnPage).toHaveCount(1);
    await expect(rowsOnPage).toContainText("Dodavatel 01");
    await rowsOnPage.getByRole("button", { name: "Mark as unresolved" }).click();
    await expect(rowsOnPage).toHaveCount(40);
    await expect(pager).toHaveCount(0);
  } finally {
    await page.context().close();
    await team.request.dispose();
  }
});
