import { expect, test } from "../fixtures/test";
import { currentMonth, currentYear } from "../fixtures/app";

import { createContact } from "../fixtures/contacts";
import { createExpense } from "../fixtures/expenses";
import { createInvoice } from "../fixtures/invoices";
import { createSeries, nextNumber } from "../fixtures/numbering";

const uniquePrefix = () =>
  Array.from({ length: 5 }, () => String.fromCharCode(65 + Math.floor(Math.random() * 26))).join(
    "",
  );

test.describe("number series", () => {
  test("adds a series with the simple editor", async ({ page }) => {
    const prefix = uniquePrefix();
    await page.goto("/settings/number-series");

    await page
      .locator("main nav")
      .getByRole("button", { name: /^Estimates/ })
      .first()
      .click();
    await page.getByRole("button", { name: "New number series" }).click();
    await expect(page.getByRole("combobox", { name: "Document type", exact: true })).toHaveValue(
      "estimate",
    );
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("button", { name: "Yes", exact: true }).click();
    await dialog.getByLabel("Prefix").fill(prefix);
    await dialog.getByRole("button", { name: "Save" }).click();

    const year = currentYear();
    const month = String(currentMonth()).padStart(2, "0");
    await expect(
      page
        .locator("main nav")
        .getByRole("button", { name: new RegExp(`Estimates.*${prefix}${year}-${month}-0001`) }),
    ).toHaveAttribute("aria-pressed", "true");
    await expect(page.locator("output").getByText(`${prefix}${year}-${month}-0001`)).toBeVisible();
    await expect(page.getByText(`${prefix}${year}-${month}-0002`)).toBeVisible();
  });

  test("refuses a hand-written format with a slash", async ({ page }) => {
    await page.goto("/settings/number-series");

    await page.getByRole("button", { name: "New number series" }).first().click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("button", { name: "Enter a custom format" }).click();
    await dialog.getByLabel("Number format").fill("#yyyy#/#dddd#");

    await expect(
      dialog.getByText(/^Outside tokens only dashes, digits and capitals A–Z are allowed/),
    ).toBeVisible();
    await expect(dialog.getByRole("button", { name: "Save" })).toBeDisabled();
  });

  test("numbers an invoice from the series picked on the form", async ({ page, request }) => {
    const prefix = uniquePrefix();
    const series = await createSeries(request, "invoice", `${prefix}#yy#-#ddd#`);
    const subject = await createContact(request);
    await page.goto("/invoices/create");

    await page.getByLabel("Number series").selectOption(String(series.id));
    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByRole("textbox", { name: "Description" }).fill("Práce");
    await page.getByRole("textbox", { name: "Unit price" }).fill("500");
    await page.getByRole("button", { name: "Create invoice", exact: true }).click();

    await expect(page.getByRole("heading", { level: 1 })).toContainText(series.first);
  });

  test("rejects an invoice number that is already taken", async ({ page, request }) => {
    const subject = await createContact(request);
    const existing = await createInvoice(request, { contact_id: subject.id });
    await page.goto("/invoices/create");

    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByRole("button", { name: "Change" }).first().click();
    await page.getByLabel("Invoice number").fill(existing.number!);
    await page.getByRole("textbox", { name: "Description" }).fill("Duplicitní");
    await page.getByRole("textbox", { name: "Unit price" }).fill("100");
    await page.getByRole("button", { name: "Create invoice", exact: true }).click();

    await expect(page.getByText("Another document already uses this number").first()).toBeVisible();
    await expect(page).toHaveURL(/\/invoices\/create/);
  });

  test("restarts the sequence every month when the format has the month", async ({ request }) => {
    const prefix = uniquePrefix();
    const series = await createSeries(request, "expense", `${prefix}#yyyy##mm##ddd#`);

    const next = await nextNumber(request, {
      type: "expense",
      series_id: series.id,
      issued_on: "2031-02-10",
    });

    expect(next.number).toBe(`${prefix}203102001`);
  });

  test("derives the variable symbol from the last ten digits", async ({ request }) => {
    const series = await createSeries(request, "estimate", `${uniquePrefix()}#yyyy##mm#555#dddd#`);

    const next = await nextNumber(request, {
      type: "estimate",
      series_id: series.id,
      issued_on: "2031-02-10",
    });

    expect(next.payment_reference).toBe("1025550001");
  });
});

test.describe("numbering under load", () => {
  test("gives invoices created at the same time distinct numbers", async ({ request }) => {
    const subject = await createContact(request);

    const invoices = await Promise.all(
      Array.from({ length: 6 }, () => createInvoice(request, { contact_id: subject.id })),
    );

    expect(new Set(invoices.map((i) => i.number)).size).toBe(invoices.length);
  });

  test("gives expenses created at the same time distinct numbers", async ({ request }) => {
    const expenses = await Promise.all(
      Array.from({ length: 6 }, () => createExpense(request, { price: "100", name: "Nákup" })),
    );

    expect(new Set(expenses.map((e) => e.number)).size).toBe(expenses.length);
  });
});
