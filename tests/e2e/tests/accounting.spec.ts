import { expect, test } from "../fixtures/test";
import { createContact } from "../fixtures/contacts";
import { createInvoice, recordInvoicePayment } from "../fixtures/invoices";
import { createExpense } from "../fixtures/expenses";
import { createBankAccount } from "../fixtures/bank";
import { line } from "../fixtures/documents";
import {
  ACCOUNT_PASSWORD,
  acceptInvitation,
  createAccount,
  invite,
  pageFor,
} from "../fixtures/accounts";

test("German VAT payer can change the reporting basis and download the same worksheet", async ({
  browser,
}) => {
  const company = await createAccount("Accounting", {
    country: "DE",
    vat_mode: "vat_payer",
    vat_no: "DE111111125",
  });
  const page = await pageFor(browser, company);
  try {
    await page.goto("/exports");
    await page.locator('a[href="/reports/accounting"]').click();
    const pending = page.waitForRequest("**/reports/accounting?*");
    const release = Promise.withResolvers<void>();
    await page.route("**/reports/accounting?*", async (route) => {
      await release.promise;
      await route.continue();
    });
    const downloadButton = page.getByRole("button", { name: "Download draft JSON" });
    await page.locator('select:has(option[value="false"])').selectOption("true");
    await pending;
    try {
      await expect(downloadButton).toBeDisabled();
    } finally {
      release.resolve();
    }
    await expect(page).toHaveURL(/cash=true/);
    await page.route(
      "**/reports/accounting/vat?*",
      (route) => route.fulfill({ status: 422, json: { code: "GERMAN_ACCOUNTING_PERIOD" } }),
      { times: 1 },
    );
    await downloadButton.click();
    await expect(page.getByRole("alert")).toContainText("Select a supported reporting period.");
    await page.route(
      "**/reports/accounting/vat?*",
      (route) => route.continue({ headers: { ...route.request().headers(), "x-account-id": "0" } }),
      { times: 1 },
    );
    await downloadButton.click();
    await expect(page.getByRole("alert")).toContainText("You switched accounts in another tab.");
    const saved = page.waitForEvent("download");
    await downloadButton.click();
    const download = await saved;
    const stream = await download.createReadStream();
    let body = "";
    for await (const part of stream) body += part;
    expect(JSON.parse(body).period.cash).toBe(true);
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("German turnover stays provisional until the business start year is set", async ({
  browser,
}) => {
  const company = await createAccount("Provisional", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    await page.goto("/reports/accounting");
    await expect(page.locator("strong[role=status]")).toContainText("Provisional turnover");
    await expect(page.getByRole("heading", { name: /VAT on purchases/ })).toBeVisible();
    await expect(page.getByText(/This worksheet does not deduct input VAT/)).toBeVisible();
    await expect(page.locator('select:has(option[value="false"])')).toHaveCount(0);
    await page.locator('a[href="/settings/reports"]').first().click();
    await page.locator("#business_start_year").fill("2025");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Report settings saved")).toBeVisible();
    await page.goto("/reports/accounting");
    await expect(page.locator("strong[role=status]")).toContainText("within the limit");
    const contact = await createContact(company.request, { country: "DE" });
    const invoice = await createInvoice(company.request, {
      contact_id: contact.id,
      currency: "EUR",
      issued_on: "2025-11-02",
      lines: [line("25001", "Design", { vat_rate: "0" })],
    });
    await recordInvoicePayment(company.request, invoice.id, {
      paid_on: "2025-11-10",
      amount: "25001",
    });
    await page.goto("/reports/accounting");
    await expect(page.locator("strong[role=status]")).toContainText(
      "Previous year exceeded the limit",
    );
    await expect(page.getByText(/^0(?:[.,]00)?%$/)).toBeVisible();
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("Mobile VAT source lines scroll within the panel and the bank action wraps", async ({
  browser,
}) => {
  const company = await createAccount("Mobile", {
    country: "DE",
    vat_mode: "vat_payer",
    vat_no: "DE111111125",
  });
  const page = await pageFor(browser, company);
  try {
    await page.setViewportSize({ width: 320, height: 780 });
    await createExpense(company.request, {
      currency: "EUR",
      issued_on: "2026-01-15",
      lines: [line("240", "Studio supplies", { vat_rate: "19" })],
      vat_deduction_percent: 100,
    });
    await page.goto("/reports/accounting?year=2026&month=1");
    await page.getByText("Source lines (1)").click();
    const scroller = page.locator('details [data-slot="table-container"]');
    await expect(scroller).toBeVisible();
    expect
      .soft(await scroller.evaluate((el) => el.getBoundingClientRect().right))
      .toBeLessThanOrEqual(320);
    await scroller.evaluate((el) => {
      el.scrollLeft = el.scrollWidth;
    });
    await expect.soft(scroller.getByText("€45.60")).toBeInViewport();
    await createBankAccount(
      company.request,
      { name: "Business", currency: "EUR", iban: "DE89370400440532013000" },
      ACCOUNT_PASSWORD,
    );
    await page.goto("/settings/bank-accounts");
    await page.getByRole("button", { name: "Add bank account" }).click();
    await page.locator("#ba-iban").fill("DE89370400440532013000");
    const suggestion = page.getByRole("button", { name: /COBADE/ });
    await expect(suggestion).toBeVisible();
    expect(await suggestion.evaluate((el) => el.getBoundingClientRect().right)).toBeLessThanOrEqual(
      320,
    );
    await suggestion.click();
    await expect(page.locator("#ba-swift")).toHaveValue("COBADEFFXXX");
    await page.evaluate(() => localStorage.setItem("language", "de-DE"));
    await page.goto("/reports/accounting");
    const tax = page.getByRole("columnheader", { name: "USt", exact: true }).first();
    await expect(tax).toBeInViewport();
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("German small businesses can classify EU services without claiming input VAT", async ({
  browser,
}) => {
  const company = await createAccount("Studio", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    await page.goto("/expenses/create");
    const reverse = page.getByRole("switch", { name: "Reverse charge" });
    await expect(reverse).not.toBeChecked();
    await reverse.click();
    const purchase = page.locator("#eu-purchase");
    await expect(purchase).toHaveValue("");
    await purchase.selectOption({ label: "EU B2B service (§ 13b(1))" });
    await expect(purchase.locator("option:checked")).toHaveText("EU B2B service (§ 13b(1))");
    await expect(page.locator("#vat-deduction-percent")).toHaveCount(0);
    await reverse.click();
    await reverse.click();
    await expect(purchase).toHaveValue("");
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

for (const role of ["accountant", "read"]) {
  test(`German ${role} members see turnover without a broken settings action`, async ({
    browser,
  }) => {
    const company = await createAccount("Provisional", { country: "DE" });
    const email = role + "-" + company.email;
    const { token } = await invite(company.request, { email, role });
    const request = await acceptInvitation(token, {
      email,
      name: "Reader",
      password: ACCOUNT_PASSWORD,
    });
    const page = await pageFor(browser, { email, request });
    try {
      await page.goto("/reports/accounting");
      await expect(page.locator("strong[role=status]")).toContainText("Provisional turnover");
      await expect(page.getByRole("link", { name: /Set your start year/ })).toHaveCount(0);
      await expect(page.getByText(/Ask someone who can edit reports/)).toBeVisible();
      await page.goto("/settings/reports");
      await expect(page.locator("#business_start_year")).toBeDisabled();
      await expect(page.locator("#goal_basis")).toBeDisabled();
    } finally {
      await page.context().close();
      await request.dispose();
      await company.request.dispose();
    }
  });
}
