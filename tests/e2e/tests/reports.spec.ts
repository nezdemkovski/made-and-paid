import { expect, test } from "../fixtures/test";
import { currentYear } from "../fixtures/app";
import type { Page } from "@playwright/test";

import { createAccount, pageFor } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createExpense, payExpense } from "../fixtures/expenses";
import { createInvoice, recordInvoicePayment } from "../fixtures/invoices";
import { rankingsOf, tagReportOf, yearReportOf } from "../fixtures/reports";

test.describe.configure({ mode: "serial" });

const Y = currentYear();
let acc: Account;
let page: Page;
let customerA: number;
let customerB: number;

const invoice = (contact_id: number, issued_on: string, price: string, tags: string[] = []) =>
  createInvoice(acc.request, { contact_id, issued_on, name: "Service", price, tags });

const expense = (issued_on: string, price: string, tags: string[] = []) =>
  createExpense(acc.request, { issued_on, name: "Service", price, tags });

test.beforeAll(async ({ browser }) => {
  acc = await createAccount("Reports");
  customerA = (await createContact(acc.request, { name: "Velký odběratel", country: "CZ" })).id;
  customerB = (await createContact(acc.request, { name: "Malý odběratel", country: "CZ" })).id;

  await invoice(customerB, `${Y - 1}-01-10`, "1000");
  await invoice(customerA, `${Y}-01-15`, "2000", ["Website", "Marketing"]);
  const march = await invoice(customerA, `${Y}-03-05`, "3000");
  await recordInvoicePayment(acc.request, march.id, { paid_on: `${Y}-04-10`, amount: "1000" });
  await recordInvoicePayment(acc.request, march.id, { paid_on: `${Y}-05-10`, amount: "2000" });
  await invoice(customerB, `${Y}-03-20`, "500");
  const cost = await expense(`${Y}-02-01`, "400", ["Website"]);
  await payExpense(acc.request, cost.id, `${Y}-06-01`);

  page = await pageFor(browser, acc);
});

test.afterAll(async () => {
  await page.context().close();
  await acc.request.dispose();
});

test("sums the year by issue date with year-on-year change", async () => {
  const r = await yearReportOf(acc.request, `year=${Y}`);
  expect(r.rows).toHaveLength(12);
  expect(r.rows[0]).toMatchObject({ key: `${Y}-01`, income: "2000.00", income_yoy: "100.00" });
  expect(r.rows[1]).toMatchObject({ expenses: "400.00", result: "-400.00" });
  expect(r.rows[2]!.income).toBe("3500.00");
  expect(r.totals).toMatchObject({ income: "5500.00", expenses: "400.00", result: "5100.00" });
  expect(r.turnover.amount).toBe("5500.00");
});

test("paid and cash flow count each payment on its own date", async () => {
  for (const basis of ["cashflow", "paid"]) {
    const r = await yearReportOf(acc.request, `year=${Y}&basis=${basis}`);
    expect([r.rows[3]!.income, r.rows[4]!.income, r.rows[5]!.expenses], basis).toEqual([
      "1000.00",
      "2000.00",
      "400.00",
    ]);
  }
});

test("quarters cover three years and years twelve", async () => {
  const q = await yearReportOf(acc.request, `year=${Y}&period=quarters`);
  expect(q.rows.map((r) => r.key)).toEqual(
    [Y - 2, Y - 1, Y].flatMap((y) => [1, 2, 3, 4].map((n) => `${y}-Q${n}`)),
  );
  expect(q.rows[8]!.income).toBe("5500.00");
  expect(q.rows[4]!.income).toBe("1000.00");
  await page.goto(`/reports?year=${Y}&period=quarters`);
  await expect(page.getByRole("definition").filter({ hasText: "5,500.00" })).toBeVisible();
  await expect(page.getByRole("row", { name: /^Result/ })).toContainText("6,500.00");

  const years = await yearReportOf(acc.request, `year=${Y}&period=years`);
  expect(years.rows).toHaveLength(12);
  expect(years.rows.at(-1)).toMatchObject({ key: String(Y), income: "5500.00" });
});

