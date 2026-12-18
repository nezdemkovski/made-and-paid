import type { Page } from "@playwright/test";
import { expect, test } from "../fixtures/test";

import { app, today, unique } from "../fixtures/app";
import { createAccount, pageFor } from "../fixtures/accounts";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createExpense, expenseOf } from "../fixtures/expenses";
import { createExpenseGenerator } from "../fixtures/generators";
import { webUrl } from "../scripts/stack";

const slug = (label: string) => unique(label).replace(/\W+/g, "-");

const isdoc = ({ number, ico, supplier, vs }: Record<string, string>) => ({
  name: `${number}.isdoc`,
  mimeType: "application/xml",
  buffer: Buffer.from(`<?xml version="1.0" encoding="UTF-8"?>
<Invoice xmlns="http://isdoc.cz/namespace/2013" version="6.0.2">
  <DocumentType>1</DocumentType>
  <ID>${number}</ID>
  <IssueDate>2026-11-20</IssueDate>
  <TaxPointDate>2026-11-20</TaxPointDate>
  <VATApplicable>false</VATApplicable>
  <LocalCurrencyCode>CZK</LocalCurrencyCode>
  <CurrRate>1</CurrRate>
  <AccountingSupplierParty><Party>
    <PartyIdentification><ID>${ico}</ID></PartyIdentification>
    <PartyName><Name>${supplier}</Name></PartyName>
    <PostalAddress><StreetName>Dlouhá</StreetName><BuildingNumber>5</BuildingNumber>
      <CityName>Brno</CityName><PostalZone>60200</PostalZone>
      <Country><IdentificationCode>CZ</IdentificationCode></Country></PostalAddress>
  </Party></AccountingSupplierParty>
  <InvoiceLines>
    <InvoiceLine><ID>1</ID><InvoicedQuantity unitCode="hod">3</InvoicedQuantity>
      <UnitPrice>450</UnitPrice>
      <ClassifiedTaxCategory><Percent>0</Percent></ClassifiedTaxCategory>
      <Item><Description>Konzultace</Description></Item></InvoiceLine>
  </InvoiceLines>
  <LegalMonetaryTotal><PayableAmount>1350</PayableAmount></LegalMonetaryTotal>
  <PaymentMeans><Payment><PaymentMeansCode>42</PaymentMeansCode>
    <Details><PaymentDueDate>2026-12-04</PaymentDueDate><ID>19-2000145399</ID><BankCode>0800</BankCode>
    <VariableSymbol>${vs}</VariableSymbol></Details></Payment></PaymentMeans>
</Invoice>`),
});

async function openExpenseFromPdf(page: Page) {
  const name = `${slug("faktura")}.pdf`;
  await page.goto("/inbox");

  await page
    .getByLabel("Upload files")
    .setInputFiles({ name, mimeType: "application/pdf", buffer: Buffer.from("%PDF-1.4\n") });
  const row = page
    .getByRole("listitem")
    .filter({ hasText: name })
    .filter({ has: page.getByRole("link", { name: "Create expense" }) });
  await expect(row).toContainText("New");

  await row.getByRole("link", { name: "Create expense" }).click();
  await expect(page).toHaveURL(/\/expenses\/create\?inbox_file_id=\d+/);
  await expect(page.getByText(name, { exact: true })).toBeVisible();
  return name;
}

