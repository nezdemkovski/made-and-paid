import { expect, test } from "../fixtures/test";
import type { Page } from "@playwright/test";

import {
  ACCOUNT_PASSWORD,
  createAccount,
  pageFor,
  renewLoginWithoutConfirmation,
  signedIn,
} from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { app, today } from "../fixtures/app";
import {
  addMovement,
  createBankAccount,
  ledgerAccounts,
  updateBankAccount,
} from "../fixtures/bank";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createInvoice } from "../fixtures/invoices";

test.describe.configure({ mode: "serial" });

let acc: Account;
let page: Page;
let main: { id: number };

const ledger = () => ledgerAccounts(acc.request);

test.beforeAll(async ({ browser }) => {
  acc = await createAccount("Bank and cash");
  main = await createBankAccount(
    acc.request,
    {
      name: "Hlavní účet",
      number: "2000145399/0800",
      currency: "CZK",
    },
    ACCOUNT_PASSWORD,
  );
  page = await pageFor(browser, acc);
});

test.afterAll(async () => {
  await page.context().close();
  await acc.request.dispose();
});

test("suggests Czech payment details and warns about a mistyped account", async () => {
  await page.goto("/settings/bank-accounts");
  await page.getByRole("button", { name: "Add bank account" }).click();
  const number = page.locator("#ba-number");
  await number.fill("2000145398/0800");
  const warning = page.getByText("Check the account number");
  await expect(warning).toBeVisible();
  await number.fill("19-2000145399/0800");
  await page.getByRole("button", { name: "Fill in IBAN and BIC" }).click();
  await expect(warning).toBeHidden();
  await expect(page.locator("#ba-iban")).toHaveValue("CZ6508000000192000145399");
  await expect(page.locator("#ba-swift")).toHaveValue("GIBACZPXXXX");
  await page.reload();
});

test("shows each bank account with its pairing and balance settings", async () => {
  await page.goto(`/bank/accounts/${main.id}`);
  await expect(page.getByRole("heading", { name: "Hlavní účet" })).toBeVisible();

  const card = page.getByRole("region", { name: /Bank account: Hlavní účet/ });
  await expect(card).toContainText("2000145399/0800");
  await expect(card.getByRole("link", { name: "Fill in" })).toHaveCount(2);
  await expect(card).toContainText("Default bank account on invoices");

  await card.getByRole("switch", { name: "Match outgoing payments" }).click();
  await expect(card.getByRole("switch", { name: "Match outgoing payments" })).toBeChecked();
  await card.getByRole("switch", { name: "Allow small payment differences" }).click();
  await expect(card.getByRole("switch", { name: "Allow small payment differences" })).toBeChecked();
  await card.getByRole("switch", { name: "Match payments from statements" }).click();
  await expect(
    card.getByRole("switch", { name: "Match payments from statements" }),
  ).not.toBeChecked();
  await card.getByRole("radio", { name: "Owner" }).click();
  await expect(card.getByRole("radio", { name: "Owner" })).toBeChecked();
  await expect(page.getByText("The account settings were saved.").first()).toBeVisible();

  const saved = (await ledger()).find((a) => a.id === main.id);
  expect(saved).toMatchObject({
    expense_pairing: true,
    payment_adjustment: true,
    pairing: false,
    balance_visibility: "owner",
  });
});

test("offers small payment differences only in the currency the company's country allows", async ({
  browser,
}) => {
  const other = await createAccount("Euro account");
  const euro = await createBankAccount(
    other.request,
    { name: "Účet v eurech", number: "2000145400/0800", currency: "EUR" },
    ACCOUNT_PASSWORD,
  );
  const view = await pageFor(browser, other);
  try {
    await view.goto(`/bank/accounts/${euro.id}`);
    const card = view.getByRole("region", { name: /Bank account: Účet v eurech/ });
    await expect(
      card.getByRole("switch", { name: "Match payments from statements" }),
    ).toBeVisible();
    await expect(card.getByRole("switch", { name: "Allow small payment differences" })).toHaveCount(
      0,
    );
  } finally {
    await view.context().close();
    await other.request.dispose();
  }
});

