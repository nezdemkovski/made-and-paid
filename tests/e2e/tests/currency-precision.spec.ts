import { expect, test } from "../fixtures/test";
import { createAccount, pageFor } from "../fixtures/accounts";
import { ledgerAccounts, ledgerOf } from "../fixtures/bank";
import { createContact } from "../fixtures/contacts";
import { createStockItem } from "../fixtures/inventory";
import { createInvoice, invoiceOf } from "../fixtures/invoices";

test("the invoice, cash receipt and two payments preserve all three dinar decimals", async ({
  browser,
}) => {
  const company = await createAccount("Dinar", { country: "KW" });
  const page = await pageFor(browser, company);
  try {
    const customer = await createContact(company.request, { country: "KW", identities: [] });
    const [cash] = await ledgerAccounts(company.request);
    expect(cash?.currency).toBe("KWD");
    const inv = await createInvoice(company.request, {
      contact_id: customer.id,
      payment_method: "bank",
      price: "0.307",
    });
    const path = `/invoices/${inv.id}`;
    await page.goto(`/public/invoices/${inv.token}`);
    await expect(page.getByText("0.307", { exact: true })).toBeVisible();
    await expect(page.frameLocator("iframe").locator("body")).toContainText(/KWD\s*0\.307/);
    await page.goto(path);
    await expect(page.getByText(/KWD\s*0\.307/).first()).toBeVisible();
    await expect(page.getByRole("button", { name: "Cash receipt" })).toHaveCount(0);

    for (const [remaining, payment] of [
      ["0.307", "0.107"],
      ["0.200", "0.200"],
    ] as const) {
      await page.goto(path + "?dialog=payment");
      const dialog = page.getByRole("dialog");
      const amount = dialog.locator("#amount");
      await expect(amount).toHaveValue(remaining);
      await amount.fill(payment);
      await dialog.locator("#bank").selectOption(String(cash!.id));
      await dialog.getByRole("button", { name: /Paid today|Record payment/ }).click();
      await expect(page).toHaveURL(path);
    }
    await page.getByRole("button", { name: /Cash receipt.*KWD\s*0\.107/ }).click();
    const receipt = page.getByRole("dialog");
    await expect(receipt.getByText(/KWD\s*0\.107/).first()).toBeVisible();
    await expect(receipt.getByText(/Zero KWD and 107\/1000/).first()).toBeVisible();
    expect(await invoiceOf(company.request, inv.id)).toMatchObject({
      status: "paid",
      paid_amount: "0.307",
    });
    const ledger = await ledgerOf(company.request, cash!.id);
    expect(ledger.account.balance).toBe("0.307");
    expect(ledger.movements.map((m) => m.amount).toSorted()).toEqual(["0.107", "0.200"]);
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("yen totals have no decimal places on the invoice and delivery note", async ({ browser }) => {
  const company = await createAccount("Yen", { country: "JP" });
  const page = await pageFor(browser, company);
  try {
    const customer = await createContact(company.request, { country: "JP", identities: [] });
    const inv = await createInvoice(company.request, { contact_id: customer.id, price: "123" });
    await page.goto(`/invoices/${inv.id}`);
    await expect(page.getByText(/(JP)?¥\s*123/).first()).toBeVisible();
    await page.getByRole("button", { name: "Delivery note" }).click();
    await expect(page.getByRole("dialog").locator("strong")).toHaveText(/^(JP)?¥123$/);
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

for (const [country, purchase, retail, unit, value] of [
  ["KW", "0.107", "0.307", /KWD\s*0\.307/, /KWD\s*0\.461/],
  ["JP", "101", "125.25", /(JP)?¥\s*125\.25/, /(JP)?¥\s*188/],
] as const) {
  test(`stock in ${country} keeps the unit price and rounds the total once`, async ({
    browser,
  }) => {
    const company = await createAccount("Stock", { country });
    const page = await pageFor(browser, company);
    try {
      const item = await createStockItem(company.request, {
        quantity: "1.5",
        purchase_price: purchase,
        retail_price: retail,
      });
      for (const path of ["/inventory-items", `/inventory-items/${item.id}`]) {
        await page.goto(path);
        await expect(page.getByText(unit).first()).toBeVisible();
        await expect(page.getByText(value).first()).toBeVisible();
      }
    } finally {
      await page.context().close();
      await company.request.dispose();
    }
  });
}
