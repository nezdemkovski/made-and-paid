import { expect, test } from "../fixtures/test";

import { createAccount, pageFor, updateCompany } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";

test.describe.configure({ mode: "serial" });

let owner: Account;

test.beforeAll(async () => {
  owner = await createAccount("Živnost", { name: "Jan Živnostník" });
});

test("adds a second account and works in it", async ({ browser }) => {
  const page = await pageFor(browser, owner);
  const company = unique("Druhá firma s.r.o.");
  await createContact(owner.request, { name: "Klient první firmy", country: "CZ" });

  await page.goto("/dashboard");
  await page.getByRole("button", { name: /Jan Živnostník/ }).click();
  await page.getByRole("menuitem", { name: "Add a new account" }).click();
  await expect(page).toHaveURL(/\/accounts\?add=1$/);
  await expect(page.getByRole("region", { name: "Add another account" })).toBeVisible();
  await page.getByLabel(/Company name/).fill(company);
  await expect(page.locator("#account-country")).toHaveValue("");
  await expect(page.getByText(/You can’t change the country later/)).toBeVisible();
  await page.locator("#account-country").selectOption("CZ");
  await page.getByRole("button", { name: "Create account" }).click();

  await expect(page).toHaveURL(/\/dashboard$/);
  const me = await app(page.context().request).page("/dashboard");
  expect(me.props.account.name).toBe(company);
  await page.goto("/contacts");
  await expect(page.getByText("Klient první firmy")).toHaveCount(0);
});

test("switches between the accounts in the menu under the account name", async ({ browser }) => {
  const page = await pageFor(browser, owner);
  await page.goto("/contacts");
  await expect(page.getByText("Klient první firmy")).toBeVisible();

  await page.getByRole("button", { name: /Jan Živnostník/ }).click();
  await expect(page.getByText("You are in")).toBeVisible();
  await page.getByRole("menuitem", { name: /Druhá firma s\.r\.o\./ }).click();

  await expect(page.getByRole("button", { name: /Druhá firma s\.r\.o\./ })).toBeVisible();
  await page.goto("/contacts");
  await expect(page.getByText("Klient první firmy")).toHaveCount(0);
});

test("keeps an open contact form in its company when another tab switches accounts", async ({
  browser,
}) => {
  const page = await pageFor(browser, owner);
  const other = await page.context().newPage();
  const name = unique("Klient původní firmy");
  await page.goto("/contacts/create");
  const field = page.getByLabel(/Company name or full name/);
  await field.fill(name);
  await other.goto("/contacts");
  await other.getByRole("button", { name: /Jan Živnostník/ }).click();
  await other.getByRole("menuitem", { name: /Druhá firma s\.r\.o\./ }).click();
  await expect(other.getByRole("button", { name: /Druhá firma s\.r\.o\./ })).toBeVisible();

  const save = page.getByRole("button", { name: "Create contact" });
  const submission = page.waitForResponse(
    (response) => response.url().endsWith("/contacts") && response.request().method() === "POST",
  );
  await save.click();
  expect((await submission).status()).toBe(409);
  await expect(page.getByText(/You switched accounts in another tab/)).toBeVisible();
  await expect(field).toHaveValue(name);
  await other.reload();
  await expect(other.getByText(name)).toHaveCount(0);
  await other.getByRole("button", { name: /Druhá firma s\.r\.o\./ }).click();
  await other.getByRole("menuitem", { name: /Jan Živnostník/ }).click();
  await expect(other.getByRole("button", { name: /Jan Živnostník/ })).toBeVisible();
  await save.click();
  await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
});

test("refuses a second account with the same IČO", async () => {
  await updateCompany(owner.request, { identities: [{ type: "cz-ico", code: "12345679" }] });
  const res = await app(owner.request).send("POST", "/settings/accounts", {
    name: "Kopie",
    country: "CZ",
    identities: [{ type: "cz-ico", code: "12345679" }],
    vat_mode: "non_vat_payer",
  });
  expect(res.status).toBe(409);
});

test("switches the country features with the active company", async ({ browser }) => {
  const account = await createAccount("Praha", { name: "Prague Studio" });
  const page = await pageFor(browser, account);
  try {
    await page.goto("/settings/accounts?add=1");
    await page.getByLabel(/Company name/).fill("Berlin Studio");
    const country = page.locator("#account-country");
    const identified = page.getByText("Identified person", { exact: true });
    await expect(identified).toHaveCount(0);
    await country.selectOption("CZ");
    await expect(page.locator("#time_zone")).toHaveValue("Europe/Prague");
    await expect(page.locator("#local_currency")).toHaveValue("CZK");
    const identity = page.locator('input[id^="account-identities-"]').first();
    await expect(identity).toHaveAttribute("inputmode", "numeric");
    const nonPayer = page.getByText("Not a VAT payer", { exact: true });
    const smallBusiness = page.getByText("Small business (Kleinunternehmer)", { exact: true });
    await expect(nonPayer).toBeVisible();
    await expect(smallBusiness).toHaveCount(0);
    await identified.click();
    await expect(page.locator("#account-vat_no")).toBeVisible();
    await country.selectOption("DE");
    await expect(page.locator("#local_currency")).toHaveValue("EUR");
    await expect(page.locator("#time_zone")).toHaveValue("Europe/Berlin");
    await expect(identity).toHaveAttribute("inputmode", "text");
    await expect(smallBusiness).toBeVisible();
    await expect(nonPayer).toHaveCount(0);
    await page.locator("#time_zone").selectOption("Europe/London");
    await expect(identified).toHaveCount(0);
    await expect(page.locator("#account-vat_no")).toBeVisible();
    await expect(page.locator("#account-vat_no")).toHaveValue("");
    await page.getByRole("button", { name: "Create account" }).click();
    await expect(page).toHaveURL(/\/dashboard$/);
    const client = app(page.context().request);
    expect((await client.props("/dashboard")).account).toMatchObject({
      country: "DE",
      local_currency: "EUR",
      time_zone: "Europe/London",
      capabilities: { fiscalization: "none", vatFilings: false },
    });
    await page.getByRole("button", { name: /Berlin Studio/ }).click();
    await page.getByRole("menuitem", { name: /Prague Studio/ }).click();
    await expect(page.getByRole("button", { name: /Prague Studio/ })).toBeVisible();
    expect((await client.props("/dashboard")).account).toMatchObject({
      country: "CZ",
      local_currency: "CZK",
      time_zone: "Europe/Prague",
      capabilities: { fiscalization: "eet", vatFilings: true },
    });
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});