test("shows the year table, switches basis and drills into a month", async () => {
  await page.goto(`/reports?year=${Y + 1}`);
  await page.getByRole("textbox", { name: "Year" }).fill(String(Y));
  await page.getByRole("textbox", { name: "Year" }).press("Enter");
  await expect(
    page.getByRole("heading", { name: new RegExp(`${Y} – Months – By issue date`) }),
  ).toBeVisible();
  const total = page.getByRole("row", { name: /^Result/ });
  await expect(total).toContainText("5,500.00");

  await page
    .getByRole("combobox", { name: "Reporting basis" })
    .selectOption({ label: "Cash flow" });
  await expect(page).toHaveURL(/basis=cashflow/);
  await expect(page.getByRole("columnheader", { name: "Income" })).toBeVisible();

  await page.getByRole("link", { name: "May", exact: true }).click();
  await expect(page).toHaveURL(/\/reports\/period/);
  await expect(page.getByRole("heading", { name: `May ${Y}`, level: 1 })).toBeVisible();
  await expect(page.getByText("CZK 2,000.00").first()).toBeVisible();
  await expect(page.getByRole("heading", { name: "Year-on-year comparison" })).toBeVisible();
});

test("only opens report periods in supported years", async () => {
  await page.goto("/reports?year=1990&period=years");
  await expect(page.getByRole("link", { name: "1989", exact: true })).toHaveCount(0);
  await expect(page.getByRole("button", { name: "1989", exact: true })).toBeDisabled();
  await page.getByRole("link", { name: "1990", exact: true }).click();
  await expect(page.getByRole("combobox", { name: "Year", exact: true })).toHaveValue("1990");
});

test("returns from an older quarter to the same chart and calculation basis", async () => {
  await page.goto(`/reports?year=${Y}&period=quarters&basis=cashflow&vat=with_vat`);
  const overview = page.url();
  await page.getByTestId("chart-period").nth(1).press("Enter");
  await expect(page).toHaveURL(/\/reports\/period\?/);
  const detail = new URL(page.url()).searchParams;
  expect(detail.get("year")).toBe(String(Y - 2));
  expect(detail.get("no")).toBe("2");
  expect(detail.get("basis")).toBe("cashflow");
  expect(detail.get("vat")).toBe("with_vat");
  await page
    .getByRole("navigation", { name: "You are here" })
    .getByRole("link", { name: "Reports" })
    .click();
  await expect(page).toHaveURL(overview);
});

test("shows each period's numbers on hover", async () => {
  await page.goto(`/reports?year=${Y}`);
  await page.getByTestId("chart-period").nth(2).hover();
  const card = page.locator("[data-slot=tooltip-content]");
  await expect(card).toContainText("March");
  await expect(card.getByRole("row", { name: /Revenue/ })).toContainText("CZK 3,500.00");
  await expect(card.getByRole("row", { name: /Costs/ })).toContainText("CZK 0.00");
  await expect(card.getByRole("row", { name: /Result/ })).toContainText("CZK 3,500.00");
  await expect(page.getByTestId("chart-crosshair")).toBeVisible();

  await page.getByRole("link", { name: "January", exact: true }).click();
  await page.getByRole("radio", { name: "Pie chart" }).click();
  const pie = await page.getByRole("img", { name: "Income tags" }).boundingBox();
  await page.mouse.move(pie!.x + pie!.width / 2 + 4, pie!.y + pie!.height * 0.15);
  await expect(card).toContainText("Total");
  await expect(card.getByRole("row", { name: /Share/ })).toContainText("%");
});

test("downloads the year table as XLSX", async () => {
  await page.goto(`/reports?year=${Y}`);
  const download = page.waitForEvent("download");
  await page.getByRole("link", { name: "Download table (Excel)" }).click();
  const file = await download;
  expect(file.suggestedFilename()).toBe(`statistics-${Y}-months.xlsx`);
  const res = await acc.request.get(`/reports/sheet?year=${Y}`);
  expect(res.headers()["content-type"]).toContain("spreadsheetml");
  const body = await res.body();
  expect(body.subarray(0, 2).toString()).toBe("PK");
});

