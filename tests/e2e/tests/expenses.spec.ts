import { expect, test } from "../fixtures/test";

import { app, inDays, unique } from "../fixtures/app";
import { createBankAccount, ledgerAccounts } from "../fixtures/bank";
import { ACCOUNT_PASSWORD, createAccount, pageFor } from "../fixtures/accounts";
import { createContact } from "../fixtures/contacts";
import {
  cases,
  expectDocument,
  expectedOf,
  nonPayerBooks,
  recordExpense,
  vatPayerBooks,
} from "../fixtures/document-cases";
import type { Books, Doc } from "../fixtures/document-cases";
import { createExpense, expenseOf, payExpense, recordExpensePayment } from "../fixtures/expenses";

const vs = () => String(Date.now()).slice(-9) + String(Math.floor(Math.random() * 10));

test.describe("expenses", () => {
  test("shows a whole SEPA creditor reference", async ({ page }) => {
    await page.setViewportSize({ width: 1400, height: 900 });
    await page.goto("/expenses/create");
    const reference = page.locator("#payment_reference");
    await reference.fill("RF18MUSTERSTADT2024INV007");
    expect(await reference.evaluate((el) => el.scrollWidth <= el.clientWidth)).toBe(true);
  });

  test("quotes a partial expense payment and preserves an edited bank amount", async ({
    browser,
  }) => {
    const account = await createAccount("Expense payment");
    const { request } = account;
    const page = await pageFor(browser, account);
    try {
      const bank = await createBankAccount(
        request,
        { name: "CZK", currency: "CZK", number: "2000145399/0800" },
        ACCOUNT_PASSWORD,
      );
      await app(request).expectOk("POST", "/settings/exchange-rates", {
        currency: "EUR",
        rate: "24.51",
      });
      const expense = await createExpense(request, {
        currency: "EUR",
        exchange_rate: "24",
        price: "100",
        due_on: inDays(3),
      });
      await page.goto(`/expenses/${expense.id}`);
      await page.getByRole("button", { name: "Record payment" }).click();
      await expect(page.locator("#bank")).toHaveValue(String(bank.id));
      const local = page.locator("#accountAmount");
      await expect(local).toHaveValue("2451.00");
      const amount = page.locator("#amount");
      await amount.fill("40");
      await expect(local).toHaveValue("980.40");
      const pending = page.waitForRequest((req) => req.url().includes("payment_amount=30"));
      await page.route("**/expenses/*?payment_amount=30&*", async (route) => {
        await local.fill("1001");
        await route.continue();
      });
      await amount.fill("30");
      const response = await (await pending).response();
      await response?.finished();
      await expect(local).toHaveValue("1001");
      await amount.fill("20");
      await expect(local).toHaveValue("1001");
      await local.clear();
      await expect(local).toHaveValue("490.20");
      await page.getByRole("button", { name: "Paid on the due date" }).click();
      await expect(page.getByRole("button", { name: "Record payment" })).toBeVisible();
      expect((await expenseOf(request, expense.id)).payments[0]).toMatchObject({
        paid_on: inDays(3),
        local_amount: "490.20",
        bank_account_id: bank.id,
      });
    } finally {
      await page.context().close();
      await request.dispose();
    }
  });

  test("waits for the current expense amount before replacing lines with one total", async ({
    page,
  }) => {
    await page.goto("/expenses/create");
    const price = page.getByRole("textbox", { name: "Unit price" });
    await price.fill("123");
    await expect(page.getByText("CZK 123.00").first()).toBeVisible();
    const mode = page.getByRole("button", { name: "Total only" });
    await page.route("**/expenses/create*", (route) =>
      route.request().headers()["x-inertia-partial-data"] === "preview"
        ? route.fulfill({ status: 413 })
        : route.continue(),
    );
    await price.fill("456");
    await expect(page.getByText("Could not update totals.")).toBeVisible();
    await expect(mode).toBeDisabled();
    await page.unroute("**/expenses/create*");
    const retried = page.waitForResponse(
      (response) => response.request().headers()["x-inertia-partial-data"] === "preview",
    );
    await page.getByRole("button", { name: "Try again" }).click();
    const response = await retried;
    expect(response.request().postDataJSON().lines[0].unit_price).toBe("456");
    const { total } = (await response.json()).props.preview;
    await mode.click();
    await expect(page.getByRole("textbox", { name: "Total" })).toHaveValue(total);
  });

  test("creates a receipt with only its total and a custom payment method", async ({ page }) => {
    const original = unique("UCT").replace(/\W+/g, "-");
    await page.goto("/expenses/create");

    await page.getByRole("button", { name: "Receipt" }).click();
    await page.getByLabel("Original document number").fill(original);
    await page.getByLabel("Received", { exact: true }).fill("2026-11-03");
    await page.getByRole("button", { name: "Total only" }).click();
    await page.getByRole("textbox", { name: "Total" }).fill("1234.50");
    await page.getByRole("button", { name: "More options" }).click();
    await page
      .getByRole("group", { name: "Payment method" })
      .getByRole("button", { name: "Other", exact: true })
      .click();
    await page.getByLabel("Other payment method").fill("Stravenky");
    await page.getByLabel("Income tax expense (CZK)").fill("600,01");
    await page.getByRole("button", { name: "Add expense" }).click();

    await expect(page).toHaveURL(/\/expenses\/\d+$/);
    await expect(page.getByText(`Original document number ${original}`)).toBeVisible();
    await expect(page.getByText("Receipt")).toBeVisible();
    await expect(page.getByText("Stravenky")).toBeVisible();
    await expect(page.getByText("Income tax expense (CZK) · CZK 600.01")).toBeVisible();
    await expect(page.getByText("3 Nov 2026")).toBeVisible();
    await expect(page.getByText("CZK 1,234.50").first()).toBeVisible();
  });

  test("records a payment and cancels it again", async ({ page, request }) => {
    const subject = await createContact(request, { name: unique("Supplier") });
    const expense = await createExpense(request, { contact_id: subject.id, price: 1210 });
    await page.goto(`/expenses/${expense.id}`);

    await page.getByRole("button", { name: "Record payment" }).click();
    await expect(page.getByText(`Record a payment for expense ${expense.number}`)).toBeVisible();
    await page.getByRole("button", { name: "Paid today" }).click();

    await expect(page.getByRole("heading", { name: "The payment was recorded." })).toBeVisible();
    await expect(page.getByText("Payments sent")).toBeVisible();
    await expect(page.getByText("Total paid")).toBeVisible();

    await page.getByRole("button", { name: "Mark as unpaid" }).click();
    await page.getByRole("button", { name: "Yes" }).click();
    await expect(page.getByText("Payments sent")).toHaveCount(0);
    await expect(page.getByRole("button", { name: "Record payment" })).toBeVisible();
  });

  test("unticks mark as paid for a partial amount and keeps the expense unpaid", async ({
    page,
    request,
  }) => {
    const expense = await createExpense(request, { price: 242 });
    await page.goto(`/expenses/${expense.id}`);

    await page.getByRole("button", { name: "Record payment" }).click();
    const markPaid = page.getByRole("switch", { name: "Mark the expense as paid" });
    await expect(markPaid).toBeChecked();
    await page.getByLabel("Amount paid").fill("100");
    await expect(markPaid).not.toBeChecked();
    await page.getByRole("button", { name: "Paid today" }).click();

    await expect(page.getByText("Payments sent")).toBeVisible();
    await expect(page.getByRole("button", { name: "Record payment" })).toBeVisible();
    expect((await expenseOf(request, expense.id)).status).toBe("open");
  });

  test("keeps an expense unpaid after a partial payment", async ({ request }) => {
    const expense = await createExpense(request, { price: 1000 });
    const paid = await recordExpensePayment(request, expense.id, {
      amount: "400",
      mark_as_paid: false,
    });
    expect(paid.status).toBe("open");
    expect(paid.paid_amount).toBe("400.00");

    const full = await recordExpensePayment(request, expense.id, { amount: "600" });
    expect(full.status).toBe("paid");
  });

  test("duplicates an expense with the next number and its tags", async ({ page, request }) => {
    const subject = await createContact(request, { name: unique("Supplier") });
    const tag = unique("Tag");
    const expense = await createExpense(request, {
      contact_id: subject.id,
      price: 777,
      original_number: unique("FA"),
      tags: [tag],
    });
    await page.goto(`/expenses/${expense.id}`);

    await page.getByRole("button", { name: "More" }).click();
    await page.getByRole("menuitem", { name: "Duplicate expense" }).click();

    await expect(page.getByText(`Duplicate expense ${expense.number}`)).toBeVisible();
    await page.getByRole("button", { name: "Add expense" }).click();
    await expect(page).toHaveURL(/\/expenses\/\d+$/);
    await expect(page).not.toHaveURL(new RegExp(`/expenses/${expense.id}$`));
    await expect(page.getByRole("heading", { name: subject.name })).toBeVisible();
    await expect(page.getByText("CZK 777.00").first()).toBeVisible();
    await expect(page.getByRole("link", { name: tag })).toBeVisible();
  });

  test("searches only suppliers for the expense", async ({ page, request }) => {
    const tag = unique("Hledaný");
    const supplier = await createContact(request, { name: `${tag} dodavatel`, type: "supplier" });
    await createContact(request, { name: `${tag} odběratel`, type: "customer" });
    await page.goto("/expenses/create");

    await page.getByRole("combobox", { name: "Supplier" }).fill(tag);
    await expect(page.getByRole("option", { name: new RegExp(supplier.name) })).toBeVisible();
    await expect(page.getByRole("option", { name: new RegExp(`${tag} odběratel`) })).toHaveCount(0);
    await page.getByRole("option", { name: new RegExp(supplier.name) }).click();
    await expect(page.getByRole("combobox", { name: "Supplier" })).toHaveValue(supplier.name);
    await expect(page.getByRole("link", { name: "New supplier" })).toHaveAttribute(
      "href",
      "/contacts/create?type=supplier",
    );
  });

  test("adds an expense and starts the next one", async ({ page }) => {
    await page.goto("/expenses/create");
    await page.getByRole("textbox", { name: "Unit price" }).fill("99");
    await page.getByRole("button", { name: "More actions" }).click();
    await page.getByRole("menuitem", { name: "And add another…" }).click();

    await expect(page.getByText("The expense was created.")).toBeVisible();
    await expect(page).toHaveURL(/\/expenses\/create$/);
    await expect(page.getByRole("textbox", { name: "Unit price" })).toHaveValue("");
  });

  test("keeps unpaid totals scoped to the supplier as payments arrive", async ({
    page,
    request,
  }) => {
    const supplier = await createContact(request, { name: unique("Supplier") });
    const first = await createExpense(request, { contact_id: supplier.id, price: 321 });
    await createExpense(request, { price: 999 });
    const subscribed = page.waitForEvent("websocket").then((socket) =>
      socket.waitForEvent("framereceived", ({ payload }) => {
        const frame = payload.toString();
        return frame.includes("subscription_succeeded") && frame.includes("private-accounts.");
      }),
    );
    await page.goto(`/expenses?filter=unpaid&contact_id=${supplier.id}`);
    await subscribed;
    const total = page.getByRole("region", { name: "Expense view" }).locator("strong");
    await expect(total).toContainText("321");
    await createExpense(request, { contact_id: supplier.id, price: 123 });
    await expect(total).toContainText("444");
    await payExpense(request, first.id);
    await expect(total).toContainText("123");
    await expect(page.getByRole("link", { name: /^Expense / })).toHaveCount(1);
  });

  test("finds an expense by its variable symbol and sorts by number", async ({ page, request }) => {
    const symbol = vs();
    const expense = await createExpense(request, { payment_reference: symbol });
    await page.goto("/expenses");

    await page.getByPlaceholder("Search expenses…").fill(symbol);
    await expect(page.getByRole("link", { name: `Expense ${expense.number}` })).toBeVisible();
    await expect(page.getByRole("link", { name: /^Expense / })).toHaveCount(1);

    await page.getByRole("button", { name: "Number", exact: true }).click();
    await expect(page).toHaveURL(/sort=number/);
    await page.getByRole("button", { name: /^Number/ }).click();
    await expect(page).toHaveURL(/sort=number&order=asc|order=asc.*sort=number/);
    await expect(page.getByRole("button", { name: /^Number/ })).toContainText("Number");
  });

  test("the expense view menu lists all six choices and switches to overdue expenses", async ({
    page,
    request,
  }) => {
    await createExpense(request);
    await page.goto("/expenses");
    const switcher = page.getByRole("button", { name: /^Expense view/ });
    await switcher.click();
    const menu = page.getByRole("menu");
    await expect(menu.getByRole("menuitem")).toHaveCount(6);
    for (const title of ["All", "Unpaid", "Overdue", "Unlocked"]) {
      await expect(menu.getByRole("menuitem", { name: new RegExp(`^${title}`) })).toBeVisible();
    }
    await expect(
      menu.getByRole("menuitem", {
        name: /^(January|February|March|April|May|June|July|August|September|October|November|December) /,
      }),
    ).toHaveCount(2);
    await menu.getByRole("menuitem", { name: /^Overdue/ }).click();
    await expect(page).toHaveURL(/filter=overdue/);
    await expect(switcher).toContainText("Overdue");
  });

  test("shows who entered it, a private note and the printouts", async ({ page, request }) => {
    const subject = await createContact(request, { name: unique("Supplier") });
    const expense = await createExpense(request, { contact_id: subject.id, price: 500 });
    await page.goto(`/expenses/${expense.id}`);

    await expect(page.getByText("Entered by")).toBeVisible();
    await page.getByRole("link", { name: "Edit" }).click();
    await page.getByRole("textbox", { name: "Private note" }).fill("Zaplatit z osobního účtu");
    await page.getByRole("button", { name: "Save expense" }).click();
    await expect(page).toHaveURL(new RegExp(`/expenses/${expense.id}$`));
    await expect(page.getByText("Zaplatit z osobního účtu")).toBeVisible();

    const voucher = page.getByRole("button", { name: "Cash disbursement voucher" });
    await expect(voucher).toHaveCount(0);
    const cash = (await ledgerAccounts(request)).find((account) => account.kind === "cash")!;
    await recordExpensePayment(request, expense.id, { amount: "250", bank_account_id: cash.id });
    await page.reload();
    await voucher.click();
    await expect(page.getByText(expense.number).first()).toBeVisible();
    await page.getByRole("button", { name: "Close preview" }).click();
    const isdoc = await request.get(
      (await page.getByRole("link", { name: "ISDOC" }).getAttribute("href"))!,
      { headers: { origin: new URL(page.url()).origin } },
    );
    expect(isdoc.ok()).toBe(true);
    const xml = await isdoc.text();
    expect(xml).toContain("<Invoice");
    expect(xml).toContain(subject.name);

    await page.getByRole("button", { name: "Lock" }).click();
    await expect(page.getByRole("link", { name: "Edit" })).toHaveCount(0);
    await page.getByRole("button", { name: "More" }).click();
    await expect(page.getByRole("menuitem", { name: "Duplicate expense" })).toBeVisible();
    await expect(page.getByRole("menuitem", { name: "Delete expense" })).toHaveCount(0);
  });

  test("browses expenses month by month", async ({ page, request }) => {
    const expense = await createExpense(request, { issued_on: "2026-03-15" });
    const other = await createExpense(request, { issued_on: "2026-04-02" });
    await page.goto("/expenses?month=2026-03");

    const nav = page.getByRole("navigation", { name: "Expenses by month" });
    await expect(nav.getByRole("link", { name: "March 2026" })).toBeVisible();
    await expect(page.getByRole("link", { name: `Expense ${expense.number}` })).toBeVisible();
    await expect(page.getByRole("link", { name: `Expense ${other.number}` })).toHaveCount(0);

    await nav.getByRole("link", { name: "April" }).click();
    await expect(page).toHaveURL(/month=2026-04/);
    await expect(page.getByRole("link", { name: `Expense ${other.number}` })).toBeVisible();
    await nav.getByRole("link", { name: "March", exact: true }).click();
    await expect(page.getByRole("link", { name: `Expense ${expense.number}` })).toBeVisible();
  });

  test("hints the previous number and a repeated original number", async ({ page, request }) => {
    const original = unique("FA").replace(/\W+/g, "-");
    const first = await createExpense(request, { original_number: original });
    await page.goto("/expenses/create");

    await expect(page.getByText(/^Previous: /)).toBeVisible();
    await page.getByLabel("Original document number").fill(original);
    await expect(
      page.getByText(`Expense ${first.number} has the same original document number.`),
    ).toBeVisible();
    await page.getByLabel("Original document number").fill(`${original}-2`);
    await expect(page.getByText(/has the same original document number/)).toHaveCount(0);
  });
});

