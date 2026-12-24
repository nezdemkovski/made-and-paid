import { request as playwrightRequest } from "@playwright/test";
import { expect, test } from "../fixtures/test";
import { app, currentMonth, currentYear, today as todayIn } from "../fixtures/app";
import type { APIRequestContext } from "@playwright/test";

import { createAccount } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { createContact } from "../fixtures/contacts";
import { line as documentLine } from "../fixtures/documents";
import { createExpense } from "../fixtures/expenses";
import { createInvoice } from "../fixtures/invoices";
import { vatYearOf } from "../fixtures/vat";
import { authFile, webUrl } from "../scripts/stack";

test.describe.configure({ mode: "serial" });

let api: APIRequestContext;
let acc: Account;
let exempt: { id: number; number: string | null };
const year = currentYear();
const month = currentMonth();
const today = todayIn();
const line = (unit_price: string, vat_rate: string) =>
  documentLine(unit_price, "Service", { vat_rate });

test.beforeAll(async () => {
  acc = await createAccount("VAT", {
    name: "Plátce Přiznání s.r.o.",
    street: "Dlouhá 12",
    city: "Praha",
    zip: "110 00",
    country: "CZ",
    identities: [{ type: "cz-ico", code: "87654326" }],
    vat_no: "CZ87654326",
    vat_mode: "vat_payer",
  });
  api = acc.request;
  await app(api).send("PUT", "/settings/vat-filing-profile", { tax_office: "451" });
  const domestic = await createContact(api, {
    name: "Tuzemec a.s.",
    country: "CZ",
    vat_no: "CZ12345679",
    identities: [],
  });
  const german = await createContact(api, {
    name: "Kunde GmbH",
    country: "DE",
    vat_no: "DE123456788",
    identities: [],
  });
  await createInvoice(api, {
    contact_id: domestic.id,
    issued_on: today,
    lines: [line("20000", "21")],
  });
  await createInvoice(api, {
    contact_id: german.id,
    issued_on: today,
    transferred_tax_liability: true,
    reverse_charge_code: "3",
    lines: [line("5000", "21")],
  });
  exempt = await createInvoice(api, {
    contact_id: domestic.id,
    issued_on: today,
    lines: [line("3000", "0")],
  });
  await createExpense(api, {
    contact_id: domestic.id,
    issued_on: today,
    lines: [line("1000", "21")],
  });
  await createExpense(api, {
    original_number: "NO-VAT-ID",
    issued_on: today,
    lines: [line("10000", "21")],
  });
});

test.afterAll(async () => {
  await api?.dispose();
});

test.beforeEach(async ({ context }) => {
  await context.clearCookies();
  await context.addCookies((await api.storageState()).cookies);
});

test("sums the month and its quarter", async () => {
  const data = await vatYearOf(api, year);
  const m = data.periods.find((p) => p.code === `${month}m`)!;
  expect(m).toMatchObject({
    documents: 4,
    output_vat: "4200.00",
    deduction: "210.00",
    result: "3990.00",
  });
  const q = data.periods.find((p) => p.code === `${Math.ceil(month / 3)}q`)!;
  expect(q.output_vat).toBe("4200.00");
  expect(data.periods).toHaveLength(16);
});

test("the VAT return is DPHDP3 XML for EPO", async () => {
  const res = await api.get(`/vat-statements/${year}/vat-return?period=${month}m`);
  expect(res.headers()["content-type"]).toContain("application/xml");
  expect(res.headers()["content-disposition"]).toContain(
    `DPH-${year}-${String(month).padStart(2, "0")}.xml`,
  );
  const xml = await res.text();
  expect(xml).toContain("<DPHDP3>");
  expect(xml).toContain(`rok="${year}" mesic="${month}"`);
  expect(xml).toContain('dic="87654326" typ_ds="P" zkrobchjm="Plátce Přiznání s.r.o."');
  expect(xml).toContain('<Veta1 obrat23="20000" dan23="4200"/>');
  expect(xml).toContain('<Veta2 pln_sluzby="5000"/>');
  expect(xml).toContain('<Veta4 pln23="1000" odp_tuz23_nar="210" odp_sum_nar="210"/>');
  expect(xml).toContain('<Veta6 dan_zocelk="4200" odp_zocelk="210" dano_da="3990"/>');
});

test("the control statement lists the large domestic invoice", async () => {
  const xml = await (
    await api.get(`/vat-statements/${year}/control-statement?period=${month}m`)
  ).text();
  expect(xml).toContain("<DPHKH1>");
  expect(xml).toMatch(
    /<VetaA4 c_radku="1" dic_odb="12345679" c_evid_dd="[^"]+" dppd="[\d.]+" zakl_dane1="20000.00" dan1="4200.00" kod_rezim_pl="0" zdph_44="N"\/>/,
  );
  expect(xml).toContain('<VetaB3 zakl_dane1="1000.00" dan1="210.00"/>');
});

