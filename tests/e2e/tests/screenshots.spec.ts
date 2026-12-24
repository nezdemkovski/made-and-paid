import { join } from "node:path";
import type { Page } from "@playwright/test";
import { ACCOUNT_PASSWORD, createAccount, pageFor } from "../fixtures/accounts";
import { createBankAccount } from "../fixtures/bank";
import { line } from "../fixtures/documents";
import { createExpense } from "../fixtures/expenses";
import { expect, test } from "../fixtures/test";
import { stackDir } from "../scripts/stack";

test.skip(!process.env.PR_SCREENSHOTS, "Capture pull request screenshots on demand");

async function capture(page: Page, name: string) {
  await page.evaluate(() => document.fonts.ready.then(() => undefined));
  await page.screenshot({
    path: join(stackDir, "screenshots", name + ".png"),
    fullPage: true,
    animations: "disabled",
  });
}

test("German bookkeeping on desktop and mobile", async ({ browser }) => {
  const account = await createAccount("Clara Weber", {
    name: "Atelier Weber",
    country: "DE",
    vat_mode: "vat_payer",
    vat_no: "DE111111125",
  });
  const page = await pageFor(browser, account);
  try {
    await page.setViewportSize({ width: 1440, height: 960 });
    await createExpense(account.request, {
      currency: "EUR",
      issued_on: "2026-01-15",
      lines: [line("240", "Studio supplies", { vat_rate: "19" })],
      vat_deduction_percent: 100,
    });
    await page.goto("/exports");
    const accounting = page.locator('a[href="/reports/accounting"]');
    await expect(accounting).toBeVisible();
    await capture(page, "exports");
    await page.goto("/reports");
    await expect(accounting).toBeVisible();
    await capture(page, "reports");
    await page.goto("/reports/accounting?year=2026&month=1");
    const form = page.locator('form[action$="/datev"]');
    await form.locator('[name="advisor"]').fill("1234");
    await form.locator('[name="client"]').fill("567");
    await page.locator('a[href^="/reports/accounting/vat?"]').waitFor();
    await capture(page, "accounting");
    await page.setViewportSize({ width: 390, height: 844 });
    await capture(page, "accounting-mobile");
    await page.setViewportSize({ width: 1440, height: 960 });
    await page.goto("/expenses/create");
    await page.getByRole("switch", { name: "Reverse charge" }).click();
    await page.locator("#eu-purchase").selectOption({ index: 1 });
    await capture(page, "expense-vat");
    const bank = await createBankAccount(
      account.request,
      { name: "Business", currency: "EUR", iban: "DE89370400440532013000" },
      ACCOUNT_PASSWORD,
    );
    await page.goto("/settings/bank-accounts");
    await page.getByRole("button", { name: "Add bank account" }).click();
    await page.locator("#ba-iban").fill("DE89370400440532013000");
    await page.getByRole("button", { name: /COBADE/ }).waitFor();
    await capture(page, "iban-lookup");
    await page.goto(`/bank/accounts/${bank.id}`);
    await page.getByRole("button", { name: "Import statement" }).click();
    await page
      .getByText(/CAMT.053/)
      .first()
      .waitFor();
    await capture(page, "statement-import");
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});

test("German small business turnover", async ({ browser }) => {
  const account = await createAccount("Mia Fischer", { name: "Studio Fischer", country: "DE" });
  const page = await pageFor(browser, account);
  try {
    await page.goto("/settings/reports");
    await page.locator("#business_start_year").fill("2025");
    await capture(page, "report-settings");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Report settings saved")).toBeVisible();
    await page.goto("/reports/accounting");
    await expect(page.locator("strong[role=status]")).toContainText("within the limit");
    await capture(page, "turnover");
    await page.goto("/dashboard");
    await page.getByRole("main").waitFor();
    await capture(page, "dashboard");
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});
