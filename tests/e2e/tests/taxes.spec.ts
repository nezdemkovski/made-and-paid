import { expect, test } from "../fixtures/test";
import { currentYear } from "../fixtures/app";
import type { Page } from "@playwright/test";

import { createAccount, pageFor } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { createContact } from "../fixtures/contacts";
import { createInvoice, recordInvoicePayment } from "../fixtures/invoices";
import { taxEstimateOf, taxSettingsOf, taxYearOf } from "../fixtures/taxes";

test.describe.configure({ mode: "serial" });

const Y = currentYear();
let acc: Account;
let page: Page;

test.beforeAll(async ({ browser }) => {
  acc = await createAccount("Daně");
  page = await pageFor(browser, acc);
});

test.afterAll(async () => {
  await page.context().close();
  await acc.request.dispose();
});

test("saves the accounting settings", async () => {
  await page.goto("/settings/taxes/profile");
  await expect(page.getByRole("heading", { name: "Tax & accounting", level: 1 })).toBeVisible();

  await page.getByLabel("Flat-rate expenses (%)").selectOption("40");
  await page.getByLabel("Data box ID").fill("abc1234");
  await page.getByRole("switch", { name: "Use billing details" }).click();
  await page.getByLabel("Surname at birth").fill("Nováková");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Tax settings saved").last()).toBeVisible();

  const s = await taxSettingsOf(acc.request);
  expect(s).toMatchObject({
    flat_rate: 40,
    data_box_number: "abc1234",
    tax_return_details: { birth_name: "Nováková" },
  });

  await page.getByRole("button", { name: "Flat tax" }).click();
  await expect(page.getByRole("button", { name: "Band 2" })).toBeVisible();
  await page.getByRole("button", { name: "Flat-rate expenses" }).click();
  await page.getByLabel("Flat-rate expenses (%)").selectOption("60");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Tax settings saved").last()).toBeVisible();
});

test("prefills and saves the advance payments", async () => {
  await page.goto(`/settings/taxes?year=${Y}`);
  await expect(page.getByRole("heading", { name: "Advance payments", level: 1 })).toBeVisible();
  await expect(page.getByRole("link", { name: "Advance payments" })).toHaveAttribute(
    "href",
    `/settings/taxes?year=${Y}`,
  );
  await expect(page.getByRole("link", { name: "Deductions & credits" })).toHaveAttribute(
    "href",
    `/settings/taxes?year=${Y}&tab=deductions`,
  );
  await page.getByRole("link", { name: "Advance payments" }).click();
  await expect(page.getByRole("combobox", { name: "Year", exact: true })).toHaveValue(String(Y));
  await page.getByRole("checkbox", { name: "Side activity – January" }).check();
  await page.getByRole("link", { name: "in settings", exact: true }).click();
  await page
    .getByRole("region", { name: "Save your changes?" })
    .getByRole("button", { name: "Stay" })
    .click();
  await expect(page.getByRole("checkbox", { name: "Side activity – January" })).toBeChecked();
  await expect(
    page.getByRole("checkbox", { name: "Health minimum applies – January" }),
  ).toBeChecked();
  await page.getByRole("checkbox", { name: "Health advance waived – July" }).check();
  await page.getByRole("checkbox", { name: "Health minimum applies – August" }).uncheck();
  await page.getByLabel("From").selectOption("1");
  await page.getByRole("button", { name: "Prefill" }).click();
  const year = await taxYearOf(acc.request, Y);
  const january = year.details.social_prefill[0]!.normal;
  await expect(page.getByLabel("Social insurance – January")).toHaveValue(january);
  await expect(page.getByLabel("Health insurance – January")).toHaveValue(
    year.details.constants.min_health,
  );
  await expect(page.getByLabel("Social insurance – December")).toHaveValue(
    year.details.social_prefill.at(-1)!.normal,
  );
  await expect(page.getByLabel("Health insurance – December")).toHaveValue(
    year.details.constants.min_health,
  );
  await expect(page.getByLabel("Health insurance – July")).toHaveValue("");
  await expect(page.getByLabel("Health insurance – August")).toHaveValue("");
  await expect(page.getByLabel("Income tax – February")).toHaveCount(0);
  await page.getByLabel("Income tax – March").fill("1500");
  await page.getByRole("button", { name: "Save advances" }).click();
  await expect(page.getByText("Advances saved")).toBeVisible();

  const saved = await taxYearOf(acc.request, Y);
  expect(saved.advances[0]).toMatchObject({
    social: january,
    health: year.details.constants.min_health,
    side_activity: true,
  });
  expect(saved.advances[6]).toMatchObject({ health: "0", health_advance_waived: true });
  expect(saved.advances[7]).toMatchObject({ health: "0", health_minimum: false });
  expect(saved.advances[2]!.income_tax).toBe("1500");
});

