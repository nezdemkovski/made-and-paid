import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import {
  acceptInvitation,
  createAccount,
  invite,
  pageFor,
  updateCompany,
} from "../fixtures/accounts";
import { app, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import {
  cases,
  discountFigures,
  discountOf,
  expectDocument,
  expectedDiscount,
  expectedOf,
  issueNonPayerInvoice,
  issueVatPayerInvoice,
  money,
  nonPayerBooks,
  vatPayerBooks,
} from "../fixtures/document-cases";
import type { Books, Doc, LineBody } from "../fixtures/document-cases";
import { createInvoice, invoiceOf, lockInvoice, payInvoice } from "../fixtures/invoices";

const invoicesOf = async (request: APIRequestContext, contactId: number) =>
  (await app(request).props(`/invoices?contact_id=${contactId}`)).invoices.data as unknown[];

test.describe("invoices", () => {
  test("issues an invoice from the form", async ({ page, request }) => {
    const subject = await createContact(request);
    await page.goto("/invoices/create");

    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByRole("textbox", { name: "Description" }).fill("Konzultace");
    await page.getByRole("textbox", { name: "Unit price" }).fill("12500.50");
    await page.getByRole("button", { name: "Create invoice", exact: true }).click();

    await expect(page).toHaveURL(/\/invoices\/\d+$/);
    await expect(page.getByRole("heading", { level: 1 })).toContainText("Invoice");
    await expect(page.getByText("Due in 14 days")).toBeVisible();
    await expect(page.getByText("Konzultace")).toBeVisible();
    await expect(page.getByText("CZK 12,500.50").first()).toBeVisible();
  });

  test("inserts the invoice discount as a line of its own", async ({ page }) => {
    await page.goto("/invoices/create");
    await page.getByRole("textbox", { name: "Description" }).fill("Konzultace");
    await page.getByRole("textbox", { name: "Unit price" }).fill("10000");

    await page.getByRole("button", { name: "Invoice discount" }).click();
    await expect(page.getByRole("textbox", { name: "Percentage discount" })).toHaveValue("10");
    await page.getByRole("button", { name: "Insert" }).click();

    await expect(page.getByRole("textbox", { name: "Description" }).nth(1)).toHaveValue(
      "Sleva 10 %",
    );
    await expect(page.getByRole("textbox", { name: "Unit price" }).nth(1)).toHaveValue("-1000.00");
    await expect(page.getByText("CZK 9,000.00").first()).toBeVisible();
    await expect(page.getByRole("textbox", { name: "Percentage discount" })).toHaveCount(0);

    await page.getByRole("button", { name: "Invoice discount" }).click();
    await page.getByRole("textbox", { name: "Percentage discount" }).fill("0");
    await page.getByRole("button", { name: "Insert" }).click();
    await expect(page.getByText("The discount must be above 0 and at most 100 %")).toBeVisible();
    await page.getByRole("button", { name: "Cancel" }).click();
    await expect(page.getByRole("textbox", { name: "Description" })).toHaveCount(2);
  });

  test("records a full payment and marks the invoice paid", async ({ page, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 2000 });
    await page.goto(`/invoices/${invoice.id}?dialog=payment`);

    await page.getByRole("button", { name: /Paid today|Record payment/ }).click();

    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
    await expect(page.getByText(/Paid \d/)).toBeVisible();
  });

  test("shows the web invoice to the client without signing in", async ({ browser, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 3100 });
    const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const page = await context.newPage();

    await page.goto(`/public/invoices/${invoice.token}`);

    await expect(page.getByRole("heading", { name: "Online invoice" })).toBeVisible();
    await expect(
      page.frameLocator("iframe[title=Invoice]").getByText(invoice.number!),
    ).toBeVisible();
    await expect(page.getByRole("link", { name: "PDF for printing" })).toBeVisible();
    await context.close();
  });

  test("tells the client a paid invoice needs no payment", async ({ browser, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 1200 });
    await payInvoice(request, invoice.id);
    const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const page = await context.newPage();

    await page.goto(`/public/invoices/${invoice.token}`);

    await expect(page.getByRole("heading", { name: "Paid in full" })).toBeVisible();
    await context.close();
  });

  test("shows no paid banner on an unpaid web invoice", async ({ browser, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 1300 });
    const context = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    const page = await context.newPage();

    await page.goto(`/public/invoices/${invoice.token}`);

    await expect(page.getByRole("heading", { name: "Online invoice" })).toBeVisible();
    await expect(page.getByRole("heading", { name: "Paid in full" })).toHaveCount(0);
    await context.close();
  });

  test("finds an invoice by client name in the list", async ({ page, request }) => {
    const subject = await createContact(request, { name: unique("Hledaný klient") });
    const invoice = await createInvoice(request, { contact_id: subject.id });
    await page.goto("/invoices");

    await page.getByRole("searchbox", { name: "Quick invoice search" }).fill(subject.name);

    await expect(page.getByRole("link", { name: invoice.number! })).toBeVisible();
    await expect(page.getByRole("link", { name: subject.name })).toBeVisible();
  });

  test("duplicates an invoice into a new form that issues only when saved", async ({
    page,
    request,
  }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, name: "Originál" });
    await page.goto(`/invoices/create?from=${invoice.id}`);

    await expect(page).toHaveURL(new RegExp(`/invoices/create\\?from=${invoice.id}`));
    await expect(page.getByRole("heading", { name: "New invoice" })).toBeVisible();
    await expect(page.getByRole("textbox", { name: "Description" })).toHaveValue("Originál");
    expect(await invoicesOf(request, subject.id)).toHaveLength(1);

    await page.getByRole("button", { name: "Create invoice", exact: true }).click();
    await expect(page).toHaveURL(/\/invoices\/\d+$/);
    expect(await invoicesOf(request, subject.id)).toHaveLength(2);
  });

  test("downloads the invoice as a PDF rendered by the PDF service", async ({ request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id, price: 4200 });

    const res = await request.get(`/invoices/${invoice.id}/pdf?download=true`);

    expect(res.status()).toBe(200);
    expect(res.headers()["content-type"]).toBe("application/pdf");
    expect(res.headers()["content-disposition"]).toContain(`${invoice.number}`);
    expect((await res.body()).subarray(0, 5).toString()).toBe("%PDF-");
  });

  test("creates an invoice and goes on to record its payment", async ({ page, request }) => {
    const subject = await createContact(request);
    await page.goto("/invoices/create");

    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByRole("textbox", { name: "Description" }).fill("Školení");
    await page.getByRole("textbox", { name: "Unit price" }).fill("900");
    await page.getByRole("button", { name: "Create invoice and…" }).click();
    await page.getByRole("menuitem", { name: "And record a payment…" }).click();

    await expect(page).toHaveURL(/\/invoices\/\d+\?dialog=payment$/);
    await expect(page.getByRole("heading", { name: /Record payment for invoice/ })).toBeVisible();
  });

  test("creates an invoice and starts the next one", async ({ page, request }) => {
    const subject = await createContact(request);
    await page.goto("/invoices/create");

    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByRole("textbox", { name: "Description" }).fill("První");
    await page.getByRole("textbox", { name: "Unit price" }).fill("100");
    await page.getByRole("button", { name: "Create invoice and…" }).click();
    await page.getByRole("menuitem", { name: "And create another…" }).click();

    await expect(page.getByText(/Invoice .* issued/)).toBeVisible();
    await expect(page).toHaveURL(/\/invoices\/create$/);
    await expect(page.getByRole("textbox", { name: "Description" })).toHaveValue("");
    expect(await invoicesOf(request, subject.id)).toHaveLength(1);
  });
});