test("counts only the first tag and lists its documents", async () => {
  const untagged = await tagReportOf(acc.request, `year=${Y}`);
  expect(untagged.totals.income).toBe("3500.00");
  const web = untagged.tags.find((t) => t.name === "Website")!;
  expect(web).toMatchObject({ income: "2000.00", expenses: "400.00" });
  expect(untagged.tags.find((t) => t.name === "Marketing")).toBeUndefined();

  expect(untagged.invoices).toHaveLength(2);

  await page.goto(`/reports/tags?year=${Y}`);
  const tags = page.getByRole("combobox", { name: "Choose a tag" });
  await tags.selectOption({ label: "Website" });
  await expect(tags).toHaveValue(String(web.tag_id));
  await expect(
    page.getByRole("heading", { name: `Revenue and costs · Website · ${Y}` }),
  ).toBeVisible();
  await expect(page.getByRole("heading", { name: `Invoices for ${Y}` })).toBeVisible();
  await expect(page.getByRole("heading", { name: `Expenses for ${Y}` })).toBeVisible();
  await expect(tags.getByRole("option", { name: "Marketing" })).toHaveCount(1);

  await page.getByRole("button", { name: "Years" }).click();
  await expect(page).toHaveURL(/period=years/);
  await page.goto(`/reports/tags?year=${Y - 5}&tag=${web.tag_id}`);
  await expect(page.getByText("No documents for this period")).toBeVisible();
});

test("ranks customers and suppliers", async () => {
  const r = await rankingsOf(acc.request, Y);
  expect(r.customers[0]).toMatchObject({ name: "Velký odběratel", amount: "5000.00", count: 2 });
  expect(r.customers[1]).toMatchObject({ name: "Malý odběratel", amount: "500.00" });

  await page.goto(`/reports/rankings?year=${Y}`);
  await expect(page.getByRole("heading", { name: "Top customers" })).toBeVisible();
  await page.getByRole("checkbox", { name: "Overdue invoices only" }).click();
  await expect(page).toHaveURL(/debtors=true/);
  await expect(page.getByRole("checkbox", { name: "Overdue expenses only" })).toHaveCount(0);
  await page.getByRole("link", { name: "All customers" }).click();
  await expect(page.getByRole("heading", { name: "Top customers", level: 1 })).toBeVisible();
  await page.getByRole("button", { name: "Paid invoices only" }).click();
  await expect(page).toHaveURL(/only=true/);
  await expect(page.getByRole("row")).toHaveCount(1);
  await expect(page.getByRole("row").first()).toContainText("3,000.00");

  await page.goto(`/reports/rankings/creditors?year=${Y}&only=true`);
  await expect(page.getByText(`You have no overdue expenses for ${Y}.`)).toBeVisible();
  await expect(page.getByRole("link", { name: "Add a new expense" })).toBeVisible();
  await page
    .getByRole("navigation", { name: "You are here" })
    .getByRole("link", { name: "Rankings" })
    .click();
  await expect(page.getByRole("heading", { name: `Rankings ${Y}` })).toBeVisible();
});

test("accepts both year limits and stops navigation at each one", async () => {
  await page.goto(`/reports/goals?year=${Y}`);
  const year = page.getByRole("textbox", { name: "Year" });
  const previous = page.getByRole("button", { name: "Previous year" });
  const next = page.getByRole("button", { name: "Next year" });

  await year.fill("1990");
  await year.press("Enter");
  await expect(page).toHaveURL(/year=1990/);
  await expect(previous).toBeDisabled();
  await expect(next).toBeEnabled();
  await year.fill("1989");
  await year.blur();
  await expect(year).toHaveValue("1990");

  await year.fill("2100");
  await year.blur();
  await expect(page).toHaveURL(/year=2100/);
  await expect(previous).toBeEnabled();
  await expect(next).toBeDisabled();
  await expect(page.getByRole("link", { name: "Plan 2100" })).toHaveCount(1);
  await expect(page.getByRole("link", { name: "Plan 2101" })).toHaveCount(0);
  await year.fill("2101");
  await year.press("Enter");
  await expect(year).toHaveValue("2100");
});

