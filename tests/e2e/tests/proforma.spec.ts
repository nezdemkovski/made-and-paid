import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { createAccount, pageFor } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, inDays, today } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import {
  cases,
  expectDocument,
  issueVatPayerProforma,
  money,
  taxRows,
  vatPayerBooks,
  wantTaxRows,
} from "../fixtures/document-cases";
import type { Books, Doc } from "../fixtures/document-cases";
import { line } from "../fixtures/documents";
import {
  createInvoice,
  deleteInvoice,
  invoiceOf,
  payInvoice,
  recordInvoicePayment,
} from "../fixtures/invoices";

type VatRow = { rate: string; base: string; vat: string };
type Related = { id: number; document_type: string; number: string };

const createProforma = async (
  request: APIRequestContext,
  proforma_followup = "final_invoice_paid",
  price = "5000",
) => {
  const subject = await createContact(request);
  const proforma = await createInvoice(request, {
    contact_id: subject.id,
    document_type: "proforma",
    proforma_followup,
    lines: [line(price, "Záloha na web")],
  });
  return { ...proforma, number: proforma.number! };
};

const listed = async (request: APIRequestContext, query: string) =>
  ((await app(request).props(`/invoices?${query}`)).invoices.data as { id: number }[]).map(
    (i) => i.id,
  );

test.describe("proforma flow (non-VAT payer)", () => {
  test("issues a paid final invoice when the proforma is paid in full", async ({
    page,
    request,
  }) => {
    const proforma = await createProforma(request);
    await page.goto(`/invoices/${proforma.id}?dialog=payment`);

    await page.getByRole("button", { name: "Paid today" }).click();
    await page
      .getByRole("listitem")
      .filter({ hasText: /^Invoice\s*\d/ })
      .getByRole("link")
      .click();

    await expect(page.getByRole("heading", { level: 1, name: /^Invoice / })).toBeVisible();
    await expect(page.getByText("Paid deposits")).toBeVisible();
    await expect(
      page.getByRole("link", { name: `From proforma ${proforma.number}` }),
    ).toBeVisible();
    const finalId = Number(page.url().split("/").pop());
    const final = await invoiceOf(request, finalId);
    expect([final.status, final.advances_total, final.payable]).toEqual([
      "paid",
      "5000.00",
      "0.00",
    ]);

    const q = encodeURIComponent(proforma.number);
    expect(await listed(request, `q=${q}`)).not.toContain(proforma.id);
    expect(await listed(request, `filter=proforma&q=${q}`)).toContain(proforma.id);
  });

  test("opens the final invoice to complete for an invoice with supplement", async ({
    page,
    request,
  }) => {
    const proforma = await createProforma(request, "final_invoice");
    await page.goto(`/invoices/${proforma.id}?dialog=payment`);

    await page.getByRole("button", { name: "Paid today" }).click();
    await expect(
      page.getByRole("heading", { name: `Invoice for proforma ${proforma.number}` }),
    ).toBeVisible();
    await page.getByRole("button", { name: "Create invoice", exact: true }).click();

    await expect(page).toHaveURL(/\/invoices\/\d+$/);
    const final = await invoiceOf(request, Number(page.url().split("/").pop()));
    expect([final.advances_total, final.remaining]).toEqual(["5000.00", "0.00"]);
    const source = await invoiceOf(request, proforma.id);
    expect((source.related as Related[]).map((r) => r.id)).toContain(final.id);
  });

  test("issues nothing for the follow-up Nic", async ({ request }) => {
    const proforma = await createProforma(request, "none");

    await payInvoice(request, proforma.id);

    const detail = await invoiceOf(request, proforma.id);
    expect(detail.status).toBe("paid");
    expect(detail.related).toEqual([]);
  });

  test("keeps the payments of a proforma with a final invoice", async ({ request }) => {
    const proforma = await createProforma(request);
    await payInvoice(request, proforma.id);

    const unpaid = await app(request).send("DELETE", `/invoices/${proforma.id}/paid`);
    expect(unpaid.text).toMatch(/PROFORMA_HAS_DOCUMENTS/);
  });
});