test("saves deductions and discounts", async () => {
  await page.goto(`/settings/taxes?year=${Y}&tab=deductions`);
  await page.getByLabel("Gifts 1").fill("2000");
  await page.locator("#spouse").selectOption("11");
  await expect(page.locator('#spouse-ztp option[value="2"]')).toBeDisabled();
  await page.locator("#spouse-ztp").selectOption("1");
  await expect(page.locator('#spouse option[value="12"]')).toBeDisabled();
  await page.getByRole("button", { name: "Add child" }).click();
  await page.getByRole("checkbox", { name: "ZTP/P" }).click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Deductions and credits saved")).toBeVisible();

  const saved = await taxYearOf(acc.request, Y);
  expect(saved.spouse_months).toBe(11);
  expect(saved.spouse_handicapped_months).toBe(1);
  expect(saved.deductions.gifts).toEqual(["2000"]);
  expect(saved.children).toEqual([{ months: 12, handicapped: true }]);
});

test("estimates social and health insurance and income tax on the dashboard", async () => {
  const contact = await createContact(acc.request, { name: "Klient", country: "CZ" });
  const inv = await createInvoice(acc.request, {
    contact_id: contact.id,
    issued_on: `${Y}-01-15`,
    name: "Service",
    price: "2000000",
  });
  await recordInvoicePayment(acc.request, inv.id, { paid_on: `${Y}-01-20`, amount: "2000000" });

  const e = await taxEstimateOf(acc.request, Y);
  expect(e.income).toBe("2000000.00");
  expect(e.profit).toBe("800000.00");
  const health = e.rows.find((r) => r.kind === "health")!;
  expect(health.due).toBe("54000.00");

  await page.goto("/dashboard");
  const panel = page.getByRole("region", { name: "Running estimate of taxes and insurance" });
  await expect(panel).toBeVisible();
  await expect(panel.getByText("Health insurance", { exact: true }).first()).toBeVisible();
  await expect(panel.getByRole("link", { name: "Flat-rate expenses 60%" })).toHaveAttribute(
    "href",
    "/settings/taxes/profile",
  );
  await panel.getByRole("link", { name: "advance payments" }).click();
  await expect(page).toHaveURL(new RegExp(`/taxes\\?year=${Y}$`));
});

test("saves the year-specific income split, mortgage calendar and 2027 credits", async () => {
  await page.goto("/settings/taxes?year=2027&tab=deductions");
  await page.locator("#adjustment_month").selectOption("7");
  await page.locator("#fx_method").selectOption("daily");
  await page.getByLabel("Chosen annual social insurance base").fill("350000");
  await page.getByLabel("Taxable wages qualifying for the child bonus").fill("40000");
  await page.getByLabel("80% expense rate").fill("100000");
  await page.getByLabel("Mortgage interest 1").fill("60000");
  await page.getByText("Months of interest paid – mortgage 1").click();
  await page.getByRole("checkbox", { name: "Loan 1 – interest paid in August" }).uncheck();
  await page
    .getByRole("switch", { name: "Claim credit for the first year with a mandatory EET sale" })
    .click();
  await page.getByLabel("Eligible months as a student").selectOption("6");
  await page.getByLabel("Preschool fees per child 1").fill("2500");
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page.getByText("Deductions and credits saved")).toBeVisible();
  expect((await taxYearOf(acc.request, 2027)).deductions).toMatchObject({
    adjustment_month: 7,
    fx_method: "daily",
    chosen_social_base: "350000",
    employment_income: "40000",
    rate_shares: [{ rate: 80, receipts: "100000" }],
    mortgages: [{ months: 11, paid_months: [1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12] }],
    student_months: 6,
    preschool: ["2500"],
    registration_credit: true,
  });
});

test("offers only verified tax schedules outside the supported years", async () => {
  for (const year of [2024, 2028]) {
    await page.goto(`/settings/taxes?year=${year}`);
    await expect(page.getByText(`No tax estimate for ${year}`)).toBeVisible();
    await expect(page.getByRole("button", { name: "Save advances" })).toHaveCount(0);
    for (const supported of [2025, 2026, 2027]) {
      await expect(page.getByRole("link", { name: String(supported), exact: true })).toBeVisible();
    }
  }
  await page.getByRole("link", { name: "2026", exact: true }).click();
  const advance = page.getByLabel("Income tax – March");
  await expect(advance).toBeEditable();
  await expect(page.getByRole("button", { name: "Save advances" })).toHaveCount(0);
  await advance.fill("1750");
  await expect(page.getByRole("button", { name: "Save advances" })).toBeVisible();
});
