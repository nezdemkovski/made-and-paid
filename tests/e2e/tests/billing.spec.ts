import { expect, test } from "../fixtures/test";

import {
  ACCOUNT_PASSWORD,
  createAccount,
  pageFor,
  signedIn,
  updateCompany,
} from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, inDays } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createInvoice, invoiceOf } from "../fixtures/invoices";

test.describe.configure({ mode: "serial" });

let account: Account;

test.beforeAll(async () => {
  account = await createAccount("Údaje", { street: "U Testa 1", city: "Praha", zip: "132 00" });
});

test("shows the billing details and edits them after the password", async ({ browser }) => {
  const page = await pageFor(browser, account);
  await page.goto("/settings/company");
  const details = page.getByRole("region", { name: "Billing details" });
  await expect(details.getByText("Údaje s.r.o.")).toBeVisible();
  await expect(page.getByText("Europe/Prague", { exact: true })).toBeVisible();
  await expect(details.getByText("Not a VAT payer")).toBeVisible();

  await page.getByRole("link", { name: "Edit billing details" }).click();
  await page.getByRole("textbox", { name: "Password" }).fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Confirm password" }).click();
  await page.getByLabel(/Company name or full name/).fill("Údaje nové s.r.o.");
  await expect(details.getByText("Údaje nové s.r.o.")).toBeVisible();
  await expect(page.locator("#local_currency")).toHaveJSProperty("readOnly", true);
  await expect(page.locator("#time_zone")).toHaveValue("Europe/Prague");
  await page.locator("#time_zone").selectOption("Europe/Vienna");
  await page.getByLabel("Phone").fill("111222333");
  await expect(details.getByText("111222333")).toBeVisible();
  await page.getByRole("button", { name: "Cancel", exact: true }).click();
  await page.getByRole("button", { name: "Stay" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await page.getByRole("button", { name: "Save" }).click();

  await expect(page).toHaveURL(/\/settings\/company$/);
  await expect(page.getByText("Europe/Vienna", { exact: true })).toBeVisible();
  expect((await app(page.context().request).props("/settings/company")).company.time_zone).toBe(
    "Europe/Vienna",
  );
  await expect(details.getByText("Údaje nové s.r.o.")).toBeVisible();
});

test("asks for the password before editing the billing details", async ({ browser }) => {
  const { request } = await signedIn(account.email, ACCOUNT_PASSWORD);
  const page = await pageFor(browser, { email: account.email, request });
  await page.goto("/settings/company?edit");
  await expect(page.getByRole("heading", { name: "Password confirmation" })).toBeVisible();
  await page.getByRole("textbox", { name: "Password" }).fill("not-the-password");
  await page.getByRole("button", { name: "Confirm password" }).click();
  await expect(page.getByText("The provided password was incorrect.")).toBeVisible();
  await expect(page.getByLabel("Password", { exact: true })).toBeFocused();
  await expect(page.getByLabel("Password", { exact: true })).toHaveValue("");
  await expect(page.getByRole("heading", { level: 1, name: "Billing details" })).toBeVisible();
  await page.getByRole("textbox", { name: "Password" }).fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Confirm password" }).click();
  await expect(page.getByLabel(/Company name or full name/)).toBeVisible();
  await expect(page.locator("#country")).toHaveJSProperty("readOnly", true);
  await expect(page.locator("#country")).toHaveValue("Czechia");
});

test("refuses billing changes without the password", async () => {
  const fresh = await createAccount("Bez hesla");
  const res = await app(fresh.request).send("PUT", "/settings/company", {
    name: "Cizí",
    full_name: null,
    street: null,
    city: null,
    zip: null,
    country: "CZ",
    registration_no: null,
    vat_no: null,
    vat_mode: "non_vat_payer",
    registration_note: null,
    email: null,
    phone: null,
    web: null,
  });
  expect(res.status).toBe(423);
  expect(res.body.code).toBe("PASSWORD_CONFIRMATION_REQUIRED");
});

test("writes the new details onto documents issued since a date", async ({ browser }) => {
  const subject = await createContact(account.request, { name: "Client", country: "CZ" });
  const invoice = await createInvoice(account.request, {
    contact_id: subject.id,
    price: "1000",
    name: "Práce",
  });
  await updateCompany(account.request, { name: "Propsaná s.r.o.", street: "Nová 2" });

  const page = await pageFor(browser, account);
  await page.goto("/settings/company");
  await page.setViewportSize({ width: 375, height: 740 });
  await expect(page.getByRole("heading", { name: "Propsaná s.r.o." })).toBeVisible();
  const preview = page.getByRole("button", { name: "Preview changes" });
  const since = page.getByLabel("Issued since");
  const apply = page.getByRole("button", { name: "Update 1 document" });
  await preview.click();
  await expect(apply).toBeInViewport();
  await since.fill("31.02.2026");
  await expect(apply).toHaveCount(0);
  await preview.click();
  await expect(page.getByText(/Enter a valid date/)).toBeVisible();
  await since.fill(inDays(1));
  await expect(apply).toHaveCount(0);
  await preview.click();
  await expect(
    page.getByText(/There are no documents to update from this date onwards/),
  ).toBeVisible();
  await since.fill(inDays(-1));
  await preview.click();
  await apply.click();
  const decision = page.getByRole("region", { name: "Update 1 document" });
  await expect(decision).toContainText("Propsaná s.r.o.");
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await page.keyboard.press("Escape");
  await expect(decision).toHaveCount(0);
  expect((await invoiceOf(account.request, invoice.id)).supplier).not.toMatchObject({
    name: "Propsaná s.r.o.",
  });
  await apply.click();
  await decision.getByRole("button", { name: "Update documents" }).click();

  await expect(page.getByText(/Billing details updated on 1 document/)).toBeVisible();
  const detail = await invoiceOf(account.request, invoice.id);
  expect(detail.supplier).toMatchObject({ name: "Propsaná s.r.o.", street: "Nová 2" });
});
