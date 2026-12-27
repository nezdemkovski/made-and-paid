import { expect, test } from "../fixtures/test";

import {
  ACCOUNT_PASSWORD,
  createAccount,
  pageFor,
  renewLoginWithoutConfirmation,
} from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { createContact } from "../fixtures/contacts";
import { createInvoice, invoiceOf } from "../fixtures/invoices";

test.describe.configure({ mode: "serial" });

let account: Account;

test.beforeAll(async () => {
  account = await createAccount("Kavárna");
});

test("sets up EET after the password, verified with a test message", async ({ browser }) => {
  const page = await pageFor(browser, account);
  await page.goto("/settings/eet");
  const empty = page.locator(".settings-empty");
  await expect(empty.getByRole("heading", { name: "EET is not set up yet." })).toBeVisible();

  await empty.getByRole("link", { name: "Set up EET" }).click();
  await page.getByRole("textbox", { name: "Password" }).fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Confirm password" }).click();

  await expect(
    page.getByText("A test message checks the EET connection without registering a sale."),
  ).toBeVisible();
  const certificate = page.getByRole("button", { name: /^Certificate/ });
  await certificate.setInputFiles({
    name: "CA_EET.p12",
    mimeType: "application/x-pkcs12",
    buffer: Buffer.from("test certificate"),
  });
  await page.getByLabel("Certificate password").fill("heslo");
  await page.getByLabel("EET taxpayer ID (EIČ)").fill("CZ25596641");
  await page.getByLabel("Recording unit").fill("303");
  await expect(page.getByPlaceholder("E.g. Kasa1")).toBeVisible();
  await page.getByLabel("Cash register").fill("Kasa1");
  await page.getByRole("switch", { name: "Switch on for new invoices" }).click();
  await expect(page.getByRole("switch", { name: "Test environment" })).toBeChecked();
  await renewLoginWithoutConfirmation(page, account);
  const save = page.getByRole("button", { name: "Save settings" });
  await save.click();
  const check = page.getByRole("region", { name: "Password confirmation" });
  await check.getByLabel("Password", { exact: true }).fill(ACCOUNT_PASSWORD);
  await check.getByRole("button", { name: "Confirm password" }).click();
  await expect(check).toHaveCount(0);
  await expect(certificate).toHaveValue(/CA_EET\.p12$/);
  await expect(page.getByLabel("Certificate password")).toHaveValue("heslo");
  await save.click();

  await expect(page).toHaveURL(/\/settings\/eet$/);
  await expect(page.getByText("The EET settings were saved.")).toBeVisible();
  await expect(page.getByText("Kasa1")).toBeVisible();
  await expect(page.getByText("Test environment (Playground)")).toBeVisible();
});

test("records a new invoice in EET and shows its status and POK", async ({ browser }) => {
  const contact = await createContact(account.request);
  const invoice = await createInvoice(account.request, { contact_id: contact.id, price: "1210" });
  expect(invoice.fiscalization).toBe(true);

  const page = await pageFor(browser, account);
  await page.goto(`/invoices/${invoice.id}`);
  const recorded = page.getByRole("button", { name: "Recorded in EET", exact: true });
  await expect(recorded).toBeVisible({ timeout: 20_000 });
  await recorded.click();
  await expect(page.getByText(/POK: [0-9a-f-]+-ff/)).toBeVisible();

  await page.goto("/invoices");
  await expect(page.getByLabel("Recorded in EET", { exact: true }).first()).toBeVisible();

  await page.goto("/settings/eet");
  const sales = page.getByRole("region", { name: "Sales in EET" });
  await expect(sales.getByRole("link", { name: invoice.number! })).toBeVisible();
  await sales.getByRole("link", { name: "Show all sales" }).click();
  await expect(page).toHaveURL(/\/bank\/eet-sales$/);
  await expect(page.getByRole("link", { name: invoice.number! })).toBeVisible();

  await page.goto("/bank");
  await page
    .getByRole("navigation", { name: "Bank accounts and cash" })
    .getByRole("link", { name: "EET sales" })
    .click();
  await expect(page).toHaveURL(/\/bank\/eet-sales$/);
  await page.goto(`/invoices/${invoice.id}`);
  await page.getByRole("button", { name: "More", exact: true }).click();
  await page.getByRole("menuitem", { name: "Cancel", exact: true }).click();
  await page.getByLabel("Earlier EET refund time", { exact: false }).fill(new Date().toISOString());
  await page.getByRole("button", { name: "Cancel invoice", exact: true }).click();
  await expect
    .poll(async () => (await invoiceOf(account.request, invoice.id)).status)
    .toBe("cancelled");
});

test("shows the EET switch in the invoice form's more options", async ({ browser }) => {
  const page = await pageFor(browser, account);
  await page.goto("/invoices/create");
  await page.getByRole("button", { name: /More options/ }).click();
  await expect(page.getByRole("switch", { name: "Record in EET" })).toBeChecked();
  const at = page.getByLabel(/Earlier EET payment/);
  await at.fill("2026-01-15T10:30:00+01:00");
  const fiscalize = page.getByRole("switch", { name: "Record in EET" });
  await fiscalize.click();
  await expect(at).toHaveCount(0);
  await fiscalize.click();
  await expect(at).toHaveValue("");
});

test("reports the balance at receipt when the invoice was issued without EET", async ({
  browser,
}) => {
  const contact = await createContact(account.request);
  const invoice = await createInvoice(account.request, {
    contact_id: contact.id,
    price: "1210",
    fiscalization: false,
  });
  const page = await pageFor(browser, account);
  await page.goto(`/invoices/${invoice.id}?dialog=payment`);
  const time = page.getByLabel(/Enter the payment or instruction time/);
  await page.locator("#amount").fill("100");
  await expect(time).toHaveCount(0);
  await page.locator("#amount").fill(invoice.total);
  await time.fill(new Date(Date.now() - 60000).toISOString());
  await page.getByRole("button", { name: /Paid today|Record payment/ }).click();
  await expect(page.getByRole("button", { name: "Recorded in EET", exact: true })).toBeVisible({
    timeout: 20_000,
  });
});