test("a German payer can switch from a supply date to a partial advance at one VAT rate", async ({
  browser,
}) => {
  const account = await createAccount("Studio", {
    country: "DE",
    vat_mode: "vat_payer",
    vat_no: "DE123456788",
  });
  const page = await pageFor(browser, account);
  const { request } = account;
  try {
    const buyer = await createContact(request, { country: "AT", identities: [] });
    const proforma = await createInvoice(request, {
      contact_id: buyer.id,
      document_type: "proforma",
      proforma_followup: "final_invoice_paid",
      currency: "EUR",
      lines: [line("100", "Design", { vat_rate: "19" }), line("200", "Books", { vat_rate: "7" })],
    });
    await page.goto(`/invoices/${proforma.id}?dialog=payment`);
    const supply = page.getByLabel("Taxable supply date");
    await supply.fill(inDays(-2).split("-").toReversed().join("."));
    const dialog = page.getByRole("dialog");
    await dialog.getByText("None", { exact: true }).click();
    await expect(supply).toHaveCount(0);
    await expect(page.getByLabel("Supply not yet identified")).toHaveCount(0);
    await dialog.getByText("Tax document", { exact: true }).click();
    await page.locator("#amount").fill("107");
    await page.getByLabel("VAT allocation").selectOption("7");
    await page.getByRole("button", { name: /Paid today|Record payment/ }).click();
    await expect(page).toHaveURL(new RegExp(`/invoices/${proforma.id}$`));
    const source = await invoiceOf(request, proforma.id);
    expect(source.remaining).toBe("226.00");
    const taxDocument = await invoiceOf(request, source.related[0].id);
    expect(taxDocument.document_type).toBe("tax_document");
    expect(taxDocument.vat_rows).toMatchObject([{ rate: "7", base: "100.00", vat: "7.00" }]);
  } finally {
    await page.context().close();
    await request.dispose();
  }
});

const web = (price: string, name = "Website") => line(price, name, { vat_rate: "21" });

