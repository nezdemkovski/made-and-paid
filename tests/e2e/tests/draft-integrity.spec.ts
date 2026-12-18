import { expect, test } from "../fixtures/test";

import { createAccount } from "../fixtures/accounts";
import { app, unique, uniqueEmail } from "../fixtures/app";
import { createCashRegister, ledgerOf } from "../fixtures/bank";
import { createContact } from "../fixtures/contacts";
import { updateEmailSettings } from "../fixtures/emails";
import { createInvoice, invoiceOf } from "../fixtures/invoices";
import { settledMails } from "../fixtures/mail";

for (const stage of ["creation", "update", "committed update"] as const) {
  test(`recovers an interrupted autosave during ${stage} without duplicating the draft`, async ({
    page,
    request,
  }) => {
    const prefix = unique("Draft");
    const descriptions = async () => {
      const { drafts } = await app(request).props("/drafts/invoices");
      return [...drafts.manual, ...drafts.autosaved]
        .filter((d) => d.description?.startsWith(prefix))
        .map((d) => d.description);
    };
    await page.goto("/invoices/create");
    const description = page.getByRole("textbox", { name: "Description" });
    if (stage !== "creation") {
      await description.fill(prefix);
      await expect.poll(descriptions).toEqual([prefix]);
    }
    const method = stage === "creation" ? "POST" : "PUT";
    let interrupted = false;
    await page.route(/\/invoices(?:\/\d+)?$/, async (route) => {
      const req = route.request();
      if (
        interrupted ||
        req.method() !== method ||
        req.headers()["x-inertia-partial-data"] !== "autosave"
      )
        return route.continue();
      interrupted = true;
      if (stage !== "update") {
        const response = await route.fetch({ maxRedirects: 0 });
        expect([302, 303]).toContain(response.status());
      }
      await route.abort("connectionreset");
    });
    const lost = page.waitForEvent(
      "requestfailed",
      (req) => req.method() === method && req.headers()["x-inertia-partial-data"] === "autosave",
    );
    const changed = prefix + " A";
    await description.fill(changed);
    await lost;
    await expect(description).toHaveValue(changed);
    if (stage !== "update") expect(await descriptions()).toEqual([changed]);
    const retry = page.getByRole("button", { name: "Try again" });
    await expect(retry).toBeVisible({ timeout: 2500 });
    await retry.click();
    await expect(retry).toBeHidden();
    await expect.poll(descriptions, { timeout: 5000 }).toEqual([changed]);
    const latest = prefix + " B";
    await description.fill(latest);
    await expect.poll(descriptions).toEqual([latest]);
  });
}

test.describe("payment and cash amounts", () => {
  test("editing a payment amount preserves an explicit thank-you opt-out", async ({
    context,
    page,
  }) => {
    const account = await createAccount("Payments");
    try {
      await context.clearCookies();
      await context.addCookies((await account.request.storageState()).cookies);
      await updateEmailSettings(account.request, { thank_you_email: "automatic" });
      const email = uniqueEmail("platby");
      const buyer = await createContact(account.request, { email });
      const invoice = await createInvoice(account.request, { contact_id: buyer.id, price: "100" });
      await page.goto(`/invoices/${invoice.id}?dialog=payment`);
      const thanks = page.getByRole("switch", { name: "Send a thank-you email" });
      await expect(thanks).toBeChecked();
      await thanks.click();
      await expect(thanks).not.toBeChecked();
      const amount = page.getByLabel("Amount paid", { exact: true });
      await amount.fill("90");
      await amount.fill("100");
      const markPaid = page.getByRole("switch", { name: "Mark the invoice as paid" });
      const expectedPaid = await markPaid.isChecked();
      await page.getByRole("button", { name: "Paid today" }).click();
      await expect(page.getByText("The payment was recorded.")).toBeVisible();
      const saved = await invoiceOf(account.request, invoice.id);
      expect.soft(saved.status === "paid").toBe(expectedPaid);
      expect(await settledMails(email, () => true)).toEqual([]);
    } finally {
      await account.request.dispose();
    }
  });

  test("pasting a currency suffix cannot silently zero a cash register", async ({
    page,
    request,
  }) => {
    const cash = await createCashRegister(request, {
      name: unique("Pokladna"),
      currency: "CZK",
      initial_balance: "125",
    });
    const path = `/bank/accounts/${cash.id}`;
    await page.goto(path);
    const balance = page.getByLabel("Opening balance");
    await balance.fill("250 Kč");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    const saved = page.getByText("The account settings were saved.");
    await expect(
      saved.or(page.locator('#cash-initial:invalid, #cash-initial[aria-invalid="true"]')),
    ).toBeVisible();
    expect((await ledgerOf(request, cash.id)).account.balance).toBe(
      (await saved.isVisible()) ? "250.00" : "125.00",
    );
  });
});
