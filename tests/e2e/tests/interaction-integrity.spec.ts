import type { Page } from "@playwright/test";
import { expect, test } from "../fixtures/test";
import { createAccount, ACCOUNT_PASSWORD, updateCompany } from "../fixtures/accounts";
import { app } from "../fixtures/app";

const path = "/settings/documents";
const save = (page: Page) => page.getByRole("button", { name: "Save", exact: true });
const customDue = async (page: Page) => {
  await page.getByLabel("Due date", { exact: true }).selectOption("custom");
  return page.getByRole("spinbutton", { name: "Custom due date in days" });
};

const delaySave = async (page: Page) => {
  const started = Promise.withResolvers<void>();
  const release = Promise.withResolvers<void>();
  await page.route("**" + path, async (route) => {
    if (route.request().method() === "PUT") {
      started.resolve();
      await release.promise;
    }
    await route.continue();
  });
  await page.locator("#invoice_note").fill("Revised note");
  await save(page).click();
  await started.promise;
  return release.resolve;
};

test("a delayed note save preserves terms saved meanwhile in another tab", async ({
  page,
  context,
}) => {
  const account = await createAccount("Concurrent terms");
  try {
    await context.addCookies((await account.request.storageState()).cookies);
    const other = await context.newPage();
    await Promise.all([page.goto(path), other.goto(path)]);
    const read = async () => (await app(account.request).props(path)).settings;
    const resume = await delaySave(page);
    const result = page.waitForResponse(
      (res) => res.request().method() === "PUT" && new URL(res.url()).pathname === path,
    );
    try {
      await (await customDue(other)).fill("27");
      await save(other).click();
      await expect.poll(async () => (await read()).due).toBe(27);
    } finally {
      resume();
    }
    await result;
    expect((await read()).due).toBe(27);
  } finally {
    await account.request.dispose();
  }
});

test("footer edits made during a note save survive the response", async ({ page, context }) => {
  const account = await createAccount("Later edits");
  try {
    await context.addCookies((await account.request.storageState()).cookies);
    await page.goto(path);
    const resume = await delaySave(page);
    const footer = page.locator("#footer_note");
    try {
      if (!(await footer.isEditable())) return;
      await footer.fill("Keep this footer");
    } finally {
      resume();
    }
    await expect(page.getByText("The document defaults were saved.")).toBeVisible();
    await expect(footer).toHaveValue("Keep this footer");
    if ((await app(account.request).props(path)).settings.footer_note !== "Keep this footer") {
      await expect(save(page)).toBeEnabled();
    }
  } finally {
    await account.request.dispose();
  }
});

test("clearing the custom term and pressing Enter does not make invoices due immediately", async ({
  page,
  context,
}) => {
  const account = await createAccount("Custom terms");
  try {
    await context.addCookies((await account.request.storageState()).cookies);
    await page.goto(path);
    const days = await customDue(page);
    await days.fill("");
    const result = page
      .waitForResponse(
        (res) => res.request().method() === "PUT" && new URL(res.url()).pathname === path,
        { timeout: 2000 },
      )
      .catch(() => null);
    await days.press("Enter");
    await result;
    expect((await app(account.request).props(path)).settings.due).toBe(14);
    await save(page).click();
    expect((await app(account.request).props(path)).settings.due).toBe(14);
    await days.fill("0");
    await save(page).click();
    await expect.poll(async () => (await app(account.request).props(path)).settings.due).toBe(0);
  } finally {
    await account.request.dispose();
  }
});

test("renaming a company preserves a concurrent postal address change", async ({
  page,
  context,
}) => {
  const account = await createAccount("Concurrent billing", { city: "Brno" });
  try {
    await context.addCookies((await account.request.storageState()).cookies);
    await page.goto("/settings/company?edit=1");
    await page.getByRole("textbox", { name: "Password" }).fill(ACCOUNT_PASSWORD);
    await page.getByRole("button", { name: "Confirm password" }).click();
    const name = page.getByLabel(/Company name or full name/);
    await name.fill("Nový název");
    const company = async () => (await app(account.request).props("/settings/company")).company;
    await updateCompany(account.request, { city: "Praha" });
    expect((await company()).city).toBe("Praha");
    await expect(name).toHaveValue("Nový název");
    await save(page).click();
    await expect(page).toHaveURL(/\/settings\/company$/);
    expect(await company()).toMatchObject({ name: "Nový název", city: "Praha" });
  } finally {
    await account.request.dispose();
  }
});
