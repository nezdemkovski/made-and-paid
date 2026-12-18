import { expect, test } from "../fixtures/test";

import { createAccount } from "../fixtures/accounts";
import { app } from "../fixtures/app";
import { createFlow } from "../fixtures/deals";

test.use({
  // oxlint-disable-next-line no-empty-pattern
  storageState: async ({}, use) => {
    const { request } = await createAccount("Fixed exchange rate");
    await use(await request.storageState());
    await request.dispose();
  },
});

test("adds, edits and deletes a fixed exchange rate", async ({ page, request }) => {
  await page.goto("/settings/documents");
  await page.getByRole("link", { name: "Custom rates" }).click();
  await expect(page.getByRole("heading", { name: "Fixed exchange rates", level: 1 })).toBeVisible();
  await page.getByRole("button", { name: "Add rate" }).click();
  await expect(page.getByLabel("Currency").locator("option[value=CZK]")).toHaveCount(0);

  await page.getByLabel("Currency").selectOption("EUR");
  await page.getByLabel("Rate", { exact: true }).fill("abc");
  await page.getByRole("link", { name: "User account" }).click();
  await page
    .getByRole("region", { name: /Save your changes/ })
    .getByRole("button", { name: "Save rate" })
    .click();
  await expect(page.getByText("The rate field is required.")).toBeVisible();
  await expect(page.getByLabel("Rate", { exact: true })).toHaveValue("abc");
  await expect(page.getByLabel("Rate", { exact: true })).toBeFocused();

  await expect(page.getByRole("region", { name: /Save your changes/ })).toHaveCount(0);
  await page.getByLabel("Rate", { exact: true }).fill("24.5");
  await page.getByRole("button", { name: "Save rate" }).click();
  await expect(page.getByText("The exchange rate was added.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Fixed exchange rates", level: 1 })).toBeVisible();
  await expect(page.getByRole("listitem").filter({ hasText: "EUR" })).toContainText("24.5");
  await expect(
    page.getByRole("button", { name: /EUR/ }).filter({ hasText: "24.5" }),
  ).toHaveAttribute("aria-pressed", "true");
  await page.getByRole("button", { name: "Add rate" }).click();
  await expect(page.getByLabel("Currency")).toBeVisible();
  await expect(page.getByLabel("Currency").locator("option[value=EUR]")).toHaveCount(0);

  await page
    .getByRole("navigation", { name: "Fixed exchange rates" })
    .getByRole("button", { name: /EUR/ })
    .click();
  await expect(
    page.getByText(
      "The new rate also applies to future invoices and expenses created from templates or on a schedule.",
    ),
  ).toBeVisible();
  await page.getByLabel("Rate", { exact: true }).fill("25.1");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByRole("listitem").filter({ hasText: "EUR" })).toContainText("25.1");

  const { rates } = await app(request).props("/settings/exchange-rates");
  expect(rates).toMatchObject([{ currency: "EUR", rate: "25.100000" }]);

  await page.getByRole("button", { name: "Delete fixed exchange rate for EUR" }).click();
  const deletion = page.getByRole("region", { name: "Delete this fixed exchange rate?" });
  await expect(deletion).toContainText("EUR");
  await deletion.getByRole("button", { name: "Delete fixed exchange rate for EUR" }).click();
  await expect(page.getByText("The exchange rate was deleted.")).toBeVisible();
  await expect(page.getByRole("button", { name: "Add rate" })).toBeVisible();
  expect((await app(request).props("/settings/exchange-rates")).rates).toEqual([]);
});

test.describe("fixed rate lookup", () => {
  test.beforeEach(async ({ request }) => {
    await app(request).expectOk("POST", "/settings/exchange-rates", {
      currency: "EUR",
      rate: "25.1",
    });
  });

  test("prefills the fixed rate when a new invoice switches to the currency", async ({ page }) => {
    await page.goto("/invoices/create");
    await page.locator("#currency").selectOption("EUR");
    await expect(page.getByLabel("Exchange rate", { exact: true }).first()).toHaveValue("25.1");
  });

  test("looks up the deal currency and keeps an edited rate", async ({ page, request }) => {
    await createFlow(request);
    await page.goto("/deals/create");
    const currency = page.getByLabel("Currency", { exact: true });
    const rate = page.locator("#deal-rate");
    await currency.selectOption("EUR");
    await expect(rate).toHaveValue(/^25[.,]10*$/);
    await rate.fill("24.495");
    await page.locator("#deal-start").fill("01.11.2026");
    await page.locator("#deal-name").fill("Export");
    await expect(rate).toHaveValue("24.495");
    await currency.selectOption("CZK");
    await expect(rate).toHaveCount(0);
    await currency.selectOption("EUR");
    await expect(rate).toHaveValue(/^25[.,]10*$/);
  });
});
