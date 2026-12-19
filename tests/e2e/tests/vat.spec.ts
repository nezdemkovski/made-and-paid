import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { createAccount, updateCompany } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, today, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { line as documentLine } from "../fixtures/documents";
import { createExpense } from "../fixtures/expenses";
import { createInvoice as storeInvoice } from "../fixtures/invoices";
import { webUrl } from "../scripts/stack";

test.describe.configure({ mode: "serial" });

let api: APIRequestContext;
let acc: Account;
let contactId: number;

const line = (unit_price: string, vat_rate: string, quantity = "1") =>
  documentLine(unit_price, "Service", { vat_rate, quantity });

const createInvoice = (data: Record<string, unknown>) =>
  storeInvoice(api, { contact_id: contactId, issued_on: today(), ...data });

const me = async () => {
  const props = await app(api).props("/invoices/create");
  return { vatRates: props.vatRates as number[], localCurrency: props.account.local_currency };
};

test.beforeAll(async () => {
  acc = await createAccount("VAT payer", {
    name: "Plátce DPH s.r.o.",
    country: "CZ",
    identities: [{ type: "cz-ico", code: "87654326" }],
    vat_no: "CZ87654326",
    vat_mode: "vat_payer",
  });
  api = acc.request;
  const contact = await createContact(api, {
    name: "Zákazník a.s.",
    country: "CZ",
    vat_no: "CZ12345679",
    identities: [],
  });
  contactId = contact.id;
});

test.afterAll(async () => {
  await api?.dispose();
});