test("the recapitulative statement lists the EU customer", async () => {
  const quarter = Math.ceil(month / 3);
  const xml = await (
    await api.get(
      `/vat-statements/${year}/recapitulative-statement?period=${quarter}q&quarterly_confirmed=true`,
    )
  ).text();
  expect(xml).toContain("<DPHSHV>");
  expect(xml).toContain(
    '<VetaR c_rad="1" k_stat="DE" c_vat="123456788" k_pln_eu="3" pln_pocet="1" pln_hodnota="5000"/>',
  );
});

test("the page opens each export under its period", async ({ page }) => {
  await page.goto(`/vat-statements?year=${year}`);

  await expect(page.getByRole("heading", { name: "VAT exports", exact: true })).toBeVisible();
  await expect(page.getByRole("textbox", { name: "Year" })).toHaveValue(String(year));
  await expect(page.getByRole("heading", { name: "How VAT exports work" })).toBeVisible();
  await expect(page.getByText("Check your return before filing.")).toBeVisible();
  const quarter = Math.ceil(month / 3);
  await expect(page.getByRole("heading", { name: `Q${quarter} ${year}` })).toBeVisible();

  const monthName = new Date(year, month - 1, 1).toLocaleString("en-GB", { month: "long" });
  const files = page.getByRole("navigation", {
    name: new RegExp(`^Files for ${monthName} ${year}$`, "i"),
  });
  await page
    .getByText("Expenses excluded because the supplier VAT ID is missing (1)")
    .first()
    .click();
  await expect(page.getByRole("link", { name: "NO-VAT-ID" })).toBeVisible();
  await page
    .getByText("Domestic sales without VAT. Add exempt supplies to line 50 yourself", {
      exact: false,
    })
    .first()
    .click();
  await expect(page.getByRole("link", { name: exempt.number! }).first()).toHaveAttribute(
    "href",
    `/invoices/${exempt.id}`,
  );
  await expect(files.getByRole("button", { name: "OSS" })).toHaveCount(0);
  await files.getByRole("button", { name: "VAT", exact: true }).click();
  const area = page.getByRole("region", { name: new RegExp(`^VAT – ${monthName} ${year}$`, "i") });
  await expect(area.getByRole("row", { name: /Output VAT/ })).toContainText(/CZK\s4,200\.00/);
  await expect(area.getByRole("row", { name: /^VAT deduction/ })).toContainText(/CZK\s210\.00/);
  await expect(area.getByRole("row", { name: /VAT payable/ })).toContainText(/CZK\s3,990\.00/);
  await expect(area.getByRole("row", { name: /Excess VAT deduction/ })).toContainText(/CZK\s0\.00/);
  await expect(area.getByRole("row", { name: /Invoicing to the EU/ })).toContainText(
    /CZK\s5,000\.00/,
  );
  const vat = page.waitForEvent("download");
  await area.getByRole("link", { name: "Download the VAT return" }).click();
  expect((await vat).suggestedFilename()).toMatch(/^DPH-\d{4}-\d{2}\.xml$/);

  await files.getByRole("button", { name: "Excel overview" }).click();
  const download = page.waitForEvent("download");
  await page.getByRole("link", { name: "Download VAT overview (Excel)" }).click();
  expect((await download).suggestedFilename()).toMatch(/^DPH-prehled-\d{4}-\d{2}\.xlsx$/);

  await files.getByRole("button", { name: "Control statement" }).click();
  const xml = page.waitForEvent("download");
  await page.getByRole("link", { name: "Download the control statement" }).click();
  expect((await xml).suggestedFilename()).toMatch(/^KH-\d{4}-\d{2}\.xml$/);

  const quarterFiles = page.getByRole("navigation", {
    name: `Files for Whole quarter ${year}`,
  });
  await quarterFiles
    .nth(quarter - 1)
    .getByRole("button", { name: "Control statement" })
    .click();
  const blocked = page.getByRole("region", { name: /^Control statement – Whole quarter/ });
  await expect(blocked).toContainText("Choose a month to download this form.");
  await expect(blocked.getByRole("link")).toHaveCount(0);
  await quarterFiles
    .nth(quarter - 1)
    .getByRole("button", { name: "OSS" })
    .click();
  const oss = page.getByRole("region", { name: /^OSS/ });
  await expect(oss).toContainText("OSS reporting is not available yet");
  await expect(oss).toContainText("distance sales of goods");
  await expect(oss).toContainText("electronic services");
  await expect(oss.getByRole("link")).toHaveCount(0);
  await quarterFiles
    .nth(quarter - 1)
    .getByRole("button", { name: "Recapitulative statement" })
    .click();
  const quarterlyDownload = page.getByRole("link", {
    name: "Download the recapitulative statement",
  });
  await expect(quarterlyDownload).toHaveCount(0);
  await page.getByRole("checkbox", { name: /has chosen quarterly VAT/ }).check();
  await expect(quarterlyDownload).toHaveAttribute("href", /quarterly_confirmed=true/);
  const statement = page.waitForEvent("download");
  await quarterlyDownload.click();
  expect((await statement).suggestedFilename()).toBe(`SH-${year}-Q${quarter}.xml`);

  await page.getByRole("textbox", { name: "Year" }).fill(String(year - 1));
  await page.getByRole("textbox", { name: "Year" }).press("Enter");
  await expect(page).toHaveURL(new RegExp(`year=${year - 1}`));
  await expect(page.getByRole("textbox", { name: "Year" })).toHaveValue(String(year - 1));
});

