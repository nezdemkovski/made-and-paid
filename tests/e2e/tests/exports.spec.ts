import { inflateRawSync } from "node:zlib";

import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { currentYear, today, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createExpense, expenseOf } from "../fixtures/expenses";
import { createExport } from "../fixtures/exports";
import { createInvoice, invoiceOf } from "../fixtures/invoices";
import { uploadFile } from "../fixtures/uploads";
import { TEST_USER } from "../fixtures/user";

const twoInvoices = async (request: APIRequestContext) => {
  const contact = await createContact(request, {
    name: unique("Exportovaný klient"),
    street: "Exportní 12",
    city: "Brno",
    identities: [{ type: "cz-ico", code: "11112222" }],
  });
  const make = async () => {
    const invoice = await createInvoice(request, {
      contact_id: contact.id,
      issued_on: today(),
      lines: [line("750", "Export služby", { quantity: "2", unit_name: "h" })],
    });
    return { ...invoice, number: invoice.number! };
  };
  return { contactId: contact.id, invoices: [await make(), await make()] };
};

const download = async (request: APIRequestContext, id: number) => {
  const res = await request.get(`/exports/${id}`);
  expect(res.ok()).toBeTruthy();
  return res.body();
};

const unzip = (zip: Buffer) => {
  const files: Record<string, string> = {};
  const end = zip.lastIndexOf(Buffer.from([0x50, 0x4b, 0x05, 0x06]));
  let at = zip.readUInt32LE(end + 16);
  const entries = zip.readUInt16LE(end + 10);
  for (let i = 0; i < entries; i++) {
    const method = zip.readUInt16LE(at + 10);
    const size = zip.readUInt32LE(at + 20);
    const nameLength = zip.readUInt16LE(at + 28);
    const extraLength = zip.readUInt16LE(at + 30);
    const commentLength = zip.readUInt16LE(at + 32);
    const local = zip.readUInt32LE(at + 42);
    const name = zip.subarray(at + 46, at + 46 + nameLength).toString("utf8");
    const start = local + 30 + zip.readUInt16LE(local + 26) + zip.readUInt16LE(local + 28);
    const data = zip.subarray(start, start + size);
    files[name] = (method === 8 ? inflateRawSync(data) : data).toString("utf8");
    at += 46 + nameLength + extraLength + commentLength;
  }
  return files;
};

