import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { ledgerAccounts } from "../fixtures/bank";
import { createExpense, recordExpensePayment } from "../fixtures/expenses";
import { createInvoice, recordInvoicePayment } from "../fixtures/invoices";

const register = async (request: APIRequestContext) =>
  (await ledgerAccounts(request)).find((account) => account.kind === "cash")!.id;

const invoice = async (
  request: APIRequestContext,
  price: string,
  extra: Record<string, unknown> = {},
) => {
  const subject = await createContact(request);
  const created = await createInvoice(request, {
    contact_id: subject.id,
    payment_method: "cash",
    lines: [line(price, "Oprava kola", { unit_name: "ks" })],
    ...extra,
  });
  return { ...created, number: created.number! };
};

test.describe("printouts", () => {
  test("prints a cash receipt with the amount in Czech words", async ({ page, request }) => {
    const inv = await invoice(request, "920.5");
    await page.goto(`/invoices/${inv.id}`);
    await expect(page.getByRole("button", { name: "Cash receipt" })).toHaveCount(0);
    await recordInvoicePayment(request, inv.id, {
      amount: "920.50",
      bank_account_id: await register(request),
    });
    await page.goto(`/invoices/${inv.id}`);

    await page.getByRole("button", { name: "Cash receipt" }).click();

    await expect(
      page.getByRole("heading", { name: `Příjmový pokladní doklad k faktuře č. ${inv.number}` }),
    ).toHaveCount(2);
    await expect(
      page.getByText("— Devět set dvacet korun českých a 50 haléřů —").first(),
    ).toBeVisible();
  });

  test("words the amount in English for an English invoice", async ({ page, request }) => {
    const inv = await invoice(request, "1234", { language: "en" });
    await recordInvoicePayment(request, inv.id, {
      amount: "1234",
      bank_account_id: await register(request),
    });

    await page.goto(`/invoices/${inv.id}`);
    await page.getByRole("button", { name: "Cash receipt" }).click();

    await expect(
      page.getByText("— One thousand two hundred thirty-four Czech crowns —").first(),
    ).toBeVisible();
  });

  test("an English delivery note keeps the customer's local tax ID and exact unit price", async ({
    page,
    request,
  }) => {
    const customer = await createContact(request, {
      country: "SK",
      identities: [
        { type: "sk-ico", code: "12345678" },
        { type: "sk-dic", code: "2021234567" },
      ],
    });
    const inv = await createInvoice(request, {
      contact_id: customer.id,
      language: "en",
      lines: [line("123.456", "Service")],
    });
    await page.goto(`/invoices/${inv.id}`);
    await page.getByRole("button", { name: "Delivery note" }).click();
    const sheet = page.getByRole("dialog").locator("[contenteditable]");
    await expect(sheet).toContainText("Registration number: 12345678");
    await expect(sheet).toContainText("Local tax ID: 2021234567");
    await expect(sheet).toContainText("123.456");
    await expect(sheet).toHaveAttribute("lang", "en-GB");
  });

  test("prints a delivery note with or without prices", async ({ page, request }) => {
    const inv = await invoice(request, "4500");
    await page.goto(`/invoices/${inv.id}`);
    await page.getByRole("button", { name: "Delivery note" }).click();
    const print = page.getByRole("dialog");

    await expect(print.getByRole("heading", { name: `Dodací list ${inv.number}` })).toBeVisible();
    await expect(print.getByRole("columnheader", { name: "Cena za MJ" })).toBeVisible();
    await print.getByRole("switch", { name: "Show prices" }).click();
    await expect(print.getByRole("columnheader", { name: "Cena za MJ" })).toHaveCount(0);
    await print.getByRole("button", { name: "Order" }).click();
    await expect(
      print.getByRole("heading", { name: `Potvrzení objednávky ${inv.number}` }),
    ).toBeVisible();
  });

  test("prints an expense voucher", async ({ page, request }) => {
    const expense = await createExpense(request, {
      price: "2001",
      name: "Papír",
      payment_method: "cash",
    });

    await recordExpensePayment(request, expense.id, {
      amount: "2001",
      bank_account_id: await register(request),
    });
    await page.goto(`/expenses/${expense.id}`);
    await page.getByRole("button", { name: "Cash disbursement voucher" }).click();

    await expect(
      page.getByRole("heading", {
        name: `Výdajový pokladní doklad k nákladu č. ${expense.number}`,
      }),
    ).toHaveCount(2);
    await expect(page.getByText("— Dva tisíce jedna korun českých —").first()).toBeVisible();
  });
});