test("searches the customers on the server once there are more than the first twenty", async ({
  browser,
}) => {
  const account = await createAccount("Mnoho odběratelů");
  for (let i = 0; i < 21; i++) {
    await createContact(account.request, { name: `Zákazník ${String(i).padStart(2, "0")}` });
  }
  const page = await pageFor(browser, account);
  await page.goto("/invoices/create");

  const picker = page.getByRole("combobox", { name: "Client" });
  await picker.click();
  await expect(page.getByText("Try a more specific search.")).toBeVisible();
  await expect(page.getByRole("option", { name: /Zákazník 20/ })).toHaveCount(0);
  await picker.fill("Zákazník 20");
  await page.getByRole("option", { name: /Zákazník 20/ }).click();
  await expect(picker).toHaveValue("Zákazník 20");
  await page.context().close();
});

test.describe("totals of a non-VAT payer's invoices", () => {
  test.describe.configure({ mode: "default" });

  let books: Books;
  const invoices: Record<string, Doc> = {};
  const finals: Record<string, Doc> = {};
  const discounts: Record<string, LineBody[]> = {};

  test.beforeAll(async () => {
    test.setTimeout(120_000);
    books = await nonPayerBooks();
    for (const c of cases.invoices) {
      const { invoice, final, discount } = await issueNonPayerInvoice(books, c);
      invoices[c.key] = invoice;
      if (final) finals[c.key] = final;
      if (discount) discounts[c.key] = discount;
    }
  });

  test.afterAll(async () => {
    await books?.request.dispose();
  });

  for (const c of cases.invoices) {
    test(c.title, () => {
      const expected = expectedOf(c);
      expectDocument(invoices[c.key]!, expected);
      if (expected.discountLines) {
        expect(discountFigures(discounts[c.key]!)).toEqual(
          expectedDiscount(expected.discountLines),
        );
      }
      const final = c.observed.finalInvoice;
      if (final) {
        const ours = finals[c.key]!;
        expect(ours, "final invoice").toBeDefined();
        expectDocument(ours, {
          total: final.total,
          status: final.status,
          lineTotals: final.lineTotals,
        });
        expect([ours.advances_total, ours.payable]).toEqual([
          money(final.advancesTotal),
          money(final.payable),
        ]);
      }
    });
  }

  test("shows an overpayment on the invoice", async ({ browser }) => {
    const doc = invoices["inv-overpayment"]!;
    const page = await pageFor(browser, books);
    await page.goto(`/invoices/${doc.id}`);
    await expect(page.getByText("Overpayment")).toBeVisible();
    await page.context().close();
    expect([doc.paid_amount, doc.overpayment]).toEqual([money(600), money(100)]);
  });
});