test.describe("proforma flow (VAT payer)", () => {
  test.describe.configure({ mode: "serial" });

  let vat: Account;
  let contactId: number;

  test.beforeAll(async () => {
    vat = await createAccount("Plátce", {
      name: "Zálohy s.r.o.",
      identities: [{ type: "cz-ico", code: "11223341" }],
      vat_no: "CZ11223341",
      vat_mode: "vat_payer",
    });
    contactId = (
      await createContact(vat.request, {
        name: "Odběratel DPH",
        identities: [],
        vat_no: "CZ99887762",
      })
    ).id;
  });

  test.afterAll(async () => {
    await vat?.request.dispose();
  });

  test.beforeEach(async ({ context }) => {
    await context.clearCookies();
    await context.addCookies((await vat.request.storageState()).cookies);
  });

  let taxDocumentId: number;

  test("issues a tax document for a partial proforma payment", async () => {
    const proforma = await createInvoice(vat.request, {
      contact_id: contactId,
      document_type: "proforma",
      proforma_followup: "tax_document",
      lines: [web("10000")],
    });

    const paid = await recordInvoicePayment(vat.request, proforma.id, {
      amount: "5000",
      mark_as_paid: false,
    });

    expect([paid.status, paid.remaining]).toEqual(["open", "7100.00"]);
    const detail = await invoiceOf(vat.request, proforma.id);
    const doc = (detail.related as Related[]).find((r) => r.document_type === "tax_document")!;
    expect(doc.number).toMatch(/^DDP\d{4}-0001$/);
    const taxDocument = await invoiceOf(vat.request, doc.id);
    expect(taxDocument.status).toBe("paid");
    expect((taxDocument.vat_rows as VatRow[]).map((r) => [r.rate, r.base, r.vat])).toEqual([
      ["21", "4132.23", "867.77"],
    ]);
    taxDocumentId = doc.id;
  });

  test("settles the tax document on a settlement invoice", async ({ page }) => {
    const other = await createContact(vat.request, { name: "Jiný odběratel" });
    await page.goto("/invoices/create?settlement=true");
    await expect(page.getByRole("heading", { name: "New settlement invoice" })).toBeVisible();
    await page.getByRole("combobox", { name: "Client" }).fill("Odběratel DPH");
    await page.getByRole("option", { name: /Odběratel DPH/ }).click();
    const advance = page.getByRole("checkbox", { name: /^DDP\d{4}-0001/ });
    await advance.click();
    await expect(advance).toBeChecked();
    const buyer = page.getByRole("combobox", { name: "Client" });
    await buyer.fill(other.name);
    await page.getByRole("option", { name: other.name }).click();
    await expect(advance).toHaveCount(0);
    await buyer.fill("Odběratel DPH");
    await page.getByRole("option", { name: /Odběratel DPH/ }).click();
    await expect(advance).toBeVisible();
    await expect(advance).not.toBeChecked();

    const settlement = await createInvoice(vat.request, {
      contact_id: contactId,
      tax_document_ids: [taxDocumentId],
      lines: [web("10000", "Web hotový")],
    });

    expect([settlement.total, settlement.advances_total, settlement.payable]).toEqual([
      "12100.00",
      "5000.00",
      "7100.00",
    ]);
    expect(
      (settlement.vat_rows_after_advances as VatRow[] | null)?.map((r) => [r.rate, r.base, r.vat]),
    ).toEqual([["21", "5867.77", "1232.23"]]);
    const taxDocument = await invoiceOf(vat.request, taxDocumentId);
    expect(taxDocument.settled_by_id).toBe(settlement.id);
    await page.goto(`/invoices/${settlement.id}/edit`);
    await expect(page.getByText("Total due", { exact: true })).toBeVisible();
    await expect(page.getByText(/CZK\s7,100\.00/)).toBeVisible();
  });

  test("refuses a settlement in another currency", async () => {
    const res = await app(vat.request).send("POST", "/invoices", {
      contact_id: contactId,
      issued_on: today(),
      currency: "EUR",
      exchange_rate: "25",
      tax_document_ids: [taxDocumentId],
      lines: [web("100")],
    });
    expect(res.text).toContain("SETTLEMENT_CURRENCY");
  });

  test("issues a tax document from just one of two existing payments", async ({ page }) => {
    const proforma = await createInvoice(vat.request, {
      contact_id: contactId,
      document_type: "proforma",
      proforma_followup: "none",
      lines: [web("5000")],
    });
    for (const amount of ["1210", "605"]) {
      await recordInvoicePayment(vat.request, proforma.id, { amount, mark_as_paid: false });
    }
    const path = `/invoices/${proforma.id}`;
    await page.goto(path);
    const issue = page.getByRole("button", { name: "Issue tax document", exact: true });
    await expect(issue).toHaveCount(2);
    await issue.first().click();
    const dialog = page.getByRole("alertdialog");
    await expect(dialog).toContainText(/1,210\.00/);
    await dialog.getByRole("button", { name: "Issue tax document" }).click();
    await expect(page.getByRole("heading", { name: /DDP/ }).first()).toBeVisible();
    const doc = await invoiceOf(vat.request, proforma.id);
    expect(doc.payments[0].tax_document_id).toBe(doc.related[0].id);
    expect(doc.payments[1].tax_document_id).toBeNull();
    await page.goto(path);
    await expect(issue).toHaveCount(1);
    await expect(page.getByRole("button", { name: "Delete payment" })).toHaveCount(1);
    await expect(
      page.getByRole("link", { name: doc.related[0].number, exact: true }).first(),
    ).toBeVisible();
    await deleteInvoice(vat.request, doc.related[0].id);
    await page.goto(`/invoices/${doc.related[0].id}`);
    await expect(page.getByText(/This document cannot be restored/)).toBeVisible();
    await expect(page.getByRole("button", { name: "Restore" })).toHaveCount(0);
    await page.goto("/trashed-invoices");
    const row = page
      .getByRole("listitem")
      .filter({ has: page.locator(`a[href="/invoices/${doc.related[0].id}"]`) });
    await expect(row).toBeVisible();
    await expect(row.getByRole("button", { name: "Restore" })).toHaveCount(0);
    await page.goto(path);
    await expect(issue).toHaveCount(2);
    await expect(page.getByRole("button", { name: "Delete payment" })).toHaveCount(2);
  });
});

test.describe("tax documents and final invoice of a VAT payer's proforma", () => {
  const c = cases.vatPayer.proforma;
  let books: Books;
  let proforma: Doc;
  let taxDocuments: Doc[];
  let final: Doc;

  test.beforeAll(async () => {
    test.setTimeout(120_000);
    books = await vatPayerBooks();
    ({ proforma, taxDocuments, final } = await issueVatPayerProforma(books));
  });

  test.afterAll(async () => {
    await books?.request.dispose();
  });

  test(c.title, () => {
    const f = c.observed;
    expectDocument(proforma, { vatRows: f.vatRows, total: f.total as number });
    expect(
      taxDocuments.map((d) => ({
        taxableOn: d.taxable_fulfillment_due,
        total: d.total,
        vatRows: taxRows(d.vat_rows),
      })),
      "tax documents",
    ).toEqual(
      f.taxDocuments.map(({ taxableOn, total, vatRows }) => ({
        taxableOn,
        total: money(total),
        vatRows: wantTaxRows(vatRows),
      })),
    );
    expect(
      { rows: taxRows(final.vat_rows_after_advances), payable: final.payable },
      "final invoice",
    ).toEqual({
      rows: wantTaxRows(f.finalInvoice.vatRowsAfterAdvances),
      payable: money(f.finalInvoice.payable),
    });
  });
});
