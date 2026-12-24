import { expect, test } from "../fixtures/test";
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
    await page.locator('select:has(option[value="false"])').selectOption("true");
    await expect(page).toHaveURL(/cash=true/);
    const saved = page.waitForEvent("download");
    await page.locator('a[href^="/reports/accounting/vat?"]').click();
    const download = await saved;
    const stream = await download.createReadStream();
    let body = "";
    for await (const part of stream) body += part;
    expect(JSON.parse(body).period.cash).toBe(true);
    await expect(page.locator('input[name="advisor"]')).toBeVisible();
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});
