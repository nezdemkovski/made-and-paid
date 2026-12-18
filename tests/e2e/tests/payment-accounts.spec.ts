import { expect, test } from "../fixtures/test";

import { unique } from "../fixtures/app";
import { createBankAccount, createCashRegister, ledgerOf } from "../fixtures/bank";
import { createContact } from "../fixtures/contacts";
import { createInvoice } from "../fixtures/invoices";

test.describe("payment accounts", () => {
  test("offers only the accounts in the invoice's currency", async ({ page, request }) => {
    const eur = await createCashRegister(request, { name: unique("Kasa EUR"), currency: "EUR" });
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id });
    await page.goto(`/invoices/${invoice.id}?dialog=payment`);

    const account = page.getByLabel("Bank account");
    await expect(account.getByRole("option", { name: "Pokladna (CZK)" })).toBeAttached();
    await expect(account.getByRole("option", { name: `${eur.name} (EUR)` })).toHaveCount(0);
    await expect(page.getByLabel(/Amount received/)).toHaveCount(0);
  });

  test("books a euro invoice paid to its crown account with the amount received", async ({
    page,
    request,
  }) => {
    const czk = await createBankAccount(request, {
      name: unique("Účet CZK"),
      currency: "CZK",
      number: "2000145399/0800",
    });
    const subject = await createContact(request);
    const invoice = await createInvoice(request, {
      contact_id: subject.id,
      currency: "EUR",
      exchange_rate: "25",
      bank_account_id: czk.id,
      price: 100,
    });
    await page.goto(`/invoices?q=${encodeURIComponent(subject.name)}`);
    await page.getByRole("button", { name: `More actions for ${invoice.number}` }).click();
    await page.getByRole("menuitem", { name: "Record payment…" }).click();
    await expect(page.getByLabel("Amount received in CZK")).toBeVisible();
    await page.getByRole("button", { name: "Cancel" }).click();
    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("menuitem", { name: "Paid today" }).click();

    await expect(page.getByLabel("Bank account")).toHaveValue(String(czk.id));
    await expect(
      page.getByLabel("Bank account").getByRole("option", { name: "Pokladna (CZK)" }),
    ).toHaveCount(0);
    await page.getByLabel("Amount received in CZK").fill("2503.50");
    await page.getByRole("button", { name: "Paid today" }).click();
    await expect(page.getByText("The payment was recorded.").first()).toBeVisible();

    const { movements } = await ledgerOf(request, czk.id);
    expect(movements.map((m) => m.amount)).toContain("2503.50");
  });
});