test("plans the next year from this year's numbers", async () => {
  await page.goto(`/reports/goals?year=${Y + 1}`);
  await expect(page.getByText(`You have no plan for ${Y + 1}.`)).toBeVisible();
  await page.getByRole("link", { name: `Plan ${Y + 1}` }).click();
  await expect(page.getByRole("heading", { name: `Plan for ${Y + 1}` })).toBeVisible();

  await page.getByLabel("Income %").fill("10.75");
  await expect(page.getByRole("button", { name: "Prefill plan" })).toBeDisabled();
  await page.getByLabel("Income %").fill("10");
  await page.getByRole("button", { name: "Prefill plan" }).click();
  await expect(page.getByLabel("Income for January")).toHaveValue(/^2200(\.00)?$/);
  await expect(page.getByLabel("Expenses for February")).toHaveValue(/^380(\.00)?$/);
  await page.getByLabel(`Note for December ${Y + 1}`).fill("Vánoce");
  await page.getByRole("button", { name: "Save plan" }).click();

  await expect(page).toHaveURL(/\/reports\/goals\?year=/);
  await expect(page.getByRole("heading", { name: `Income plan for ${Y + 1}` })).toBeVisible();
  await expect(page.getByRole("row", { name: /^Result/ })).toContainText("6,050.00");
  await page.getByRole("button", { name: "Expenses", exact: true }).click();
  await expect(page.getByRole("heading", { name: `Expense plan for ${Y + 1}` })).toBeVisible();

  const viewport = page.viewportSize()!;
  try {
    await page.setViewportSize({ width: 375, height: 812 });
    const chart = page.getByRole("img", { name: "Plan and actuals by month" });
    await expect(chart).toBeVisible();
    await expect
      .poll(() =>
        chart
          .locator("text")
          .evaluateAll((labels) =>
            labels.length
              ? Math.min(...labels.map((label) => label.getBoundingClientRect().height))
              : 0,
          ),
      )
      .toBeGreaterThanOrEqual(12);
  } finally {
    await page.setViewportSize(viewport);
  }
});

test("configures the VAT turnover limits", async () => {
  await page.goto(`/reports?year=${Y}`);
  await page.getByRole("button", { name: "Edit limits" }).click();
  await page.getByLabel("VAT applies next year if over").fill("5000");
  await page.getByLabel("VAT applies the next day if over").fill("10000");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Report settings saved")).toBeVisible();
  const r = await yearReportOf(acc.request, `year=${Y}`);
  expect(r.turnover.limit).toBe("5000.00");
  await expect(
    page.getByRole("region", { name: "Turnover and mandatory VAT registration" }),
  ).toContainText("CZK 5,000");
});

test("lists the invoices behind the VAT turnover", async () => {
  const german = await createContact(acc.request, {
    name: "Kunde GmbH",
    country: "DE",
    vat_no: "DE123456788",
    identities: [],
  });
  const foreign = await invoice(german.id, `${Y}-06-01`, "700");
  await page.goto(`/reports?year=${Y}`);
  const box = page.getByRole("region", { name: "Turnover and mandatory VAT registration" });
  await expect(box).toContainText("Estimated turnover this year is CZK 6,200.00.");
  await expect(box).toContainText("Confirmed turnover is CZK 0.00.");
  await box.getByRole("link", { name: /Review invoices/ }).click();
  await expect(
    page.getByRole("list", { name: "Invoices awaiting review" }).getByRole("listitem"),
  ).toHaveCount(4);
  await page.goBack();
  await box.getByRole("button", { name: "How turnover is calculated" }).click();
  await expect(box.getByRole("row", { name: /Included provisionally/ })).toContainText(
    "CZK 6,200.00",
  );
  await expect(box.getByRole("row", { name: /Invoiced to customers abroad/ })).toContainText(
    "CZK 700.00",
  );

  await box.getByRole("link", { name: "CZK 6,200.00", exact: true }).first().click();
  await expect(page.getByRole("heading", { name: "All invoices", level: 1 })).toBeVisible();
  await expect(page.getByRole("list", { name: "All invoices" }).getByRole("listitem")).toHaveCount(
    4,
  );
  await expect(page.getByRole("list", { name: "All invoices" })).toContainText("Total");
  await expect(page.getByText("CZK 6,200.00")).toBeVisible();

  await page.goBack();
  await box.getByRole("button", { name: "How turnover is calculated" }).click();
  await box.getByRole("link", { name: "CZK 6,200.00", exact: true }).last().click();
  await expect(
    page.getByRole("heading", { name: "Invoices in the VAT turnover calculation" }),
  ).toBeVisible();
  await expect(page.getByRole("listitem").filter({ hasText: "Kunde GmbH" })).toHaveCount(1);
  await page
    .getByRole("navigation", { name: "You are here" })
    .getByRole("link", { name: "Reports" })
    .click();
  await expect(page).toHaveURL(/\/reports/);
  await page.goto(`/invoices/${foreign.id}/edit`);
  await page.getByRole("button", { name: "More options" }).click();
  const classification = page.getByRole("combobox", { name: "VAT turnover (§ 4a)" });
  await expect(classification).toHaveValue("");
  await classification.selectOption({ label: "Czech place of supply – include" });
  await page.getByLabel(/If only part qualifies/).fill("325,01");
  await page.getByRole("button", { name: "Save invoice", exact: true }).click();
  await expect(page).toHaveURL(new RegExp(`/invoices/${foreign.id}$`));
  await page.goto(`/reports?year=${Y}`);
  await expect(box).toContainText("Confirmed turnover is CZK 325.01.");
  await page.goto(`/reports/vat-threshold?year=${Y}`);
  await expect(page.getByText("Included in turnover CZK 325.01")).toBeVisible();
  await page.goto(`/invoices/${foreign.id}/edit`);
  await page.getByRole("button", { name: "More options" }).click();
  await expect(page.getByLabel(/If only part qualifies/)).toHaveValue("325.01");
  await classification.selectOption({ label: "Place of supply outside Czechia" });
  await page.getByRole("button", { name: "Save invoice", exact: true }).click();
  await expect(page).toHaveURL(new RegExp(`/invoices/${foreign.id}$`));
  await page.goto(`/reports?year=${Y}`);
  await expect(box).toContainText("Estimated turnover this year is CZK 5,500.00.");
  await expect(box.getByRole("link", { name: /Review invoices/ })).toContainText("(3)");
});