for (const [payer, openBooks, list, localTotal] of [
  ["a non-VAT payer", nonPayerBooks, cases.expenses, false],
  ["a VAT payer", vatPayerBooks, cases.vatPayer.expenses, true],
] as const) {
  test.describe(`totals of ${payer}'s expenses`, () => {
    test.describe.configure({ mode: "default" });

    let books: Books;
    const expenses: Record<string, Doc> = {};

    test.beforeAll(async () => {
      test.setTimeout(120_000);
      books = await openBooks();
      for (const c of list) expenses[c.key] = await recordExpense(books, c);
    });

    test.afterAll(async () => {
      await books?.request.dispose();
    });

    if (list.some((item) => item.key === "exp-eur-partial")) {
      test("shows the outstanding euro and crown balances together", async ({ browser }) => {
        const page = await pageFor(browser, books);
        const expense = expenses["exp-eur-partial"]!;
        const balance = /€46\.07 left to pay\s*\(CZK\s1,153\.23\)/;
        try {
          await page.goto(`/expenses?q=${expense.number}`);
          await expect(page.getByText(balance)).toBeVisible();
          await page.goto(`/expenses/${expense.id}`);
          await expect(page.getByText(balance)).toBeVisible();
        } finally {
          await page.context().close();
        }
      });
    }

    for (const c of list) {
      test(c.title, () => {
        const expected = expectedOf(c);
        expectDocument(
          expenses[c.key]!,
          localTotal ? expected : { ...expected, totalLocal: undefined },
        );
      });
    }
  });
}
