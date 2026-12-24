import { expect, test } from "../fixtures/test";
import { createExpense, recordExpensePayment } from "../fixtures/expenses";
import { createAccount, pageFor } from "../fixtures/accounts";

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
    const datev = page.locator('form[action$="/datev"]');
    const advisor = datev.locator('input[name="advisor"]');
    await advisor.fill("1234");
    await datev.locator('input[name="client"]').fill("567");
    await page.locator('select:has(option[value="false"])').selectOption("true");
    await expect(page).toHaveURL(/cash=true/);
    const saved = page.waitForEvent("download");
    await page.locator('a[href^="/reports/accounting/vat?"]').click();
    const download = await saved;
    const stream = await download.createReadStream();
    let body = "";
    for await (const part of stream) body += part;
    expect(JSON.parse(body).period.cash).toBe(true);
    await expect(advisor).toHaveValue("1234");
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("Empty DATEV and EÜR exports explain the refusal without losing the form", async ({
  browser,
}) => {
  const company = await createAccount("Export", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    await page.goto("/reports/accounting");
    const datev = page.locator('form[action$="/datev"]');
    const advisor = datev.locator('input[name="advisor"]');
    await advisor.fill("1234");
    await datev.locator('input[name="client"]').fill("567");
    const pending = page.waitForRequest("**/reports/accounting/datev?*");
    const release = Promise.withResolvers<void>();
    await page.route("**/reports/accounting/datev?*", async (route) => {
      await release.promise;
      await route.continue();
    });
    await datev.getByRole("button").click();
    await pending;
    try {
      expect(await advisor.isDisabled()).toBe(true);
      expect(await datev.locator('select[name="year"]').isDisabled()).toBe(true);
    } finally {
      release.resolve();
    }
    await expect(datev.getByRole("alert")).toContainText("No eligible records in this period.");
    await expect(advisor).toBeEnabled();
    await expect(advisor).toHaveValue("1234");
    await expect(page).toHaveURL(/accounting$/);
    const eur = page.locator('form[action$="/eur"]');
    await eur.getByRole("button").click();
    await expect(eur.getByRole("alert")).toContainText("No eligible records in this period.");
    const paidExpense = async (tags: string[]) => {
      const expense = await createExpense(company.request, {
        issued_on: "2026-01-03",
        currency: "EUR",
        tags,
      });
      return recordExpensePayment(company.request, expense.id, {
        paid_on: "2026-01-04",
        amount: expense.total,
      });
    };
    await paidExpense(["EUR-229"]);
    const saved = page.waitForEvent("download", { timeout: 5000 });
    await eur.getByRole("button").click();
    expect((await saved).suggestedFilename()).toBe("Anlage-EUER-2026.zip");
    await expect(eur.getByRole("alert")).toHaveCount(0);
    const conflict = await paidExpense(["EUR-229", "EUR-280"]);
    await eur.getByRole("button").click();
    await expect(eur.getByRole("alert").getByRole("link")).toHaveAttribute(
      "href",
      `/expenses/${conflict.id}`,
    );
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
    await page.locator('a[href="/settings/reports"]').first().click();
    await page.locator("#business_start_year").fill("2025");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Report settings saved")).toBeVisible();
    await page.goto("/reports/accounting");
    await expect(page.locator("strong[role=status]")).toContainText("within the limit");
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});