test("a fresh login can list banks but must confirm before editing", async ({ browser }) => {
  const login = await signedIn(acc.email, ACCOUNT_PASSWORD);
  const fresh = await pageFor(browser, { email: acc.email, request: login.request });
  try {
    await fresh.goto("/settings/bank-accounts");
    await expect(
      fresh.locator("main nav").getByRole("button", { name: /Hlavní účet/ }),
    ).toBeVisible();
    await expect(fresh.getByLabel("Account name")).not.toBeVisible();
    const password = fresh.getByRole("textbox", { name: "Password" });
    const confirm = fresh.getByRole("button", { name: "Confirm password" });
    await password.fill("incorrect");
    await confirm.click();
    await expect(password).toHaveValue("");
    await expect(fresh.getByLabel("Account name")).not.toBeVisible();
    await password.fill(ACCOUNT_PASSWORD);
    await confirm.click();
    await expect(fresh.getByLabel("Account name")).toHaveValue("Hlavní účet");
    const name = fresh.getByLabel("Account name");
    await name.fill("Rozpracovaný účet");
    await renewLoginWithoutConfirmation(fresh, acc);
    const save = fresh.getByRole("button", { name: "Save", exact: true });
    await save.click();
    const check = fresh.getByRole("region", { name: "Password confirmation" });
    await expect(check).toBeVisible();
    await check.getByRole("button", { name: "Cancel" }).click();
    await expect(name).toHaveValue("Rozpracovaný účet");
    await save.click();
    await check.getByLabel("Password", { exact: true }).fill(ACCOUNT_PASSWORD);
    await check.getByRole("button", { name: "Confirm password" }).click();
    await expect(name).toHaveValue("Rozpracovaný účet");
    await fresh
      .getByRole("region", { name: "Save your changes?" })
      .getByRole("button", { name: "Cancel" })
      .click();
    expect(
      (await app(login.request).props("/settings/bank-accounts")).bankAccounts.find(
        (a: { id: number }) => a.id === main.id,
      ).name,
    ).toBe("Hlavní účet");
  } finally {
    await fresh.context().close();
    await login.request.dispose();
  }
});

test("adds a bank account, makes it the default and fills in its IBAN", async () => {
  await page.goto("/settings/bank-accounts");
  await page.getByRole("button", { name: "Add bank account" }).click();
  await expect(page.getByRole("heading", { name: "New bank account" })).toBeVisible();
  await page.getByLabel("Account name").fill("Eurový účet");
  await page.getByLabel("Account number").fill("1234567890/0100");
  await page.getByLabel("Currency").selectOption("EUR");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The bank account was added.")).toBeVisible();

  const choice = page.locator("main nav").getByRole("button", { name: /Eurový účet/ });
  await expect(choice).toHaveAttribute("aria-pressed", "true");
  await page.getByRole("checkbox", { name: "Make default account" }).check();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The bank account was saved.")).toBeVisible();
  await expect(choice).toContainText("Default bank account on invoices");
  await page.getByLabel("IBAN").fill("CZ65 0800 0000 1920 0014 5398");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The iban is not a valid IBAN.")).toBeVisible();
  await page.getByLabel("IBAN").fill("CZ65 0800 0000 1920 0014 5399");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByLabel("IBAN")).toHaveValue("CZ6508000000192000145399");
  await expect(page.getByRole("button", { name: "Delete account" })).toHaveCount(0);
  await page.getByLabel("IBAN").fill("CZ65 0800 0000 1920 0014 5398");
  const mainChoice = page.locator("main nav").getByRole("button", { name: /Hlavní účet/ });
  await mainChoice.click();
  const question = page.getByRole("region", { name: "Save your changes?" });
  await question.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("The iban is not a valid IBAN.")).toBeVisible();
  await expect(choice).toHaveAttribute("aria-pressed", "true");
  await page.getByLabel("IBAN").fill("");
  await mainChoice.click();
  await question.getByRole("button", { name: "Save", exact: true }).click();
  await expect(mainChoice).toHaveAttribute("aria-pressed", "true");
  await choice.click();
  await expect(page.getByLabel("IBAN")).toHaveValue("");
});