test("an e-invoice download says what is missing and where to fill it in", async ({ browser }) => {
  const company = await createAccount("E-faktury");
  const customer = await createContact(company.request);
  const invoice = await createInvoice(company.request, { contact_id: customer.id });
  const email = `${unique("ctenar").replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
  const { token } = await invite(company.request, { email, role: "read", sections: ["invoices"] });
  const reader = await acceptInvitation(token, {
    email,
    name: "Čtenář",
    password: "ctenar-password-123",
  });
  const page = await pageFor(browser, company);
  const readerPage = await pageFor(browser, { email, request: reader });
  try {
    await page.goto(`/invoices/${invoice.id}`);
    await page.getByRole("button", { name: "More", exact: true }).click();
    const downloading = page.waitForEvent("download");
    await page.getByRole("menuitem", { name: "Download ISDOC" }).click();
    expect((await downloading).suggestedFilename()).toBe(`${invoice.number}.isdoc`);
    await expect(page.getByRole("dialog")).toHaveCount(0);

    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("menuitem", { name: "Download Peppol UBL" }).click();
    const refusal = page.getByRole("dialog", { name: "Peppol UBL needs a few more details" });
    const inSettings = refusal.locator("section").filter({ hasText: "In company settings" });
    await expect(inSettings).toContainText("Your address");
    await expect(inSettings.getByRole("link", { name: "Company settings" })).toHaveAttribute(
      "href",
      /\/settings\/company$/,
    );
    await expect(refusal.locator("section")).toHaveCount(1);
    await refusal.getByRole("button", { name: "Close" }).click();
    await expect(refusal).toHaveCount(0);

    const dueDateFault = async (on: typeof page) =>
      on.route(`**/invoices/${invoice.id}/exports/peppol-ubl`, (route) =>
        route.fulfill({
          status: 422,
          json: { code: "DOCUMENT_INVALID", faults: ["DOCUMENT_DUE_DATE_REQUIRED"] },
        }),
      );
    await lockInvoice(company.request, invoice.id);
    await dueDateFault(page);
    await page.reload();
    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("menuitem", { name: "Download Peppol UBL" }).click();
    const onInvoice = refusal.locator("section").filter({ hasText: "On the invoice" });
    await expect(onInvoice).toContainText("Due date");
    await expect(onInvoice).toContainText("The invoice is locked. Unlock it to make changes.");
    await expect(onInvoice.getByRole("link")).toHaveCount(0);
    await onInvoice.getByRole("button", { name: "Unlock invoice" }).click();
    await expect(onInvoice.getByRole("link", { name: "Edit invoice" })).toHaveAttribute(
      "href",
      new RegExp(`/invoices/${invoice.id}/edit$`),
    );
    await expect(onInvoice).not.toContainText("The invoice is locked.");
    expect((await invoiceOf(company.request, invoice.id)).locked_at).toBeNull();

    await readerPage.goto(`/invoices/${invoice.id}`);
    await readerPage.getByRole("button", { name: "More", exact: true }).click();
    await readerPage.getByRole("menuitem", { name: "Download Peppol UBL" }).click();
    const asked = readerPage.getByRole("dialog", { name: "Peppol UBL needs a few more details" });
    await expect(asked).toContainText("Ask someone who can edit this to fill it in.");
    await expect(asked.getByRole("link")).toHaveCount(0);
    await asked.getByRole("button", { name: "Close" }).click();

    await dueDateFault(readerPage);
    await readerPage.getByRole("button", { name: "More", exact: true }).click();
    await readerPage.getByRole("menuitem", { name: "Download Peppol UBL" }).click();
    await expect(asked.locator("section").filter({ hasText: "On the invoice" })).toContainText(
      "Ask someone who can edit this to fill it in.",
    );
    await expect(asked.getByRole("link")).toHaveCount(0);
    await expect(asked.getByRole("button", { name: "Unlock invoice" })).toHaveCount(0);
    await asked.getByRole("button", { name: "Close" }).click();

    const fault = async (on: typeof page, id: number, code: string) =>
      on.route(`**/invoices/${id}/exports/peppol-ubl`, (route) =>
        route.fulfill({ status: 422, json: { code: "DOCUMENT_INVALID", faults: [code] } }),
      );
    const refuse = async (on: typeof page, id: number) => {
      await on.goto(`/invoices/${id}`);
      await on.getByRole("button", { name: "More", exact: true }).click();
      await on.getByRole("menuitem", { name: "Download Peppol UBL" }).click();
      return on.getByRole("dialog", { name: "Peppol UBL needs a few more details" });
    };

    await fault(page, invoice.id, "DOCUMENT_SPLIT_EXPORT_REQUIRED");
    const split = await refuse(page, invoice.id);
    await expect(split).toContainText(
      "Issue separate e-invoices for exports and intra-Community supplies.",
    );
    await expect(split.getByRole("link", { name: "Edit invoice" })).toHaveAttribute(
      "href",
      new RegExp(`/invoices/${invoice.id}/edit$`),
    );

    await fault(page, invoice.id, "SUPPLIER_VAT_ID_INVALID");
    const supplierVat = (await refuse(page, invoice.id))
      .locator("section")
      .filter({ hasText: "In company settings" });
    await expect(supplierVat).toContainText(
      "Fix it in company settings, then apply it to documents issued since this invoice.",
    );
    await expect(supplierVat.getByRole("link", { name: "Company settings" })).toBeVisible();
    await expect(
      supplierVat.getByRole("link", { name: "Apply to issued documents" }),
    ).toHaveAttribute(
      "href",
      new RegExp(`/settings/company/documents/edit\\?since=${invoice.issued_on}$`),
    );
    await expect(supplierVat.getByRole("link", { name: "Corrective document" })).toHaveCount(0);
    await expect(supplierVat.getByRole("button", { name: "Unlock invoice" })).toHaveCount(0);

    await fault(readerPage, invoice.id, "SUPPLIER_VAT_ID_INVALID");
    const askedSupplier = await refuse(readerPage, invoice.id);
    await expect(askedSupplier).toContainText("Ask someone who can edit this to fill it in.");
    await expect(askedSupplier.getByRole("link")).toHaveCount(0);

    await updateCompany(company.request, {
      identities: [{ type: "cz-ico", code: "87654326" }],
      vat_no: "CZ87654326",
      vat_mode: "vat_payer",
    });
    const taxed = await createInvoice(company.request, { contact_id: customer.id });
    await fault(page, taxed.id, "CONTACT_VAT_ID_INVALID");
    const contactVat = (await refuse(page, taxed.id))
      .locator("section")
      .filter({ hasText: "In the customer’s contact" });
    await expect(contactVat).toContainText(
      "The invoice keeps the VAT ID it was issued with. Fix it in the customer’s contact.",
    );
    await expect(contactVat.getByRole("link", { name: "Corrective document" })).toHaveAttribute(
      "href",
      new RegExp(`/invoices/create\\?correction_of=${taxed.id}$`),
    );

    await lockInvoice(company.request, taxed.id);
    const lockedVat = (await refuse(page, taxed.id))
      .locator("section")
      .filter({ hasText: "In the customer’s contact" });
    await expect(lockedVat.getByRole("button", { name: "Unlock invoice" })).toBeVisible();
    await expect(lockedVat).toContainText(
      "The invoice is locked. Unlock it, then issue a corrective document.",
    );
    await expect(lockedVat.getByRole("link", { name: "Corrective document" })).toHaveCount(0);

    await fault(readerPage, taxed.id, "CONTACT_VAT_ID_INVALID");
    const askedContact = await refuse(readerPage, taxed.id);
    await expect(askedContact).toContainText(
      "Ask someone who can issue invoices to issue a corrective document.",
    );
    await expect(askedContact.getByRole("link")).toHaveCount(0);
    await expect(askedContact.getByRole("button", { name: "Unlock invoice" })).toHaveCount(0);
  } finally {
    await readerPage.context().close();
    await page.context().close();
    await reader.dispose();
    await company.request.dispose();
  }
});

test.describe("totals of a VAT payer's invoices", () => {
  test.describe.configure({ mode: "default" });

  const v = cases.vatPayer;
  let books: Books;
  const invoices: Record<string, Doc> = {};

  test.beforeAll(async () => {
    test.setTimeout(120_000);
    books = await vatPayerBooks();
    for (const c of v.invoices) invoices[c.key] = await issueVatPayerInvoice(books, c);
  });

  test.afterAll(async () => {
    await books?.request.dispose();
  });

  for (const c of v.invoices) {
    test(c.title, () => {
      expectDocument(invoices[c.key]!, expectedOf(c));
    });
  }

  test("splits a 15 % discount over several rates", async () => {
    const c = v.invoices.find((x) => x.key === "vat-discount")!;
    const discount = c.input.discountOf;
    expect(discount, "the lines the discount was worked out over").toBeDefined();
    const ours = await discountOf(books, discount!, c.input.discountPercent!);
    expect(discountFigures(ours)).toEqual(expectedDiscount(expectedOf(c).discountLines!));
  });
});
