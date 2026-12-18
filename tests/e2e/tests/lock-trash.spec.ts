import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { createContact } from "../fixtures/contacts";
import { createExpense as newExpense } from "../fixtures/expenses";
import {
  createInvoice,
  deleteInvoice,
  invoiceOf,
  lockInvoice,
  recordInvoicePayment,
} from "../fixtures/invoices";

const createExpense = (request: APIRequestContext) => newExpense(request, { price: "300" });

const newInvoice = async (request: APIRequestContext) => {
  const subject = await createContact(request);
  const invoice = await createInvoice(request, { contact_id: subject.id });
  return { ...invoice, number: invoice.number! };
};

test.describe("invoice lock", () => {
  test("locks an invoice from the detail menu", async ({ page, request }) => {
    const invoice = await newInvoice(request);
    await page.goto(`/invoices/${invoice.id}`);

    await page.getByRole("button", { name: "More" }).click();
    await page.getByRole("menuitem", { name: "Lock invoice" }).click();

    await expect(page.getByText("The invoice was locked.")).toBeVisible();
    await expect(page.getByText("Locked", { exact: true })).toBeVisible();
    await expect(page.getByRole("link", { name: "Upravit" })).toHaveCount(0);
  });

  test("offers no delete on a locked invoice", async ({ page, request }) => {
    const invoice = await newInvoice(request);
    await lockInvoice(request, invoice.id);
    await page.goto(`/invoices/${invoice.id}`);

    await page.getByRole("button", { name: "More" }).click();

    await expect(page.getByRole("menuitem", { name: "Unlock" })).toBeVisible();
    await expect(page.getByRole("menuitem", { name: "Delete invoice" })).toHaveCount(0);
  });

  test("sends the edit page of a locked invoice back to its detail", async ({ page, request }) => {
    const invoice = await newInvoice(request);
    await lockInvoice(request, invoice.id);

    await page.goto(`/invoices/${invoice.id}/edit`);

    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
  });

  test("still records a payment on a locked invoice", async ({ request }) => {
    const invoice = await newInvoice(request);
    await lockInvoice(request, invoice.id);

    const paid = await recordInvoicePayment(request, invoice.id, { amount: "100" });

    expect(paid.paid_amount).toBe("100.00");
  });
});

test.describe("invoice trash", () => {
  test("moves a deleted invoice to the trash", async ({ page, request }) => {
    const invoice = await newInvoice(request);
    await page.goto(`/invoices/${invoice.id}`);

    await page.getByRole("button", { name: "More" }).click();
    await page.getByRole("menuitem", { name: "Delete invoice" }).click();
    await expect(page).toHaveURL(/\/invoices$/);
    await page.getByRole("link", { name: "Trash" }).click();

    await expect(page.getByRole("heading", { name: "Invoice trash" })).toBeVisible();
    await expect(page.getByRole("link", { name: invoice.number })).toBeVisible();
  });

  test("restores an invoice from the trash", async ({ page, request }) => {
    const invoice = await newInvoice(request);
    await deleteInvoice(request, invoice.id);
    await page.goto("/trashed-invoices");

    await page
      .getByRole("listitem")
      .filter({ hasText: invoice.number })
      .getByRole("button", { name: "Restore" })
      .click();

    await expect(page.getByRole("link", { name: invoice.number })).toHaveCount(0);
    const restored = await invoiceOf(request, invoice.id);
    expect(restored.deleted_at).toBeNull();
  });

  test("deletes an invoice from the trash for good", async ({ page, request }) => {
    const invoice = await newInvoice(request);
    await deleteInvoice(request, invoice.id);
    await page.goto("/trashed-invoices");

    await page
      .getByRole("listitem")
      .filter({ hasText: invoice.number })
      .getByRole("button", { name: "Delete permanently" })
      .click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Delete permanently" }).click();

    await expect(page.getByRole("link", { name: invoice.number })).toHaveCount(0);
  });
});

test.describe("expense lock and trash", () => {
  test("locks an expense and hides its edit button", async ({ page, request }) => {
    const expense = await createExpense(request);
    await page.goto(`/expenses/${expense.id}`);

    await page.getByRole("button", { name: "Lock" }).click();

    await expect(page.getByText("Locked", { exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Upravit" })).toHaveCount(0);
  });

  test("restores a deleted expense from the trash", async ({ page, request }) => {
    const expense = await createExpense(request);
    await page.goto(`/expenses/${expense.id}`);
    await page.getByRole("button", { name: "More" }).click();
    await page.getByRole("menuitem", { name: "Delete expense" }).click();
    await expect(page).toHaveURL(/\/expenses$/);
    await page.goto("/trashed-expenses");

    await page
      .getByRole("listitem")
      .filter({ hasText: expense.number })
      .getByRole("button", { name: "Restore" })
      .click();

    await expect(page.getByRole("link", { name: expense.number })).toHaveCount(0);
    await page.goto("/expenses");
    await expect(page.getByRole("link", { name: expense.number })).toBeVisible();
  });
});
