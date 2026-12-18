import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { app, today, unique } from "../fixtures/app";
import {
  addMovement,
  createBankAccount,
  createCashRegister,
  deleteExpensePayments,
  ledgerAccounts,
  ledgerOf as ledger,
  updateLedgerAccount,
} from "../fixtures/bank";
import { createContact } from "../fixtures/contacts";
import { createExpense } from "../fixtures/expenses";
import { createInvoice, recordInvoicePayment } from "../fixtures/invoices";
import { webUrl } from "../scripts/stack";

const cashRegister = async (request: APIRequestContext) =>
  (await ledgerAccounts(request)).find((a) => a.kind === "cash" && a.name === "Pokladna")!;

test.describe("bank and cash", () => {
  test("starts with a cash register", async ({ page }) => {
    await page.goto("/bank");
    await expect(
      page.getByRole("heading", { name: "Bank accounts and cash registers" }).first(),
    ).toBeAttached();
    await expect(page.getByRole("heading", { name: "Pokladna", exact: true })).toBeVisible();
    await expect(
      page.getByRole("link", { name: "Bank account and cash register settings" }),
    ).toHaveAttribute("href", "/bank/accounts");
  });

  test("books an expense paid in cash on the cash register", async ({ page, request }) => {
    const cash = await cashRegister(request);
    const subject = await createContact(request, { name: unique("Papírnictví") });
    const expense = await createExpense(request, { contact_id: subject.id, price: 1210 });
    await page.goto(`/expenses/${expense.id}?dialog=payment`);

    await page.getByLabel("Bank account").selectOption({ label: "Pokladna (CZK)" });
    await page.getByRole("button", { name: "Paid today" }).click();
    await expect(page.getByRole("heading", { name: "The payment was recorded." })).toBeVisible();

    await page.goto(`/bank/accounts/${cash.id}`);
    const row = page.getByRole("row").filter({ hasText: expense.number });
    await expect(row).toContainText(/-CZK\s1,210\.00/);
    await expect(row.getByRole("link", { name: subject.name })).toBeVisible();

    await deleteExpensePayments(request, expense.id);
    const after = await ledger(request, cash.id);
    expect(after.movements.some((m) => m.document?.number === expense.number)).toBe(false);
  });

  test("puts an invoice payment on its bank account", async ({ request }) => {
    const account = await createBankAccount(request, {
      name: unique("Account"),
      number: "2000145399/0800",
      currency: "CZK",
    });
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 2500 });
    await recordInvoicePayment(request, invoice.id, {
      paid_on: today(),
      amount: "2500",
      bank_account_id: account.id,
    });

    const { account: summary, movements } = await ledger(request, account.id);
    expect(movements).toHaveLength(1);
    expect(movements[0]!.amount).toBe("2500.00");
    expect(movements[0]!.document?.number).toBe(invoice.number);
    expect(summary.balance).toBe("2500.00");
  });

  test("an invoice payment names its cash register after it is deactivated", async ({
    page,
    request,
  }) => {
    const register = await createCashRegister(request, {
      name: unique("Stará pokladna"),
      currency: "CZK",
    });
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 900 });
    await recordInvoicePayment(request, invoice.id, {
      amount: "400",
      bank_account_id: register.id,
    });
    await updateLedgerAccount(request, register.id, { active: false });

    await page.goto(`/invoices/${invoice.id}`);
    await expect(page.getByRole("row").filter({ hasText: register.name })).toContainText(/400\.00/);
  });

  test("records, edits and deletes a manual movement", async ({ page, request }) => {
    const register = await createCashRegister(request, {
      name: unique("Příruční pokladna"),
      currency: "CZK",
      initial_balance: "1000",
    });
    const note = unique("Poštovné");
    await page.goto("/bank");
    await page.getByRole("button", { name: `New transaction – ${register.name}` }).click();
    await expect(
      page.getByRole("heading", { name: `New transaction – ${register.name}` }),
    ).toBeVisible();
    await expect(page.getByLabel("Variable symbol")).toHaveCount(0);
    await page.getByLabel("Amount in CZK").fill("-100");
    await page.getByLabel("Note").fill(note);
    const paidOn = page.locator("#paidOn");
    await paidOn.fill("31.02.2026");
    await page.getByRole("button", { name: "Save transaction" }).click();
    await expect(paidOn).toHaveValue("31.02.2026");
    await expect(paidOn).toHaveAttribute("aria-invalid", "true");
    expect((await ledger(request, register.id)).movements).toHaveLength(0);
    await paidOn.fill(today());
    await page.getByRole("button", { name: "Save transaction" }).click();

    await expect(page.getByText("Transaction saved.")).toBeVisible();
    await expect(page).toHaveURL(new RegExp(`/bank/accounts/${register.id}$`));
    expect((await ledger(request, register.id)).account.balance).toBe("900.00");
    const row = page.getByRole("row").filter({ hasText: note });
    await row.getByRole("link", { name: "Transaction" }).click();
    await expect(
      page.getByRole("heading", { name: `Transaction details – ${register.name}` }),
    ).toBeVisible();
    await page.getByLabel("Amount in CZK").fill("-150");
    const saved = page.waitForResponse(
      (r) => r.request().method() === "PUT" && r.url().includes("/bank/movements/"),
    );
    await page.getByRole("button", { name: "Update" }).click();
    await saved;
    await expect(page.getByText("Transaction saved.").first()).toBeVisible();
    await page.goto(`/bank/accounts/${register.id}`);
    await expect(page.getByRole("row").filter({ hasText: note })).toContainText(/-CZK\s150\.00/);

    await page
      .getByRole("row")
      .filter({ hasText: note })
      .getByRole("link", { name: "Transaction" })
      .click();
    await page.getByRole("button", { name: "Delete" }).click();
    await expect(page.getByText("Delete this transaction?")).toBeVisible();
    await page.getByRole("button", { name: "Confirm" }).click();
    await expect(page.getByText("Transaction deleted.")).toBeVisible();
    await expect(page.getByRole("row").filter({ hasText: note })).toHaveCount(0);
  });

  test("exports the movements of a date range as CSV", async ({ page, request }) => {
    const register = await createCashRegister(request, {
      name: unique("Pokladna export"),
      currency: "CZK",
    });
    await addMovement(request, register.id, {
      paid_on: "2026-03-05",
      amount: "250.50",
      note: "Sale",
    });
    await addMovement(request, register.id, {
      paid_on: "2026-05-05",
      amount: "-40",
      note: "Mimo rozsah",
    });

    const res = await request.get(
      `${webUrl}/bank/accounts/${register.id}/export?from=2026-03-01&to=2026-03-31`,
    );
    expect(res.headers()["content-type"]).toContain("text/csv");
    const csv = await res.text();
    expect(csv).toContain("Payment date,Amount,Currency,Source");
    expect(csv).toContain("2026-03-05,250.50,CZK,Transaction,,,,Sale");
    expect(csv).not.toContain("Mimo rozsah");

    await page.goto("/bank");
    await page
      .getByRole("region", { name: register.name })
      .getByRole("link", { name: "Export", exact: true })
      .click();
    await expect(page.getByRole("heading", { name: register.name })).toBeVisible();
    await expect(page.getByRole("button", { name: "Export", exact: true })).toBeVisible();
    await expect(page.getByRole("row").filter({ hasText: "Sale" })).toBeVisible();
  });

  test("refuses a payment from an account in another currency", async ({ request }) => {
    const eur = await createCashRegister(request, { name: unique("EUR"), currency: "EUR" });
    const expense = await createExpense(request);
    const res = await app(request).send("POST", `/expenses/${expense.id}/payments`, {
      paid_on: today(),
      amount: "1000",
      bank_account_id: eur.id,
    });
    expect(res.status).toBe(400);
    expect((res.body as { code: string }).code).toBe("PAYMENT_ACCOUNT_CURRENCY");
  });
});
