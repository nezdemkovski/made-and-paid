import { expect, test } from "../fixtures/test";

import { createBankAccount } from "../fixtures/bank";
import { unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createInvoice, recordInvoicePayment } from "../fixtures/invoices";

test.describe("invoice list rows", () => {
  test("marks an invoice viewed once the client opens the web invoice", async ({
    browser,
    page,
    request,
  }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 1500 });

    await page.goto(`/public/invoices/${invoice.token}`);
    await expect(page.getByRole("heading", { name: /Online invoice/ })).toBeVisible();
    await page.goto(`/invoices?q=${encodeURIComponent(subject.name)}`);
    await expect(page.getByText("Not viewed by the client")).toBeAttached();

    const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const client = await context.newPage();
    await client.goto(`/public/invoices/${invoice.token}`);
    await expect(client.getByRole("heading", { name: /Online invoice/ })).toBeVisible();
    await context.close();

    await page.reload();
    await expect(page.getByLabel("Viewed by the client")).toBeVisible();
    await page.goto(`/invoices/${invoice.id}`);
    await expect(page.getByText("Viewed by the client")).toBeVisible();
  });

  test("shows a partial payment and when the invoice is due", async ({ page, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 4000 });
    await recordInvoicePayment(request, invoice.id, { amount: "1000", mark_as_paid: false });

    await page.goto(`/invoices?q=${encodeURIComponent(subject.name)}`);

    await expect(
      page.getByRole("img", { name: /Paid CZK\s1,000\.00, balance due CZK\s3,000\.00/ }),
    ).toBeVisible();
    await expect(page.getByText("Issued").filter({ visible: true })).toBeVisible();
    const due = page.getByText(/^\d\d\/\d\d\/\d\d$/).filter({ visible: true });
    await expect(async () => {
      await page.mouse.move(0, 0);
      await due.hover();
      await expect(page.getByText("Due in 14 days")).toBeVisible({ timeout: 1000 });
    }).toPass();
  });

  test("sends by email from the row menu", async ({ page, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id });
    const list = `/invoices?q=${encodeURIComponent(subject.name)}`;

    await page.goto(list);
    await page.getByRole("button", { name: `More actions for ${invoice.number}` }).click();
    await page.getByRole("menuitem", { name: "Send by email…" }).click();

    const dialog = page.getByRole("dialog");
    await expect(
      dialog.getByRole("heading", { name: `Send invoice ${invoice.number}` }),
    ).toBeVisible();
    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}\\?dialog=`));
    await dialog.getByRole("button", { name: "Cancel" }).click();
    await expect(dialog).toHaveCount(0);
  });

  test("records a payment from the row menu", async ({ page, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 2000 });
    const list = `/invoices?q=${encodeURIComponent(subject.name)}`;

    await page.goto(list);
    await page.getByRole("button", { name: `More actions for ${invoice.number}` }).click();
    await page.getByRole("menuitem", { name: "Record payment…" }).click();
    const dialog = page.getByRole("dialog", {
      name: `Record payment for invoice ${invoice.number}`,
    });
    await dialog.getByRole("button", { name: "Paid today" }).click();

    await expect(dialog).toHaveCount(0);
    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
    await expect(page.getByText("The payment was recorded.")).toBeVisible();
    await page.goto(list);
    await expect(page.getByText("Paid")).toBeVisible();
  });

  test("lists received payments with their account and what is left to pay", async ({
    page,
    request,
  }) => {
    const name = unique("Account");
    const account = await createBankAccount(request, {
      name,
      number: "2000145399/0800",
      currency: "CZK",
    });
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 5000 });
    await recordInvoicePayment(request, invoice.id, {
      amount: "2000",
      mark_as_paid: false,
      bank_account_id: account.id,
    });

    await page.goto(`/invoices/${invoice.id}`);

    await expect(page.getByRole("heading", { name: "Payments received" })).toBeVisible();
    await expect(page.getByRole("columnheader", { name: "Bank account" })).toBeVisible();
    await expect(page.getByRole("cell", { name: account.name })).toBeVisible();
    await expect(page.getByText("Total paid")).toBeVisible();
    await expect(page.getByText("Left to pay")).toBeVisible();
    await expect(page.getByText("CZK 3,000.00").first()).toBeVisible();

    await page.goto(`/invoices/${invoice.id}?dialog=payment`);
    await expect(page.getByRole("dialog").getByText("Left to pay")).toBeVisible();
  });
});