test("missing filing details can be completed before downloading XML", async ({ page }) => {
  const client = app(api);
  const profile = "/settings/vat-filing-profile";
  await client.flashAfter(
    await client.expectOk(
      "PUT",
      profile,
      { tax_office: "" },
      { headers: { Referer: `${webUrl}${profile}` } },
    ),
  );
  await page.goto(`/vat-statements?year=${year}`);
  const files = page.getByRole("navigation", { name: /^Files for January/ });
  await files.getByRole("button", { name: "VAT", exact: true }).click();
  const report = page.getByRole("region", { name: /^VAT – January/ });
  const download = report.getByRole("link", { name: "Download the VAT return" });
  await expect(
    report.getByText(/Add the tax office code in filing details to download XML/),
  ).toBeVisible();
  await expect(download).toHaveCount(0);
  await report.getByRole("button", { name: "Edit filing details" }).click();
  const dialog = page.getByRole("dialog", { name: "Filing details" });
  await dialog.getByLabel("Tax office code").fill("451");
  await dialog.getByLabel("Branch code").fill("2001");
  await dialog.getByLabel("Main activity (CZ-NACE)").fill("620000");
  await dialog.getByRole("button", { name: "Save" }).click();

  await expect(page.getByText("Filing details saved")).toBeVisible();
  await expect(download).toBeVisible();
  await expect(page.getByText(/Tax office 451, branch 2001, CZ-NACE 620000/)).toBeVisible();
  const xml = await (await api.get(`/vat-statements/${year}/vat-return?period=${month}m`)).text();
  expect(xml).toContain('<VetaP c_ufo="451" c_pracufo="2001"');
  expect(xml).toContain('c_okec="620000"');
});

test("a non-payer gets the exports too", async ({ page, context }) => {
  await context.clearCookies();
  const nonPayer = await playwrightRequest.newContext({ storageState: authFile });
  await context.addCookies((await nonPayer.storageState()).cookies);
  await nonPayer.dispose();
  await page.goto("/vat-statements");

  await expect(page.getByRole("heading", { name: "VAT exports", exact: true })).toBeVisible();
  const files = page.getByRole("navigation", { name: /^Files for January/ });
  await files.getByRole("button", { name: "Recapitulative statement" }).click();
  await expect(
    page.getByText("No documents to include in the recapitulative statement for this period."),
  ).toBeVisible();
});

test("records paid traveller refunds once and restores the original VAT totals", async ({
  page,
}) => {
  await page.goto(`/vat-statements?year=${year}`);
  const monthName = new Date(year, month - 1, 1).toLocaleString("en-GB", { month: "long" });
  await page
    .getByRole("navigation", { name: new RegExp(`^Files for ${monthName} ${year}$`, "i") })
    .getByRole("button", { name: "VAT", exact: true })
    .click();
  const area = page.getByRole("region", { name: new RegExp(`^VAT – ${monthName} ${year}$`, "i") });
  for (const [amount, expected] of [
    ["420,50", /CZK\s3,779\.00/],
    ["0", /CZK\s4,200\.00/],
  ] as const) {
    await area.getByText("Record traveller refunds").click();
    await area.getByLabel("Refunds claimed this month (CZK)").fill(amount);
    await area.getByRole("button", { name: "Save refunds" }).click();
    await expect(area.locator('[data-row="62"]')).toContainText(expected);
  }
});