test("switches the table between amounts without VAT, with VAT and VAT only", async ({
  browser,
}) => {
  const payer = await createAccount("Statistiky DPH", {
    vat_mode: "vat_payer",
    vat_no: "CZ87654326",
    identities: [{ type: "cz-ico", code: "87654326" }],
  });
  const client = await createContact(payer.request, { name: "Plátce a.s.", country: "CZ" });
  await createInvoice(payer.request, {
    contact_id: client.id,
    issued_on: `${Y}-02-10`,
    lines: [line("1000", "Service", { vat_rate: "21" })],
  });
  const p = await pageFor(browser, payer);
  await p.goto(`/reports?year=${Y}`);
  const total = p.getByRole("row", { name: /^Result/ });
  await expect(total).toContainText("CZK 1,000.00");
  const vat = p.getByRole("combobox", { name: "VAT" });
  await vat.selectOption({ label: "Including VAT" });
  await expect(p).toHaveURL(/vat=with_vat/);
  await expect(total).toContainText("CZK 1,210.00");
  await vat.selectOption({ label: "VAT only" });
  await expect(total).toContainText("CZK 210.00");

  await p.getByRole("link", { name: "February", exact: true }).click();
  const periodVat = p.getByRole("combobox", { name: "VAT" });
  await expect(periodVat.getByRole("option")).toHaveCount(2);
  await periodVat.selectOption({ label: "Without VAT" });
  await expect(p.getByText("CZK 1,000.00").first()).toBeVisible();
  await p.context().close();
  await payer.request.dispose();
});

test("saves the report settings form", async () => {
  await page.goto("/settings/reports");
  await page.locator("#goal_basis").selectOption("paid");
  await page.locator("#vat_turnover_limit").fill("6000");
  await page.locator("#vat_turnover_hard_limit").fill("2536500");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Report settings saved")).toBeVisible();

  await page.goto("/settings/reports");
  await expect(page.locator("#goal_basis")).toHaveValue("paid");
  await expect(page.locator("#vat_turnover_limit")).toHaveValue(/^6000(\.00)?$/);
  await expect(page.locator("#vat_turnover_hard_limit")).toHaveValue(/^2536500(\.00)?$/);
});

test("keeps evidenced non-invoiced turnover separate from the invoice list", async () => {
  await page.goto(`/reports/vat-threshold?year=${Y}`);
  await page.getByText(`Adjust turnover for ${Y}`, { exact: true }).click();
  await page.getByLabel("Amount excluding VAT (CZK)").fill("145.25");
  await page.getByLabel("Evidence or calculation reference").fill("Register entry 45");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText(/Register entry 45/)).toBeVisible();
  await page.goto(`/reports?year=${Y}`);
  const box = page.getByRole("region", { name: "Turnover and mandatory VAT registration" });
  await box.getByRole("button", { name: "How turnover is calculated" }).click();
  await expect(box.getByRole("row", { name: /Supplies without invoices/ })).toContainText(
    "CZK 145.25",
  );
  await box.getByRole("link", { name: "CZK 145.25" }).click();
  await expect(page.getByText(/Register entry 45/)).toBeVisible();
});
