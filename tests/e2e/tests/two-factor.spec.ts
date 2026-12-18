import { expect, test } from "../fixtures/test";
import type { Browser } from "@playwright/test";

import { ACCOUNT_PASSWORD, createAccount, pageFor } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { totp } from "../fixtures/totp";
import { webUrl } from "../scripts/stack";

test.describe.configure({ mode: "serial" });

let owner: Account;
let secret = "";
let backupCodes: string[] = [];

test.beforeAll(async () => {
  owner = await createAccount("Dvoufázová");
});

const signIn = async (browser: Browser) => {
  const context = await browser.newContext({
    baseURL: webUrl,
    locale: "en-GB",
    storageState: { cookies: [], origins: [] },
  });
  const page = await context.newPage();
  await page.goto("/login");
  await page.getByLabel("Email").fill(owner.email);
  await page.getByLabel("Password", { exact: true }).fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Sign in", exact: true }).click();
  return page;
};

test("turns on 2FA from the 2FA chip with a QR code and backup codes", async ({ browser }) => {
  const page = await pageFor(browser, owner);
  await page.goto("/settings/user");
  await page.getByRole("link", { name: "Two-factor authentication is off" }).click();
  await expect(
    page.getByRole("heading", { name: "Turn on two-factor authentication" }),
  ).toBeVisible();
  await expect(page.getByLabel("Account password")).toBeVisible();
  await page.getByLabel("Account password").fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Continue" }).click();

  await expect(
    page.getByRole("heading", { name: "Two-factor authentication setup" }),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Copy setup key" })).toBeVisible();
  secret = (await page.locator("code").textContent()) ?? "";
  expect(secret).toMatch(/^[A-Z2-7]+=*$/);
  await page.getByLabel("Six-digit code").fill(totp(secret));
  await page.getByRole("button", { name: "Finish" }).click();

  await expect(
    page.getByRole("heading", { name: "Finally, save your backup codes" }),
  ).toBeVisible();
  backupCodes = await page.getByRole("listitem").allTextContents();
  expect(backupCodes).toHaveLength(10);
  expect(backupCodes[0]).toMatch(/^[0-9a-f]{6}-[0-9a-f]{6}$/);
  await page.getByRole("button", { name: "I saved my codes" }).click();
  await expect(page.getByRole("link", { name: "Two-factor authentication is on" })).toBeVisible();
});

test("asks for the code from the app after the password", async ({ browser }) => {
  const page = await signIn(browser);
  await page.getByLabel("Verification code").fill("000000");
  await page.getByRole("button", { name: "Verify" }).click();
  await expect(page.getByLabel("Verification code")).toHaveAttribute("aria-invalid", "true");

  await page.getByLabel("Verification code").fill(totp(secret));
  await page.getByRole("button", { name: "Verify" }).click();
  await expect(page).toHaveURL(`${webUrl}/dashboard`);
});

test("signs in once with a backup code", async ({ browser }) => {
  const page = await signIn(browser);
  await page.getByRole("button", { name: "Use a backup code" }).click();
  await page.getByLabel("Backup code").fill(backupCodes[0]!);
  await page.getByRole("button", { name: "Verify" }).click();
  await expect(page).toHaveURL(`${webUrl}/dashboard`);
});

test("replaces recovery codes only after confirming the password and the action", async ({
  browser,
}) => {
  const page = await pageFor(browser, owner);
  await page.goto("/settings/user/two-factor");
  await page.getByRole("button", { name: "New backup codes" }).click();
  await page.getByLabel("Password", { exact: true }).fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Confirm password" }).click();
  await page.getByRole("button", { name: "Generate new codes" }).click();
  await expect(page.getByRole("listitem")).toHaveCount(10);
  expect(await page.getByRole("listitem").allTextContents()).not.toContain(backupCodes[1]);
  await page.context().close();
});

test("turns 2FA off with the password", async ({ browser }) => {
  const page = await signIn(browser);
  await page.getByLabel("Verification code").fill(totp(secret));
  await page.getByRole("button", { name: "Verify" }).click();
  await expect(page).toHaveURL(`${webUrl}/dashboard`);

  await page.goto("/settings/user/two-factor");
  await expect(
    page.getByRole("heading", { name: "Turn off two-factor authentication" }),
  ).toBeVisible();
  await page.getByLabel("Account password").fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Turn off" }).click();
  await expect(
    page.getByRole("heading", { name: "Turn on two-factor authentication" }),
  ).toBeVisible();
  await page.goto("/settings/user");
  await expect(page.getByRole("link", { name: "Two-factor authentication is off" })).toBeVisible();
});