test("a company without ISDOC import can still attach the file to an expense", async ({
  browser,
}) => {
  const account = await createAccount(unique("Studio"), { country: "DE" });
  const page = await pageFor(browser, account);
  try {
    await page.goto("/expenses/create");
    const file = isdoc({ number: slug("FA"), ico: "12345678", supplier: "Studio", vs: "77" });
    await page.getByLabel("Choose files…").setInputFiles(file);
    await expect(page.getByText(file.name, { exact: true })).toBeVisible();
    await expect(page.getByRole("button", { name: "Prefill from file" })).toHaveCount(0);
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test.describe("expense inbox", () => {
  test("turns an uploaded file into an expense", async ({ page, request }) => {
    const name = await openExpenseFromPdf(page);
    await page.getByRole("textbox", { name: "Unit price" }).fill("420");
    await page.getByRole("button", { name: "Add expense" }).click();

    await expect(page).toHaveURL(/\/expenses\/\d+$/);
    await expect(page.getByRole("link", { name })).toBeVisible();
    const inbox = await app(request).props("/inbox");
    expect((inbox.files as { name: string }[]).map((f) => f.name)).not.toContain(name);
  });

  test("prefills the expense from an ISDOC file", async ({ page }) => {
    const number = slug("FV");
    const supplier = unique("Konzultant s.r.o.");
    const ico = String(Date.now()).slice(-8);
    const vs = String(Date.now()).slice(-9);
    await page.goto("/inbox");

    await page.getByLabel("Upload files").setInputFiles(isdoc({ number, ico, supplier, vs }));
    const row = page
      .getByRole("listitem")
      .filter({ hasText: `${number}.isdoc` })
      .filter({ has: page.getByRole("link", { name: "Create expense" }) });
    await expect(row).toContainText("ISDOC");
    await row.getByRole("link", { name: "Create expense" }).click();

    await expect(page.getByLabel("Original document number")).toHaveValue(number);
    await expect(page.getByLabel("Variable symbol")).toHaveValue(vs);
    await expect(page.getByRole("combobox", { name: "Supplier" })).toHaveValue("");
    await expect(page.getByText(supplier, { exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Create contact" }).click();
    await expect(page.getByRole("combobox", { name: "Supplier" })).toHaveValue(supplier);
    await expect(page.getByRole("button", { name: "Create contact" })).toHaveCount(0);
    await expect(page.getByText("CZK 1,350.00").first()).toBeVisible();
    await page.getByRole("button", { name: "Add expense" }).click();

    await expect(page).toHaveURL(/\/expenses\/\d+$/);
    await expect(page.getByRole("heading", { name: supplier })).toBeVisible();
    await expect(page.getByText("19-2000145399/0800")).toBeVisible();
  });

  test("prefills only on request and flags a supplier VAT discrepancy before saving", async ({
    page,
  }) => {
    const number = slug("FA");
    const supplier = unique("Dodavatel ISDOC");
    await page.goto("/expenses/create");

    const original = page.getByLabel("Original document number");
    await original.fill("MANUAL");
    const file = isdoc({ number, ico: String(Date.now()).slice(-8), supplier, vs: "77" });
    file.buffer = Buffer.from(
      file.buffer
        .toString()
        .replace(
          "<LegalMonetaryTotal>",
          "<TaxTotal><TaxAmount>0.01</TaxAmount></TaxTotal><LegalMonetaryTotal>",
        ),
    );
    await page.getByLabel("Choose files…").setInputFiles(file);
    const prefill = page.getByRole("button", { name: "Prefill from file" });
    await expect(prefill).toBeVisible();
    await expect(original).toHaveValue("MANUAL");
    await expect(page.getByRole("combobox", { name: "Supplier" })).toHaveValue("");
    await prefill.click();

    await expect(page.getByText(/The ISDOC amounts differ from the line items/)).toBeVisible();
    await expect(
      page.getByText(/VAT in the file: .*0\.01.*VAT on the line items: .*0\.00/),
    ).toBeVisible();
    await expect(page.getByLabel("Original document number")).toHaveValue(number);
    await expect(page.getByRole("combobox", { name: "Supplier" })).toHaveValue("");
    await expect(page.getByText(supplier, { exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Create contact" }).click();
    await expect(page.getByRole("combobox", { name: "Supplier" })).toHaveValue(supplier);
    await expect(page.getByRole("button", { name: "Create contact" })).toHaveCount(0);
  });

  test("prefills from the chosen attachment and keeps the original inbox file", async ({
    page,
  }) => {
    const name = await openExpenseFromPdf(page);
    const number = slug("FA");
    const file = isdoc({
      number,
      ico: String(Date.now()).slice(-8),
      supplier: unique("Dodavatel ISDOC"),
      vs: "81",
    });
    await page.getByLabel("Choose files…").setInputFiles(file);
    await page.getByRole("button", { name: "Prefill from file" }).click();
    await expect(page.getByLabel("Original document number")).toHaveValue(number);
    await expect(page.getByText(name, { exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Add expense" }).click();
    await expect(page).toHaveURL(/\/expenses\/\d+$/);
    await expect(page.getByRole("link", { name })).toBeVisible();
    await expect(page.getByRole("link", { name: file.name })).toBeVisible();
  });

  test("attaching an ISDOC while editing keeps the original expense and supplier", async ({
    page,
    request,
  }) => {
    const supplier = await createContact(request, { name: unique("Supplier"), type: "supplier" });
    const original = slug("MANUAL");
    const expense = await createExpense(request, {
      contact_id: supplier.id,
      price: 900,
      original_number: original,
    });
    const file = isdoc({
      number: slug("OTHER"),
      ico: String(Date.now()).slice(-8),
      supplier: unique("Other"),
      vs: "55",
    });
    await page.goto(`/expenses/${expense.id}/edit`);
    await page.getByLabel("Choose files…").setInputFiles(file);
    await expect(page.getByText(file.name, { exact: true })).toBeVisible();
    await expect(page.getByLabel("Original document number")).toHaveValue(original);
    await expect(page.getByRole("combobox", { name: "Supplier" })).toHaveValue(supplier.name);
    await page.getByRole("button", { name: "Save expense" }).click();
    await expect(page.getByRole("link", { name: file.name })).toBeVisible();
    expect(await expenseOf(request, expense.id)).toMatchObject({
      contact_id: supplier.id,
      original_number: original,
      total: expense.total,
    });
  });

  test("refuses files over 4 MB", async ({ request }) => {
    const res = await app(request).send("POST", "/inbox/files", undefined, {
      multipart: {
        file: {
          name: "velky.pdf",
          mimeType: "application/pdf",
          buffer: Buffer.alloc(4 * 1024 * 1024 + 1),
        },
      },
    });
    expect(res.status).toBe(422);
    expect((res.body as { errors: Record<string, string[]> }).errors.file).toHaveLength(1);
  });

  test("keeps drafts of recurring expenses until saved as expenses", async ({ page, request }) => {
    const subject = await createContact(request, { name: unique("Dodavatel konceptu") });
    await createExpenseGenerator(request, {
      name: unique("Draft"),
      contact_id: subject.id,
      start_on: today(),
      draft: true,
      lines: [line(800, "Úklid")],
    });
    await page.goto("/inbox");

    const row = page.getByRole("listitem").filter({ hasText: subject.name });
    await expect(row).toContainText("CZK 800.00");
    await row.getByRole("link", { name: "Finish the draft" }).click();
    await page.getByRole("button", { name: "Save as expense" }).click();

    await expect(page).toHaveURL(/\/expenses\/\d+$/);
    await expect(page.getByRole("heading", { name: /^Expense N/ })).toBeVisible();
    await page.goto("/inbox");
    await expect(page.getByRole("listitem").filter({ hasText: subject.name })).toHaveCount(0);
  });

  test("notes a file, exports the inbox and adds a file to an existing expense", async ({
    page,
    request,
  }) => {
    const supplier = await createContact(request, { name: unique("Dodavatel dokladu") });
    const expense = await createExpense(request, {
      contact_id: supplier.id,
      price: 900,
      name: "Rent",
    });
    const name = `${slug("uctenka")}.pdf`;
    await page.goto("/inbox");
    await page
      .getByLabel("Upload files")
      .setInputFiles({ name, mimeType: "application/pdf", buffer: Buffer.from("%PDF-1.4\n") });
    const row = page
      .getByRole("listitem")
      .filter({ hasText: name })
      .filter({ has: page.getByRole("link", { name: "Create expense" }) });
    await expect(row).toBeVisible();

    await row.getByRole("button", { name: `More actions for ${name}` }).click();
    await page.getByRole("menuitem", { name: "Add a note" }).click();
    await row.getByRole("textbox", { name: "Note" }).fill("Doplnit IČO");
    await row.getByRole("button", { name: "Save" }).click();
    await expect(row.getByText("Doplnit IČO")).toBeVisible();

    const archive = await request.get(`${webUrl}/inbox/archive`);
    expect(archive.headers()["content-type"]).toBe("application/zip");
    expect((await archive.body()).subarray(0, 2).toString()).toBe("PK");

    await row.getByRole("button", { name: `More actions for ${name}` }).click();
    await page.getByRole("menuitem", { name: "Add the file to an expense" }).click();
    const dialog = page.getByRole("dialog", { name: "Add the file to an expense" });
    const search = dialog.getByRole("searchbox", { name: "Find an expense" });
    await search.fill(supplier.name);
    await expect(dialog.getByText(`Expense ${expense.number}`)).toBeVisible();
    const choose = dialog.getByRole("button", { name: "Add to expense" });
    await expect(choose).toBeVisible();
    await search.fill("another document");
    expect(await choose.count()).toBe(0);
    await search.fill(supplier.name);
    await choose.click();
    await expect(page.getByText("The file was added to the expense.")).toBeVisible();
    await expect(row).toHaveCount(0);

    await page.goto(`/expenses/${expense.id}`);
    await expect(page.getByRole("link", { name })).toBeVisible();
  });
});
