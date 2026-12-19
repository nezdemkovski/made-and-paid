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

const chooseLanguage = async (page: Page, language: string) => {
  await page.getByRole("button", { name: "Preferences s.r.o." }).click();
  await page.getByRole("menuitem", { name: /^(Language|Jazyk|Sprache)/ }).click();
  const saved = page.waitForResponse(
    (res) => res.url().endsWith("/settings/interface") && res.request().method() === "PUT",
  );
  await page.getByRole("menuitemradio", { name: language }).click();
  await saved;
};

test("keeps Czech after reload and switches back to English", async ({ page }) => {
  await page.goto("/");
  await chooseLanguage(page, "Čeština");
  await expect(page.locator("html")).toHaveAttribute("lang", "cs");
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("lang", "cs");
  await expect(page.getByRole("link", { name: "Faktury", exact: true }).first()).toBeVisible();

  await chooseLanguage(page, "English");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByRole("link", { name: "Invoices", exact: true }).first()).toBeVisible();
});

test("Austrian German keeps its own words and shares the rest with German", async ({ page }) => {
  await page.goto("/");
  await chooseLanguage(page, "Deutsch (Deutschland)");
  await expect(page.locator("html")).toHaveAttribute("lang", "de-DE");
  await expect(page.getByRole("link", { name: "Rechnungen", exact: true }).first()).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Bank und Kasse", exact: true }).first(),
  ).toBeVisible();

  await chooseLanguage(page, "Deutsch (Österreich)");
  await expect(page.locator("html")).toHaveAttribute("lang", "de-AT");
  await page.reload();
  await expect(page.locator("html")).toHaveAttribute("lang", "de-AT");
  await expect(page.getByRole("link", { name: "Rechnungen", exact: true }).first()).toBeVisible();
  await expect(
    page.getByRole("link", { name: "Bank und Kassa", exact: true }).first(),
  ).toBeVisible();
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

test("confirms a language change in the newly chosen language", async ({ page }) => {
  await page.goto("/");
  await chooseLanguage(page, "Deutsch (Deutschland)");
  await expect(page.getByText("Einstellungen gespeichert.")).toBeVisible();
});

test("keeps the current language when the save is refused", async ({ page }) => {
  await page.goto("/");
  await page.route("**/settings/interface", (route) =>
    route.request().method() === "PUT"
      ? route.fulfill({ status: 409, json: { code: "ACCOUNT_CHANGED" } })
      : route.continue(),
  );
  await chooseLanguage(page, "Deutsch (Deutschland)");
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
  await expect(page.getByRole("link", { name: "Invoices", exact: true }).first()).toBeVisible();
});

test("an unavailable language keeps the interface usable and its toasts working", async ({
  page,
}) => {
  await page.route(/\/assets\/de(-[A-Z]{2})?-[\w-]+\.js$/, (route) => route.abort());
  await page.goto("/");
  await chooseLanguage(page, "Deutsch (Deutschland)");
  await expect(page.getByText("Something went wrong")).toBeVisible();
  await expect(page.getByText("The preferences were saved.")).toBeVisible();
  await expect(page.locator("html")).toHaveAttribute("lang", "en");
});