test("deactivates and deletes an unused account, keeps the currency of a used one", async () => {
  await page.goto(`/bank/accounts/${main.id}`);
  await page.getByRole("button", { name: "Deactivate account" }).click();
  await expect(page.getByText("The account settings were saved.")).toBeVisible();
  await page.goto("/bank/accounts");
  await expect(page.getByRole("heading", { name: "Inactive bank accounts" })).toBeVisible();
  const { bankAccounts } = await app(acc.request).props("/invoices/create");
  expect((bankAccounts as { id: number }[]).map((a) => a.id)).not.toContain(main.id);

  await page.goto(`/bank/accounts/${main.id}`);
  await page.getByRole("button", { name: "Activate" }).click();
  await expect(page.getByText("The account settings were saved.")).toBeVisible();
  await page.goto("/bank/accounts");
  await expect(page.getByRole("heading", { name: "Inactive bank accounts" })).toHaveCount(0);

  await addMovement(acc.request, main.id, { paid_on: "2026-03-05", amount: "100" });
  await page.goto("/settings/bank-accounts");
  await page
    .locator("main nav")
    .getByRole("button", { name: /Hlavní účet/ })
    .click();
  await expect(page.getByLabel("Currency")).toBeDisabled();
  await expect(
    page.getByText("You can’t change the currency of an account with transactions."),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Delete account" })).toHaveCount(0);

  const spare = await createBankAccount(
    acc.request,
    {
      name: "Nepoužitý účet",
      currency: "CZK",
    },
    ACCOUNT_PASSWORD,
  );
  await page.goto("/settings/bank-accounts");
  await page
    .locator("main nav")
    .getByRole("button", { name: /Nepoužitý účet/ })
    .click();
  await page.getByRole("button", { name: "Delete account" }).click();
  const removal = page.getByRole("region", { name: "Delete this bank account?" });
  await expect(removal).toContainText("Nepoužitý účet");
  await expect(page.locator('[role="dialog"], [role="alertdialog"]')).toHaveCount(1);
  await page.keyboard.press("Escape");
  await expect(page.getByLabel("Account name")).toHaveValue("Nepoužitý účet");
  await page.getByRole("button", { name: "Delete account" }).click();
  await renewLoginWithoutConfirmation(page, acc);
  await removal.getByRole("button", { name: "Delete account" }).click();
  const check = page.getByRole("region", { name: "Password confirmation" });
  await expect(check).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(page.getByLabel("Account name")).toHaveValue("Nepoužitý účet");
  expect((await ledger()).some((a) => a.id === spare.id)).toBe(true);
  await page.getByRole("button", { name: "Delete account" }).click();
  await check.getByLabel("Password", { exact: true }).fill(ACCOUNT_PASSWORD);
  await check.getByRole("button", { name: "Confirm password" }).click();
  await removal.getByRole("button", { name: "Delete account" }).click();
  await expect(page.getByText("The bank account was deleted.")).toBeVisible();
  expect((await ledger()).some((a) => a.id === spare.id)).toBe(false);
});

test("preselects the account in the document currency only when asked to", async () => {
  const subject = await createContact(acc.request, { name: "Klient EUR" });
  const accounts = await ledger();
  const eur = accounts.find((a) => a.name === "Eurový účet")!;
  await updateBankAccount(acc.request, main.id, { is_default: true });
  const invoice = (currency: string) =>
    createInvoice(acc.request, {
      contact_id: subject.id,
      currency,
      exchange_rate: "25",
      issued_on: today(),
      lines: [line(100, "Práce", { unit_name: "ks" })],
    });
  expect((await invoice("EUR")).bank_account_id).toBe(main.id);

  await page.goto("/settings/documents");
  await page.getByRole("switch", { name: "Select an account by document currency" }).click();
  await page.getByRole("button", { name: "Save" }).first().click();
  await expect(page.getByText("The document defaults were saved.")).toBeVisible();
  expect((await invoice("EUR")).bank_account_id).toBe(eur.id);
});

test("manages cash registers on their own tab", async () => {
  await page.goto("/bank/accounts");
  await expect(page.getByRole("heading", { name: "Active cash registers" })).toBeVisible();
  const cashId = (await ledger()).find((a) => a.kind === "cash")!.id;
  await page.goto(`/bank/accounts/${cashId}`);
  await expect(page.getByRole("radio", { name: "Off" })).toBeChecked();

  await page.goto("/bank/accounts");
  await page.getByRole("button", { name: "Add cash register" }).click();
  await expect(page.getByRole("heading", { name: "New cash register" })).toBeVisible();
  await page.getByLabel("Cash register name").fill("Pokladna EUR");
  await page.getByLabel("Currency").selectOption("EUR");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The cash register was saved.")).toBeVisible();
  await page.goto("/bank/accounts");
  await expect(page.getByRole("region", { name: /Pokladna EUR \(EUR\)/ })).toBeVisible();

  await page.getByRole("link", { name: "Pokladna EUR" }).click();
  await page.getByRole("button", { name: "Delete cash register" }).click();
  await page.getByRole("button", { name: "Confirm" }).click();
  await expect(page.getByText("The cash register was deleted.")).toBeVisible();
  await expect(page.getByRole("region", { name: /Pokladna EUR/ })).toHaveCount(0);

  const cash = (await ledger()).find((a) => a.kind === "cash")!;
  await addMovement(acc.request, cash.id, { paid_on: "2026-03-05", amount: "50" });
  await page.goto(`/bank/accounts/${cash.id}`);
  await expect(page.getByLabel("Currency")).toBeDisabled();
  await expect(
    page.getByText("You can’t change the currency of a cash register with transactions."),
  ).toBeVisible();
  await expect(page.getByRole("button", { name: "Delete cash register" })).toHaveCount(0);
});
