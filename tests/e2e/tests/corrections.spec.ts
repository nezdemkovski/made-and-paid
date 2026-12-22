import { expect, test } from "../fixtures/test";

import type { APIRequestContext } from "@playwright/test";

import { createAccount } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, today } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import {
  cases,
  expectDocument,
  gotTotals,
  issueVatPayerCorrection,
  issueVatPayerInvoice,
  vatPayerBooks,
  wantTotals,
} from "../fixtures/document-cases";
import type { Books, Doc } from "../fixtures/document-cases";
import { line as documentLine } from "../fixtures/documents";
import type { Line } from "../fixtures/documents";
import { createInvoice, invoiceOf } from "../fixtures/invoices";

const preview = async (request: APIRequestContext, form: Record<string, unknown>) =>
  (await app(request).partial("/invoices/create", ["preview"], form)).preview;

test("a non-VAT payer cancels instead of correcting", async ({ page, request }) => {
  const subject = await createContact(request);
  const invoice = await createInvoice(request, { contact_id: subject.id });
  await page.goto(`/invoices/${invoice.id}`);

  await page.getByRole("button", { name: "More" }).click();

  await expect(page.getByRole("menuitem", { name: "Cancel" })).toBeVisible();
  await expect(page.getByRole("menuitem", { name: "Corrective document" })).toHaveCount(0);
});

const service = (quantity: string, unit_price: string) =>
  documentLine(unit_price, "Service", { quantity, unit_name: "ks", vat_rate: "21" });

test.describe("corrective tax documents", () => {
  test.describe.configure({ mode: "serial" });

  let vat: Account;
  let contactId: number;
  const invoice = () =>
    createInvoice(vat.request, { contact_id: contactId, lines: [service("1", "1000")] });

  test.beforeAll(async () => {
    vat = await createAccount("Opravy", {
      identities: [{ type: "cz-ico", code: "55667783" }],
      vat_no: "CZ55667783",
      vat_mode: "vat_payer",
    });
    contactId = (await createContact(vat.request, { name: "Klient", identities: [] })).id;
  });

  test.afterAll(async () => {
    await vat?.request.dispose();
  });

  test.beforeEach(async ({ context }) => {
    await context.clearCookies();
    await context.addCookies((await vat.request.storageState()).cookies);
  });

  test("reverses an invoice with a mandatory reason", async ({ page }) => {
    const original = await invoice();
    await page.goto(`/invoices/${original.id}`);

    await page.getByRole("button", { name: "More" }).click();
    await page.getByRole("menuitem", { name: "Corrective document" }).click();
    await expect(page.getByRole("heading", { name: "Corrective tax document" })).toBeVisible();
    await expect(page.getByText("Summary after correction")).toBeVisible();
    const create = page.getByRole("button", { name: "Create corrective document" });
    await create.click();
    const error = page.locator('[data-slot="toast"]').filter({
      hasText: "The reason for the correction is required",
    });
    await expect(error).toBeVisible();
    await expect(create).toBeInViewport();
    await expect(async () => {
      const toast = await error.boundingBox();
      const button = await create.boundingBox();
      expect(toast!.y + toast!.height).toBeLessThanOrEqual(button!.y);
    }).toPass({ timeout: 5_000 });
    await error.locator('[data-slot="toast-close"]').click();

    await page.getByLabel("Reason for the correction (required)").fill("Vrácení zboží");
    await page.getByRole("button", { name: "Create corrective document" }).click();

    await expect(page).toHaveURL(/\/invoices\/\d+$/);
    await expect(page.getByText("Reason for correction:")).toBeVisible();
    const correction = await invoiceOf(vat.request, Number(page.url().split("/").pop()));
    expect(correction.document_type).toBe("correction");
    expect(correction.total).toBe("-1210.00");
    expect(correction.payment_reference).toBe(original.payment_reference);
    expect(correction.correction_summary?.after).toEqual({
      base: "0.00",
      vat: "0.00",
      total: "0.00",
    });
  });

  test("records a partial correction and protects the original", async ({ page }) => {
    const original = await invoice();
    const correction = await createInvoice(vat.request, {
      contact_id: contactId,
      document_type: "correction",
      corrected_invoice_id: original.id,
      note: "Sleva za zpoždění",
      lines: [service("-0.5", "1000")],
    });

    const detail = await invoiceOf(vat.request, correction.id);
    expect(detail.correction_summary?.after).toEqual({
      base: "500.00",
      vat: "105.00",
      total: "605.00",
    });
    const res = await app(vat.request).send("DELETE", `/invoices/${original.id}`);
    expect(res.text).toContain("INVOICE_HAS_CORRECTION");

    await page.goto(`/invoices/${original.id}`);
    await page.getByRole("button", { name: "More" }).click();
    await expect(page.getByRole("menuitem", { name: "Delete invoice" })).toHaveCount(0);
    await expect(page.getByRole("menuitem", { name: "Cancel" })).toHaveCount(0);
  });

  test("previews totals and the summary after every earlier correction, as saving would", async () => {
    const original = await invoice();
    const line = documentLine("-100", "Sleva", { vat_rate: "21" });
    await createInvoice(vat.request, {
      contact_id: contactId,
      document_type: "correction",
      corrected_invoice_id: original.id,
      note: "První oprava",
      lines: [line],
    });
    const live = await preview(vat.request, {
      contact_id: contactId,
      issued_on: today(),
      document_type: "correction",
      corrected_invoice_id: original.id,
      lines: [line],
    });
    expect(live.total).toBe("-121.00");
    expect(live.vat_rows).toEqual([
      expect.objectContaining({ rate: "21", base: "-100.00", vat: "-21.00" }),
    ]);
    expect(live.correction_summary?.after).toMatchObject({ base: "800.00", total: "968.00" });
  });

  test("splits a discount per VAT rate", async () => {
    const form = {
      discount_percent: "10",
      lines: [
        documentLine("500", "A", { quantity: "2", vat_rate: "21" }),
        documentLine("300", "B", { vat_rate: "12" }),
      ],
    };
    const { discount } = await app(vat.request).partial("/invoices/create", ["discount"], form);
    const amounts = (discount as Line[]).map((l) => ({
      vat_rate: l.vat_rate,
      amount: l.unit_price,
    }));
    expect(amounts).toEqual([
      { vat_rate: "21", amount: "-100.00" },
      { vat_rate: "12", amount: "-30.00" },
    ]);
  });
});

test.describe("totals of a corrective tax document", () => {
  const c = cases.vatPayer.correction;
  let books: Books;
  let correction: Doc;

  test.beforeAll(async () => {
    test.setTimeout(120_000);
    books = await vatPayerBooks();
    const original = cases.vatPayer.invoices.find((x) => x.key === c.input.corrects)!;
    correction = await issueVatPayerCorrection(books, await issueVatPayerInvoice(books, original));
  });

  test.afterAll(async () => {
    await books?.request.dispose();
  });

  test(c.title, () => {
    const f = c.observed;
    expectDocument(correction, { lineTotals: f.lineTotals, vatRows: f.vatRows, total: f.total });
    const { original, correction: change, after } = correction.correction_summary!;
    expect({
      original: gotTotals(original),
      correction: gotTotals(change),
      after: gotTotals(after),
    }).toEqual({
      original: wantTotals(f.summary.original),
      correction: wantTotals(f.summary.correction),
      after: wantTotals(f.summary.after),
    });
  });
});