test.describe("VAT for a VAT payer", () => {
  test.beforeEach(async ({ context }) => {
    await context.clearCookies();
    await context.addCookies((await api.storageState()).cookies);
  });

  test("offers the VAT rates of the account's country from GOBL", async () => {
    const { vatRates, localCurrency } = await me();

    expect(vatRates).toEqual([21, 12, 0]);
    expect(localCurrency).toBe("CZK");
  });

  test("refuses a country without a country module and keeps the company's", async () => {
    await expect(updateCompany(api, { country: "DE" })).rejects.toThrow(/422.*"country"/);
    const { vatRates, localCurrency } = await me();

    expect(localCurrency).toBe("CZK");
    expect(vatRates).toEqual([21, 12, 0]);
  });

  test("adds VAT per rate over the sum of bases", async ({ page }) => {
    const inv = await createInvoice({
      lines: [line("1000", "21", "3"), line("250.555", "12", "2")],
    });

    expect(inv.vat_rows.map((r: any) => [r.rate, r.base, r.vat])).toEqual([
      ["21", "3000.00", "630.00"],
      ["12", "501.11", "60.13"],
    ]);
    expect(inv.total).toBe("4191.24");
    await page.goto(`${webUrl}/invoices/${inv.id}`);
    await expect(page.getByRole("cell", { name: /250[.,]555/ })).toBeVisible();
  });

  test("takes VAT out of gross prices top-down", async () => {
    const inv = await createInvoice({
      vat_price_mode: "from_total_with_vat",
      lines: [line("1000", "21", "3"), line("250.555", "12", "2")],
    });

    expect(inv.vat_rows.map((r: any) => [r.rate, r.base, r.vat])).toEqual([
      ["21", "2479.34", "520.66"],
      ["12", "447.42", "53.69"],
    ]);
    expect(inv.total).toBe("3501.11");
  });

  test("keeps the goods supply code when editing a recurring invoice", async ({ page }) => {
    const buyer = await createContact(api, {
      name: unique("Buyer GmbH"),
      country: "DE",
      vat_no: "DE123456788",
    });
    const name = unique("Goods");
    await page.goto("/generators/create?recurring=true");
    await page.getByLabel("Template name").fill(name);
    await page.getByRole("combobox", { name: "Client" }).fill(buyer.name);
    await page.getByRole("option", { name: new RegExp(buyer.name) }).click();
    await page.getByRole("button", { name: "More options" }).click();
    await page.getByRole("switch", { name: "Reverse charge" }).click();
    await page.getByLabel("Supply code").fill("0");
    await page.getByRole("textbox", { name: "Description" }).fill("Goods");
    await page.getByRole("textbox", { name: "Unit price" }).fill("500");
    await page.getByRole("button", { name: "Create recurring invoice" }).click();
    await expect(page.getByRole("heading", { name: `Recurring invoice ${name}` })).toBeVisible();
    await page.goto(page.url() + "/edit");
    await page.getByRole("button", { name: "More options" }).click();
    await expect(page.getByLabel("Supply code")).toHaveValue("0");
  });

  test("charges no VAT in reverse charge", async () => {
    const inv = await createInvoice({
      transferred_tax_liability: true,
      lines: [line("1000", "21")],
    });

    expect([inv.vat_total, inv.total]).toEqual(["0.00", "1000.00"]);
  });

  test("sums VAT in CZK for a foreign-currency invoice", async () => {
    const inv = await createInvoice({
      currency: "EUR",
      exchange_rate: "24.41",
      lines: [line("100", "21")],
    });

    expect(inv.vat_rows[0]).toMatchObject({
      vat: "21.00",
      vat_local: "512.61",
      base_local: "2441.00",
    });
  });

  test("self-assesses VAT on a reverse-charge expense without paying it", async () => {
    const expense = await createExpense(api, {
      issued_on: today(),
      transferred_tax_liability: true,
      lines: [line("1000", "21")],
    });

    expect([expense.vat_total, expense.total]).toEqual(["210.00", "1000.00"]);
  });

  test("shows the VAT summary while editing the lines", async ({ page }) => {
    await page.goto("/invoices/create");

    await page.getByRole("textbox", { name: "Description" }).fill("Konzultace");
    await page.getByRole("textbox", { name: "Unit price" }).fill("1000");
    await page.getByRole("combobox", { name: "VAT rate" }).selectOption("12");

    const summary = page.getByRole("table").filter({ hasText: "Rate" });
    await expect(summary.getByRole("row", { name: /12 %/ })).toContainText(/CZK\s120\.00/);
    await expect(page.getByText(/CZK\s1,120\.00/).last()).toBeVisible();
  });

  test("switches the form to prices with VAT", async ({ page }) => {
    await page.goto("/invoices/create");

    await page.getByRole("textbox", { name: "Unit price" }).fill("1210");
    await page.getByRole("button", { name: "Including VAT" }).click();

    const summary = page.getByRole("table").filter({ hasText: "Rate" });
    await expect(summary.getByRole("row", { name: /21 %/ })).toContainText(/CZK\s1,000\.00/);
    await expect(summary.getByRole("row", { name: /21 %/ })).toContainText(/CZK\s210\.00/);
  });

  test("prints the reverse-charge note on the invoice", async ({ page }) => {
    const inv = await createInvoice({
      transferred_tax_liability: true,
      lines: [line("500", "21")],
    });

    await page.goto(`/invoices/${inv.id}/html`);

    await expect(page.getByText("Daň odvede zákazník.")).toBeVisible();
  });

  test.describe("VAT number check", () => {
    test("refuses a contact whose VAT number fails its country's rules", async () => {
      const res = await app(api).send("POST", "/contacts", {
        type: "customer",
        name: unique("Překlep s.r.o."),
        country: "CZ",
        vat_no: "CZ12345678",
      });

      expect(res.status, res.text).toBe(422);
      const body = res.body as { errors: Record<string, string[]> };
      expect(Object.keys(body.errors ?? {}), res.text).toEqual(["vat_no"]);
    });

    test("says what is wrong on the contact form", async ({ page }) => {
      await page.goto(`${webUrl}/contacts/create`);

      await page
        .getByRole("textbox", { name: "Company name or full name" })
        .fill(unique("Překlep s.r.o."));
      await page.getByRole("textbox", { name: "VAT ID", exact: true }).fill("CZ12345678");
      await page.getByRole("button", { name: "Create contact" }).click();

      await expect(page.getByText("The vat no is not a valid VAT number.")).toBeVisible();
      await expect(page).toHaveURL(/\/contacts\/create/);
    });
  });
});
