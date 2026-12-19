import { expect, test } from "../fixtures/test";

import { app, today, unique } from "../fixtures/app";
import { createAccount, pageFor } from "../fixtures/accounts";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createExpense } from "../fixtures/expenses";
import { createExpenseGenerator, expenseGenerators } from "../fixtures/generators";
import { webUrl } from "../scripts/stack";

const nextMonth = (d: string) => {
  const [y, m, day] = d.split("-").map(Number);
  const date = new Date(Date.UTC(y!, m!, 1));
  const last = new Date(Date.UTC(y!, m! + 1, 0)).getUTCDate();
  date.setUTCDate(Math.min(day!, last));
  return date.toISOString().slice(0, 10);
};

const enDate = (d: string) =>
  new Intl.DateTimeFormat("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
    timeZone: "UTC",
  }).format(new Date(`${d}T00:00:00Z`));

test.describe("recurring expenses", () => {
  test("edits a partial VAT deduction and switches to a supply code", async ({ browser }) => {
    const account = await createAccount("Recurring VAT", {
      name: "Recurring VAT s.r.o.",
      country: "CZ",
      identities: [{ type: "cz-ico", code: "87654326" }],
      vat_no: "CZ87654326",
      vat_mode: "vat_payer",
    });
    const page = await pageFor(browser, account);
    try {
      const supplier = await createContact(account.request, { type: "supplier" });
      const g = await createExpenseGenerator(account.request, {
        name: unique("Rent"),
        contact_id: supplier.id,
        start_on: nextMonth(today()),
        lines: [line(10000, "Rent", { vat_rate: "21" })],
      });
      const path = `/expense-generators/${g.id}`;
      await page.goto(`${path}/edit`);
      await page.getByRole("button", { name: "More options" }).click();
      const deduction = page.getByLabel("VAT deduction (%)");
      const code = page.getByLabel("Supply code");
      const save = page.getByRole("button", { name: "Save recurring expense" });
      await deduction.fill("60");
      await save.click();
      await expect(page).toHaveURL(path);
      await expect(page.getByText("VAT deduction 60%")).toBeVisible();
      await page.goto(`${path}/edit`);
      await expect(deduction).toHaveValue("60");
      await page.getByRole("switch", { name: "Reverse charge" }).click();
      await expect(deduction).toHaveCount(0);
      await code.fill("4");
      await save.click();
      await expect(page).toHaveURL(path);
      await expect(page.getByText(/Supply code 4/)).toBeVisible();
      await page.goto(`${path}/edit`);
      await expect(code).toHaveValue("4");
      await expect(deduction).toHaveCount(0);
    } finally {
      await page.context().close();
      await account.request.dispose();
    }
  });

  test("creates the first expense at once when it starts today", async ({ page, request }) => {
    const subject = await createContact(request, {
      name: unique("Pronajímatel"),
      type: "supplier",
    });
    const name = unique("Pronájem kanceláře");
    const original = unique("NAJ").replace(/\W+/g, "-");
    await page.goto("/expense-generators/create");

    await page.getByLabel("Template name").fill(name);
    await page.getByRole("combobox", { name: "Supplier" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByRole("button", { name: "Expense", exact: true }).click();
    await page.getByLabel("Original document number").fill(original);
    await page.getByRole("textbox", { name: "Description" }).first().fill("Nájem #m#/#y#");
    await page.getByRole("textbox", { name: "Unit price" }).fill("15000");
    await page.getByRole("button", { name: "Create recurring expense" }).click();

    await expect(page).toHaveURL(/\/expense-generators\/\d+$/);
    await expect(page.getByRole("heading", { name: `Recurring expense ${name}` })).toBeVisible();
    await expect(
      page.getByText(`Next expense on ${enDate(nextMonth(today()))}`).first(),
    ).toBeVisible();

    const now = today();
    const items = (await app(request).props(`/expenses?q=${original}`)).expenses.data;
    expect(items).toHaveLength(1);
    expect(items[0]!.lines[0]!.name).toBe(`Nájem ${Number(now.slice(5, 7))}/${now.slice(0, 4)}`);

    const g = (await expenseGenerators(request)).find((x) => x.name === name)!;
    expect(g.next_occurrence_on).toBe(nextMonth(now));
  });

  test("refuses a start in the past", async ({ request }) => {
    const subject = await createContact(request);
    const res = await app(request).send("POST", "/expense-generators", {
      name: unique("Minulost"),
      contact_id: subject.id,
      start_on: "2020-01-01",
      lines: [{ name: "x", quantity: 1, unit_name: "", unit_price: 1, vat_rate: 0 }],
    });
    expect(res.status).toBe(400);
    expect((res.body as { code: string }).code).toBe("START_IN_PAST");
  });

  test("waits until a future start and can be paused", async ({ page, request }) => {
    const subject = await createContact(request);
    const name = unique("Hosting");
    const g = await createExpenseGenerator(request, {
      name,
      contact_id: subject.id,
      start_on: "2099-01-31",
      last_day_in_month: true,
      lines: [line(300, "Hosting")],
    });
    expect(g.occurrences).toBe(0);
    expect(g.next_occurrence_on).toBe("2099-01-31");

    await page.goto(`/expense-generators/${g.id}`);
    await expect(page.getByText("The first expense will be created on 31 Jan 2099")).toBeVisible();
    await expect(page.getByText("Saved as a draft in the inbox")).toBeVisible();
    await page.getByRole("button", { name: "Pause" }).click();
    await expect(page.getByRole("button", { name: "Resume" })).toBeVisible();
    await page.goto("/expense-generators");
    await expect(page.getByRole("listitem").filter({ hasText: name })).toContainText("Paused");

    await page.goto(`/expense-generators/${g.id}`);
    await page.getByRole("button", { name: "Resume" }).click();
    const resume = page.getByRole("dialog", { name: "Start again" });
    await expect(resume.getByLabel("Next issue date")).not.toHaveValue("");
    await resume.getByRole("button", { name: "Start" }).click();
    await expect(page.getByRole("button", { name: "Pause" })).toBeVisible();
  });

  test("starts a recurring expense from an expense", async ({ page, request }) => {
    const subject = await createContact(request, { name: unique("Supplier") });
    const expense = await createExpense(request, {
      contact_id: subject.id,
      description: unique("Účetní služby"),
    });
    await page.goto(`/expenses/${expense.id}`);

    await page.getByRole("button", { name: "More" }).click();
    await page.getByRole("menuitem", { name: "Create recurring expense" }).click();

    await expect(page).toHaveURL(/\/expense-generators\/create/);
    await expect(page.getByLabel("Template name")).toHaveValue(/Účetní služby/);
    await expect(page.getByRole("combobox", { name: "Supplier" })).toHaveValue(subject.name);
  });

  test("lists statistics, duplicates and exports recurring expenses", async ({ page, request }) => {
    const subject = await createContact(request, {
      name: unique("Pronajímatel"),
      type: "supplier",
    });
    const name = unique("Kancelář");
    const g = await createExpenseGenerator(request, {
      name,
      contact_id: subject.id,
      start_on: "2099-03-01",
      draft: false,
      lines: [line(4000, "Rent")],
    });

    await page.goto("/expense-generators");
    await expect(page.getByRole("heading", { name: "Recurring expense statistics" })).toBeVisible();
    await expect(page.getByRole("heading", { name: /^\d+ active$/ })).toBeVisible();
    const row = page.getByRole("listitem").filter({ hasText: name });
    await expect(row).toContainText("CZK 4,000.00");
    await expect(row).toContainText("Next 1 Mar 2099");

    const xlsx = await request.get(`${webUrl}/expense-generators/export`);
    expect(xlsx.ok()).toBe(true);
    expect((await xlsx.body()).subarray(0, 2).toString()).toBe("PK");

    await row.getByRole("link", { name }).click();
    await expect(page).toHaveURL(new RegExp(`/expense-generators/${g.id}$`));
    await expect(page.getByText("Created as an expense")).toBeVisible();
    await page.getByRole("link", { name: "Duplicate recurring expense" }).click();
    await expect(page.getByLabel("Template name")).toHaveValue(name);
    await expect(page.getByRole("combobox", { name: "Supplier" })).toHaveValue(subject.name);

    await page.goto(`/expense-generators/${g.id}`);
    await page.getByRole("link", { name: "Edit" }).click();
    await expect(page).toHaveURL(new RegExp(`/expense-generators/${g.id}/edit$`));
    await page.getByLabel("Template name").fill(`${name} upraveno`);
    await page.getByRole("button", { name: "Save recurring expense" }).click();
    await expect(
      page.getByRole("heading", { name: `Recurring expense ${name} upraveno` }),
    ).toBeVisible();
  });
});