test.describe("exports", () => {
  test("downloads a PDF for each selected invoice in one archive", async ({ request }) => {
    const { invoices } = await twoInvoices(request);
    const exported = await createExport(request, {
      kind: "invoices",
      format: "zip",
      ids: invoices.map((i) => i.id),
    });
    const files = unzip(await download(request, exported.id));
    expect(Object.keys(files).toSorted()).toEqual(
      invoices.map((i) => i.number + ".pdf").toSorted(),
    );
    for (const pdf of Object.values(files)) expect(pdf).toMatch(/^%PDF-/);
  });

  test("writes each invoice as ISDOC from GOBL", async ({ request }) => {
    const { invoices } = await twoInvoices(request);
    const exported = await createExport(request, {
      kind: "invoices",
      format: "isdoc.zip",
      ids: [invoices[0]!.id],
    });

    const doc = unzip(await download(request, exported.id))[`${invoices[0]!.number}.isdoc`]!;

    expect(doc).toContain('<Invoice xmlns="http://isdoc.cz/namespace/2013" version="6.0.2">');
    expect(doc).toContain(`<ID>${invoices[0]!.number}</ID>`);
    expect(doc).toContain("<StreetName>Exportní</StreetName>");
    expect(doc).toContain("<BuildingNumber>12</BuildingNumber>");
    expect(doc).toContain("<ID>11112222</ID>");
    expect(doc).toContain('<InvoicedQuantity unitCode="h">2</InvoicedQuantity>');
    expect(doc).toContain("<PayableAmount>1500.00</PayableAmount>");
  });

  test("writes each invoice as Peppol UBL from GOBL", async ({ request }) => {
    const { invoices } = await twoInvoices(request);
    const exported = await createExport(request, {
      kind: "invoices",
      format: "ubl.zip",
      ids: [invoices[0]!.id],
    });

    const doc = unzip(await download(request, exported.id))[`${invoices[0]!.number}-ubl.xml`]!;

    expect(doc).toContain("urn:fdc:peppol.eu:2017:poacc:billing:3.0");
    expect(doc).toContain(`<cbc:ID>${invoices[0]!.number}</cbc:ID>`);
    expect(doc).toContain('<cbc:PayableAmount currencyID="CZK">1500.00</cbc:PayableAmount>');
  });

  test("reports invoices that cannot become an e-invoice", async ({ page, request }) => {
    const { invoices } = await twoInvoices(request);
    const bare = await createContact(request, { street: null, city: null, zip: null });
    const skipped = await createInvoice(request, { contact_id: bare.id });
    const archive = await createExport(request, {
      kind: "invoices",
      format: "ubl.zip",
      ids: [invoices[0]!.id, skipped.id],
    });
    await page.goto("/exports");
    const row = page
      .getByRole("listitem")
      .filter({ has: page.locator(`a[href="/exports/${archive.id}"]`) });
    await expect(row).toContainText("1 document");
    await expect(row).toContainText("Skipped (can’t become an e-invoice): 1");
  });

  test("requires a status before exporting and locking invoices", async ({ page }) => {
    await page.goto("/exports/create?kind=invoices");
    await page.getByRole("checkbox", { name: "Lock exported documents" }).click();
    const submit = page.getByRole("button", { name: "Export and lock" });
    for (const name of ["Issued", "Sent", "Overdue", "Paid", "Cancelled", "Uncollectible"]) {
      await page.getByRole("checkbox", { name, exact: true }).click();
    }
    const error = page.getByText("Select at least one invoice status.");
    await expect(error).toBeVisible();
    await expect(submit).toBeDisabled();
    await page.getByRole("checkbox", { name: "Paid", exact: true }).click();
    await expect(error).toBeHidden();
    await expect(submit).toBeEnabled();
  });

  test("filters by client and period and locks the exported invoices", async ({ request }) => {
    const { contactId, invoices } = await twoInvoices(request);

    const created = await createExport(request, {
      kind: "invoices",
      format: "csv",
      period: "1y",
      year: currentYear(),
      contact_id: contactId,
      lock_exported: true,
    });

    expect([created.count, created.locked]).toEqual([2, true]);
    for (const i of invoices) {
      const detail = await invoiceOf(request, i.id);
      expect(detail.locked_at).not.toBeNull();
    }
  });

  test("makes a queued PDF available from the export history", async ({ page, request }) => {
    const { invoices } = await twoInvoices(request);
    await page.goto(`/exports/create?kind=invoices&ids=${invoices.map((i) => i.id).join(",")}`);
    await page.getByRole("radio", { name: "Print-ready PDF", exact: true }).check();
    await page.getByRole("button", { name: "Export", exact: true }).click();

    await expect(page).toHaveURL(/\/exports$/);
    const row = page
      .locator("#history li")
      .filter({ hasText: /invoices-.*\.pdf/ })
      .first();
    const file = row.getByRole("link", { name: /^invoices-.*\.pdf$/ });
    await expect(file).toBeVisible({ timeout: 15_000 });
    await expect(row).toContainText("2 documents");
    const path = await file.getAttribute("href");
    expect(path).toBeTruthy();
    const result = await request.get(path!);
    expect(result.ok()).toBeTruthy();
    expect((await result.body()).subarray(0, 5).toString()).toBe("%PDF-");
  });

  test("exports from the form and lists the export in the history", async ({ page, request }) => {
    const { invoices } = await twoInvoices(request);
    await page.goto(`/exports/create?kind=invoices&ids=${invoices.map((i) => i.id).join(",")}`);

    await expect(page.getByText("2 documents selected")).toBeVisible();
    await page.getByRole("radio", { name: "CSV" }).check();
    const downloading = page.waitForEvent("download");
    await page.getByRole("button", { name: "Export", exact: true }).click();
    const file = await downloading;

    expect(file.suggestedFilename()).toMatch(/^invoices-\d{4}-\d{2}-\d{2}\.csv$/);
    await page.goto("/exports");
    await expect(page.getByRole("heading", { name: "Exports", exact: true })).toBeVisible();
    await expect(page.getByRole("link", { name: "Export recurring expenses" })).toBeVisible();
    await expect(page.getByRole("link", { name: "VAT returns and statements" })).toBeVisible();
    await page.getByRole("link", { name: "past exports" }).click();
    await expect(page).toHaveURL(/\/exports#history$/);
    await page.goBack();
    await page.goForward();
    await expect(page).toHaveURL(/\/exports#history$/);
    await expect(
      page
        .getByRole("navigation", { name: "Main navigation" })
        .getByRole("link", { name: "Exports", exact: true }),
    ).toHaveAttribute("aria-current", "page");
    await expect(page.getByRole("heading", { name: "Export history" })).toBeVisible();
    await expect(page.getByText("Exports are automatically deleted after 90 days.")).toBeVisible();
    const row = page
      .getByRole("listitem")
      .filter({ has: page.getByRole("link", { name: file.suggestedFilename() }) })
      .first();
    await expect(row).toContainText("Invoices");
    await expect(row).toContainText("2 documents");
    await expect(row.getByRole("img", { name: TEST_USER.name })).toBeVisible();
  });

  test("reports expenses without receipts and only locks those in the archive", async ({
    page,
    request,
  }) => {
    const { file } = await uploadFile(request, "receipt.pdf");
    const included = await createExpense(request, { attachment_ids: [file!.id] });
    const omitted = await createExpense(request);
    const archive = await createExport(request, {
      kind: "expenses",
      format: "zip",
      ids: [included.id, omitted.id],
      lock_exported: true,
    });
    await page.goto("/exports");
    const row = page
      .getByRole("listitem")
      .filter({ has: page.locator(`a[href="/exports/${archive.id}"]`) });
    await expect(row).toContainText("1 document");
    await expect(row).toContainText("Skipped (no attachments): 1");
    expect((await expenseOf(request, included.id)).locked_at).not.toBeNull();
    expect((await expenseOf(request, omitted.id)).locked_at).toBeNull();
  });
});
