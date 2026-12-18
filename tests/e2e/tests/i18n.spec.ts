import type { Page } from "@playwright/test";

import { createAccount } from "../fixtures/accounts";
import { expect, test } from "../fixtures/test";

test.use({
  // oxlint-disable-next-line no-empty-pattern
  storageState: async ({}, use) => {
    const { request } = await createAccount("Preferences");
    await use(await request.storageState());
    await request.dispose();
  },
});

const chooseLanguage = async (page: Page, action: string) => {
  await page.getByRole("button", { name: "Preferences s.r.o." }).click();
  await page.getByRole("menuitem", { name: action }).click();
};

test("keeps Czech after reload and switches back to English", async ({ page }) => {
  await page.goto("/");
  await chooseLanguage(page, "Přepnout do češtiny");
  await expect(page.locator("html")).toHaveAttribute("lang", "cs");
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("lang", "cs");
  await expect(page.getByRole("link", { name: "Faktury", exact: true }).first()).toBeVisible();

  await chooseLanguage(page, "Switch to English");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByRole("link", { name: "Invoices", exact: true }).first()).toBeVisible();
});

test("switches the app's theme from the sidebar and stays on the page", async ({ page }) => {
  await page.goto("/invoices");
  await page.getByRole("button", { name: "App appearance" }).click();
  await page.getByRole("menuitemradio", { name: "Dark" }).click();

  await expect(page.locator("html")).toHaveClass(/dark/);
  await expect(page).toHaveURL(/\/invoices$/);
});

test("the phone menu keeps the theme switch next to settings", async ({ page }) => {
  await page.setViewportSize({ width: 375, height: 710 });
  await page.goto("/invoices");
  await page.getByRole("button", { name: "Menu", exact: true }).click();
  await page.getByRole("button", { name: "App appearance" }).click();
  await page.getByRole("menuitemradio", { name: "Dark" }).click();
  await expect(page.locator("html")).toHaveClass(/dark/);
  await expect(page).toHaveURL(/\/invoices$/);
});
