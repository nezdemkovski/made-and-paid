import type { Page } from "@playwright/test";

import { expect, test } from "../fixtures/test";

import { unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { TEST_USER } from "../fixtures/user";
import { E2E, webUrl, workerApiAuthFile } from "../scripts/stack.ts";

const host = "books.home.arpa";

test.use({
  baseURL: `http://${host}:${E2E.appPort}`,
  launchOptions: { args: [`--host-resolver-rules=MAP ${host} 127.0.0.1`] },
  storageState: { cookies: [], origins: [] },
});

const signIn = async (page: Page) => {
  await page.goto("/login");
  expect(await page.evaluate(() => window.isSecureContext)).toBe(false);
  await page.getByLabel("Email").fill(TEST_USER.email);
  await page.getByLabel("Password", { exact: true }).fill(TEST_USER.password);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  await expect(page).toHaveURL(/\/dashboard$/);
};

test("signs in, moves between pages and goes back over plain HTTP", async ({ page }) => {
  await signIn(page);
  await page.getByRole("link", { name: "Contacts", exact: true }).click();
  await expect(page.getByRole("heading", { name: "Contacts", exact: true })).toBeVisible();
  await expect(page).toHaveURL(/\/contacts/);
  await page.goBack();
  await expect(page).toHaveURL(/\/dashboard$/);
  await expect(page.getByRole("heading", { name: "Contacts", exact: true })).toBeHidden();
});

test("autosaves and issues an invoice over plain HTTP", async ({ page, playwright }, testInfo) => {
  const api = await playwright.request.newContext({
    baseURL: webUrl,
    storageState: workerApiAuthFile(testInfo.parallelIndex),
  });
  const contact = await createContact(api);
  await api.dispose();
  await signIn(page);
  await page.goto("/invoices/create");
  await page.getByRole("combobox", { name: "Client" }).fill(contact.name);
  await page
    .getByRole("option", { name: new RegExp(contact.name) })
    .first()
    .click();
  const autosaved = page.waitForResponse(
    (res) => res.request().headers()["x-inertia-partial-data"] === "autosave",
  );
  await page.getByRole("textbox", { name: "Description" }).fill(unique("Consulting"));
  await page.getByRole("textbox", { name: "Unit price" }).fill("1200");
  await autosaved;
  await page.getByRole("button", { name: "Create invoice", exact: true }).click();
  await expect(page).toHaveURL(/\/invoices\/\d+$/);
});

test("copies a link over plain HTTP", async ({ page }) => {
  await signIn(page);
  await page.goto("/events");
  await page.getByRole("button", { name: "RSS", exact: true }).click();
  const link = page.getByRole("link", { name: "Events", exact: true });
  const href = await link.evaluate((a: HTMLAnchorElement) => a.href);
  const copy = page.getByRole("button", { name: /Copy Events RSS link/ });
  await copy.click();
  await expect(page.getByText("Copied", { exact: true })).toBeVisible();
  await expect(copy).toBeFocused();
  await page.goto("/contacts/create");
  const field = page.getByRole("textbox").first();
  await field.focus();
  await page.keyboard.press("ControlOrMeta+V");
  await expect(field).toHaveValue(href);
});
