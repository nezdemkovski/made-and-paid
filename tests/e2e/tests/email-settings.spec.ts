import { expect, test } from "../fixtures/test";
import type { Page } from "@playwright/test";

import {
  ACCOUNT_PASSWORD,
  createAccount,
  pageFor,
  renewLoginWithoutConfirmation,
} from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { emailSettingsOf } from "../fixtures/emails";
import { E2E } from "../scripts/stack";

test.describe.configure({ mode: "serial" });

let account: Account;
let page: Page;

test.beforeAll(async ({ browser }) => {
  account = await createAccount("Emails", { email: "fakturace@emaily.test" });
  page = await pageFor(browser, account);
});

test.afterAll(async () => {
  await page?.close();
  await account?.request.dispose();
});

test("shows the sending overview and edits the sender", async () => {
  await page.goto("/settings/emails");
  await expect(page.getByRole("heading", { name: "Email templates" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Sending", exact: true })).toBeVisible();
  await expect(page.getByText("Link to the online invoice")).toBeVisible();
  await expect(page.getByText("Not set")).toBeVisible();
  await expect(
    page.getByText(
      "Sent manually · Due date reminder, Overdue reminder, Invoice after advance payment, Thank you",
    ),
  ).toBeVisible();
  await expect(
    page.getByText("Made & Paid sends email through its default mail server."),
  ).toBeVisible();

  await page.getByRole("main").getByRole("link", { name: "Edit" }).click();
  await expect(page).toHaveURL(/\/settings\/emails\/edit$/);
  await page.getByLabel("Sender").fill("Jan Novák");
  await expect(page.getByText("Recipients will see Jan Novák <hello@example.com>")).toBeVisible();
  await page
    .getByRole("radiogroup", { name: "Invoice attachments" })
    .getByRole("radio", { name: "Attach", exact: true })
    .check();
  await page
    .getByRole("radiogroup", { name: "Thank clients for paying" })
    .getByRole("radio", { name: "Automatically once the client pays the invoice" })
    .check();
  await page.getByRole("button", { name: "Save" }).click();

  await expect(page.getByText("Email settings saved")).toBeVisible();
  await expect(page).toHaveURL(/\/settings\/emails$/);
  await expect(page.getByText("Jan Novák <hello@example.com>")).toBeVisible();
  await expect(page.getByText("fakturace@emaily.test")).toBeVisible();
  await expect(
    page.getByText("Link to the online invoice with a PDF attached (Attach)"),
  ).toBeVisible();
  await expect(
    page.getByText(
      "Sent manually · Due date reminder, Overdue reminder, Invoice after advance payment",
    ),
  ).toBeVisible();
});

test("sends through own SMTP: prefill, password kept secret, turn off", async () => {
  await page.goto("/settings/emails");
  await page.getByRole("link", { name: "SMTP", exact: true }).click();
  await expect(page).toHaveURL(/\/settings\/user\/confirm-password$/);
  await expect(page.getByLabel("Server address")).toHaveCount(0);
  await page.getByRole("textbox", { name: "Password" }).fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Confirm password" }).click();
  await page.getByLabel("Email address").fill("faktury@seznam.cz");
  await page.getByRole("button", { name: "Prefill" }).click();
  await expect(page.getByLabel("Server address")).toHaveValue("smtp.seznam.cz");
  const port = page.getByRole("spinbutton", { name: /^Port/ });
  await expect(port).toHaveValue("465");
  await expect(page.getByLabel("User name")).toHaveValue("faktury@seznam.cz");
  const ownSmtp = new URL(E2E.ownSmtpUrl);
  await page.getByLabel("Server address").fill(ownSmtp.hostname);
  await port.fill(ownSmtp.port);
  await page.getByRole("switch", { name: "Encrypted connection (SSL/TLS)" }).uncheck();
  await page.getByLabel("Email password").fill("tajne-heslo");
  await page.getByLabel("Sender name").fill("Invoices");
  await expect(page.getByText("Recipients will see Invoices <faktury@seznam.cz>")).toBeVisible();
  await renewLoginWithoutConfirmation(page, account);
  const save = page.getByRole("button", { name: "Set up sending" });
  const blockedSave = page.waitForResponse(
    (response) =>
      new URL(response.url()).pathname === "/settings/smtp" &&
      response.request().method() === "PUT",
  );
  await save.click();
  expect((await blockedSave).status()).toBe(423);
  const check = page.getByRole("region", { name: "Password confirmation" });
  await expect(check).toBeVisible();
  await check.getByLabel("Password", { exact: true }).fill("incorrect");
  await check.getByRole("button", { name: "Confirm password" }).click();
  await expect(check.getByLabel("Password", { exact: true })).toHaveValue("");
  await check.getByRole("button", { name: "Cancel" }).click();
  await expect(page.getByLabel("Email password")).toHaveValue("tajne-heslo");
  await expect(page.getByLabel("Sender name")).toHaveValue("Invoices");
  await save.click();
  await check.getByLabel("Password", { exact: true }).fill(ACCOUNT_PASSWORD);
  await check.getByRole("button", { name: "Confirm password" }).click();
  await expect(check).toHaveCount(0);
  expect((await emailSettingsOf(account.request)).own_smtp).toBe(false);
  await expect(page.getByLabel("Email password")).toHaveValue("tajne-heslo");
  await save.click();

  await expect(page.getByText("Custom SMTP enabled")).toBeVisible();
  await expect(
    page.getByText(`Your mail server (${ownSmtp.hostname}) sends messages from your address.`),
  ).toBeVisible();
  await expect(page.getByText("Invoices <faktury@seznam.cz>")).toBeVisible();
  const settings = await emailSettingsOf(account.request);
  expect(settings).not.toHaveProperty("smtp_password");
  expect(settings).not.toHaveProperty("smtp_password_set");
  expect(settings).not.toHaveProperty("smtp_user");

  await page.goto("/settings/smtp/edit");
  await expect(page.getByLabel("Email password")).toHaveValue("");
  await expect(page.getByText("Leave this field blank to keep your saved password.")).toBeVisible();
  await page.goto("/settings/emails");

  await page.getByRole("button", { name: "Turn off" }).click();
  await renewLoginWithoutConfirmation(page, account);
  await page
    .getByRole("region", { name: /Turn off sending/ })
    .getByRole("button", { name: "Turn off" })
    .click();
  await check.getByLabel("Password", { exact: true }).fill(ACCOUNT_PASSWORD);
  await check.getByRole("button", { name: "Confirm password" }).click();
  await expect(check).toHaveCount(0);
  expect((await emailSettingsOf(account.request)).smtp_host).toBe(ownSmtp.hostname);
  await page.getByRole("button", { name: "Turn off" }).click();
  await page
    .getByRole("region", { name: /Turn off sending/ })
    .getByRole("button", { name: "Turn off" })
    .click();
  await expect(page.getByText("Custom SMTP disabled")).toBeVisible();
  await expect(
    page.getByText("Made & Paid sends email through its default mail server."),
  ).toBeVisible();
});