test("applies the signed annual deduction adjustment only to the selected final return", async ({
  page,
}) => {
  const previous = year - 1;
  await page.goto(`/vat-statements?year=${previous}`);
  await page
    .getByRole("navigation", { name: `Files for December ${previous}`, exact: true })
    .getByRole("button", { name: "VAT", exact: true })
    .click();
  const area = page.getByRole("region", { name: `VAT – December ${previous}`, exact: true });
  await area.locator("summary").filter({ hasText: "Year-end VAT settlement" }).click();
  await area.getByLabel("Annual coefficient").fill("70");
  await area.getByLabel("Earlier line 46").fill("210");
  await area.getByLabel("Earlier deductions").fill("126");
  await area.getByLabel("Fixed asset adjustment").fill("-3");
  await area.getByRole("button", { name: "Save settlement" }).click();
  await expect(area.getByText(/Only deduction adjustments remain/)).toBeVisible();
  await expect(area.locator('[data-row="53"]')).toContainText(/CZK\s18\.00/);
  await expect(area.locator('[data-row="65"]')).toContainText(/CZK\s18\.00/);
  await area.locator("summary").filter({ hasText: "Year-end VAT settlement" }).click();
  await area.getByRole("button", { name: "Remove settlement" }).click();
  await expect(area.locator('[data-row="53"]')).toHaveCount(0);
  await expect(area.getByText(/Only deduction adjustments remain/)).toHaveCount(0);
  await expect(area.locator('[data-row="65"]')).toContainText(/CZK\s0\.00/);
});

test("warns about zero section C amounts and negative half crowns only in affected periods", async ({
  page,
}) => {
  const buyer = await createContact(api, {
    name: "Returns",
    country: "CZ",
    vat_no: "CZ12345679",
    identities: [],
  });
  const previous = year - 2;
  for (const [monthCode, amount] of [
    ["01", "0.40"],
    ["02", "-20.50"],
  ] as const) {
    await createInvoice(api, {
      contact_id: buyer.id,
      issued_on: `${previous}-${monthCode}-03`,
      lines: [line(amount, "21")],
    });
  }
  await page.goto(`/vat-statements?year=${previous}`);
  for (const name of ["January", "February", "March"]) {
    const files = page.getByRole("navigation", {
      name: new RegExp(`^Files for ${name} ${previous}$`, "i"),
    });
    await files.getByRole("button", { name: "VAT", exact: true }).click();
    const area = page.getByRole("region", { name: new RegExp(`^VAT – ${name} ${previous}$`, "i") });
    await expect(area.getByText(/all amounts in section C are zero/)).toHaveCount(
      name === "January" ? 1 : 0,
    );
    await expect(area.getByText(/exactly half a crown/)).toHaveCount(name === "February" ? 1 : 0);
  }
});

test("keeps other output VAT and signed asset adjustments on the selected return", async ({
  page,
}) => {
  await page.goto("/vat-statements?year=2026");
  await page
    .getByRole("navigation", { name: "Files for April 2026", exact: true })
    .getByRole("button", { name: "VAT", exact: true })
    .click();
  const area = page.getByRole("region", { name: "VAT – April 2026", exact: true });
  const open = area.locator("summary").filter({ hasText: "Additional VAT entries" });
  await open.click();
  await area.getByLabel("§ 108 · Other output VAT").fill("200");
  await area.getByLabel("60 · Asset adjustment").fill("-15");
  await area.getByRole("button", { name: "Save entries" }).click();
  await expect(area.locator('[data-row="64"]')).toContainText(/CZK\s215\.00/);
  await open.click();
  await expect(area.getByLabel("60 · Asset adjustment")).toHaveValue("-15");
  await area.getByRole("button", { name: "Remove entries" }).click();
  await expect(area.locator('[data-row="64"]')).toContainText(/CZK\s0\.00/);
});

test("shows the supply count and zero value of offset EU services only in the statement", async ({
  page,
}) => {
  const buyer = await createContact(api, {
    name: "EU credit",
    country: "DE",
    vat_no: "DE123456788",
    identities: [],
  });
  const previous = year - 3;
  await createInvoice(api, {
    contact_id: buyer.id,
    issued_on: `${previous}-02-03`,
    transferred_tax_liability: true,
    reverse_charge_code: "0",
    lines: [line("-200", "0")],
  });
  for (const amount of ["1000", "-1000"]) {
    await createInvoice(api, {
      contact_id: buyer.id,
      issued_on: `${previous}-03-03`,
      transferred_tax_liability: true,
      reverse_charge_code: "3",
      lines: [line(amount, "21")],
    });
  }
  await page.goto(`/vat-statements?year=${previous}`);
  const files = page.getByRole("navigation", { name: `Files for March ${previous}`, exact: true });
  await files.getByRole("button", { name: "Recapitulative statement", exact: true }).click();
  const review = page.getByText(/Row 1 · Code 3 · Supplies 2 · CZK\s0\.00/);
  await expect(review).toBeVisible();
  await expect(page.getByText(/Buyer notification date missing/)).toHaveCount(0);
  await files.getByRole("button", { name: "VAT", exact: true }).click();
  await expect(review).toHaveCount(0);
  await page
    .getByRole("navigation", { name: `Files for February ${previous}`, exact: true })
    .getByRole("button", { name: "Recapitulative statement", exact: true })
    .click();
  await expect(page.getByText(/Buyer notification date missing/)).toBeVisible();
});
