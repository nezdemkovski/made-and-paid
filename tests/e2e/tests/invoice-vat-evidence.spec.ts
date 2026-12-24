import { expect, test } from "../fixtures/test";
import { createAccount } from "../fixtures/accounts";
import { app, inDays } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createInvoice, invoiceOf } from "../fixtures/invoices";

test.use({
  // oxlint-disable-next-line no-empty-pattern
  storageState: async ({}, use) => {
    const { request } = await createAccount("VAT evidence", {
      identities: [{ type: "cz-ico", code: "87654326" }],
      vat_no: "CZ87654326",
      vat_mode: "vat_payer",
    });
    try {
      await use(await request.storageState());
    } finally {
      await request.dispose();
    }
  },
});

test("records an explicit intra-community delivery and clears it when VAT changes", async ({
  page,
  request,
}) => {
  const buyer = await createContact(request, {
    country: "DE",
    identities: [],
    vat_no: "DE123456788",
  });
  await page.goto("/invoices/create");
  await page.getByRole("combobox", { name: "Client" }).fill(buyer.name);
  await page.getByRole("option", { name: new RegExp(buyer.name) }).click();
  await page.getByRole("textbox", { name: "Description" }).fill("Goods shipped to Berlin");
  await page.getByRole("textbox", { name: "Unit price" }).fill("100");
  const rate = page.getByRole("combobox", { name: "VAT rate" });
  const treatment = page.getByRole("combobox", { name: "VAT treatment" });
  await rate.selectOption("0");
  await expect(treatment).toHaveValue("");
  await treatment.selectOption("intra-community");
  await rate.selectOption("21");
  await expect(treatment).toHaveCount(0);
  await rate.selectOption("0");
  await expect(treatment).toHaveValue("");
  await treatment.selectOption("intra-community");
  await page.getByRole("button", { name: "Create invoice", exact: true }).click();
  await expect(page).toHaveURL(/\/invoices\/\d+$/);
  const id = Number(page.url().split("/").pop());
  expect((await invoiceOf(request, id)).lines[0].vat_treatment).toBe("intra-community");
  await page.goto(`/invoices/${id}/edit`);
  await expect(treatment).toHaveValue("intra-community");
});

test("applies a partial proforma payment only to the selected VAT band", async ({
  page,
  request,
}) => {
  const buyer = await createContact(request);
  const proforma = await createInvoice(request, {
    contact_id: buyer.id,
    document_type: "proforma",
    proforma_followup: "tax_document",
    lines: [line("10000", "Design", { vat_rate: "21" }), line("2000", "Goods", { vat_rate: "12" })],
  });
  await page.goto(`/invoices/${proforma.id}?dialog=payment`);
  await page.locator("#amount").fill("1120");
  await page.getByLabel("VAT allocation").selectOption("12");
  await page.getByRole("button", { name: /Paid today|Record payment/ }).click();
  await expect(page).toHaveURL(new RegExp(`/invoices/${proforma.id}$`));
  const source = await invoiceOf(request, proforma.id);
  const taxDocument = await invoiceOf(request, source.related[0].id);
  expect(taxDocument.document_type).toBe("tax_document");
  expect(taxDocument.vat_rows).toMatchObject([{ rate: "12", base: "1000.00", vat: "120.00" }]);
});

test("keeps an earlier supply date on the paid final invoice", async ({ page, request }) => {
  const buyer = await createContact(request);
  const proforma = await createInvoice(request, {
    contact_id: buyer.id,
    document_type: "proforma",
    proforma_followup: "final_invoice_paid",
    lines: [line("100", "Goods", { vat_rate: "21" })],
  });
  await page.goto(`/invoices/${proforma.id}?dialog=payment`);
  const delivery = inDays(-2);
  await page.getByLabel("Taxable supply date").fill(delivery.split("-").toReversed().join("."));
  await page.getByRole("button", { name: "Paid today" }).click();
  await expect(page).toHaveURL(new RegExp(`/invoices/${proforma.id}$`));
  const source = await invoiceOf(request, proforma.id);
  const final = await invoiceOf(request, source.related[0].id);
  expect(final.taxable_fulfillment_due).toBe(delivery);
  expect(final.paid_on).toBe(inDays(0));
});

test("keeps an inclusive fixed exchange rate window after saving", async ({ page, request }) => {
  await page.goto("/settings/exchange-rates");
  await page.getByRole("button", { name: "Add rate" }).click();
  await page.getByLabel("Currency").selectOption("EUR");
  await page.getByLabel("Rate", { exact: true }).fill("24.285");
  await page.getByLabel("Valid from").fill("12.01.2026");
  await page.getByLabel("Valid through").fill("31.01.2026");
  await page.getByRole("button", { name: "Save rate" }).click();
  await expect(page.getByText("The exchange rate was added.")).toBeVisible();
  expect((await app(request).props("/settings/exchange-rates")).rates).toMatchObject([
    { currency: "EUR", valid_from: "2026-01-12", valid_until: "2026-01-31" },
  ]);
});

test("refreshes a saved invoice quote when the tax point moves into another period", async ({
  page,
  request,
}) => {
  const buyer = await createContact(request);
  const api = app(request);
  for (const [from, until, rate] of [
    ["2026-01-01", "2026-01-31", "24.285"],
    ["2026-02-01", "2026-02-28", "25.15"],
  ]) {
    await api.expectOk("POST", "/settings/exchange-rates", {
      currency: "EUR",
      valid_from: from,
      valid_until: until,
      rate,
    });
  }
  const invoice = await createInvoice(request, {
    contact_id: buyer.id,
    issued_on: "2026-01-31",
    taxable_fulfillment_due: "2026-01-31",
    currency: "EUR",
    exchange_rate: "24.285",
  });
  await page.goto(`/invoices/${invoice.id}/edit`);
  const quote = page.getByLabel("Exchange rate", { exact: true }).first();
  await expect(quote).toHaveValue("24.285");
  await page.locator("#taxable").fill("01.02.2026");
  await page.locator("#taxable").blur();
  await expect(quote).toHaveValue("25.15");
});

test("keeps an unspecified advance out of automatic tax documents", async ({ page, request }) => {
  const buyer = await createContact(request);
  const p = await createInvoice(request, {
    contact_id: buyer.id,
    document_type: "proforma",
    proforma_followup: "none",
    lines: [line("200", "Future work", { vat_rate: "21" })],
  });
  await page.goto(`/invoices/${p.id}?dialog=payment`);
  await page.locator("#amount").fill("121");
  await page.getByRole("switch", { name: "Supply not yet identified" }).click();
  await page.getByRole("button", { name: /Paid today|Record payment/ }).click();
  await expect(page).toHaveURL(new RegExp(`/invoices/${p.id}$`));
  await expect(page.getByText("Supply not yet identified", { exact: true })).toBeVisible();
  expect((await invoiceOf(request, p.id)).payments).toMatchObject([
    { unspecified_advance: true, can_issue_tax_document: false },
  ]);
});
