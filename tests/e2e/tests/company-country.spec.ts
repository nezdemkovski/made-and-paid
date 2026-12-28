import type { Locator } from "@playwright/test";

import { expect, test } from "../fixtures/test";
import { ledgerAccounts } from "../fixtures/bank";
import { createExpense, recordExpensePayment } from "../fixtures/expenses";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import {
  acceptInvitation,
  createAccount,
  invite,
  pageFor,
  updateCompany,
} from "../fixtures/accounts";
import { unique } from "../fixtures/app";
import { createGenerator } from "../fixtures/generators";
import {
  createInvoice as createInvoiceRecord,
  invoiceOf,
  recordInvoicePayment,
} from "../fixtures/invoices";

for (const [country, source, heading] of [
  ["CZ", "ČNB", "Daily rates from ČNB"],
  ["DE", "Deutsche Bundesbank", "Monthly rates from Deutsche Bundesbank"],
  ["US", "", "Enter the rate on each document or set a fixed rate here."],
] as const) {
  test(`${country} settings show and find the issuer's exchange rate source`, async ({
    browser,
  }) => {
    const company = await createAccount(`Studio ${country}`, { country });
    const page = await pageFor(browser, company);
    try {
      await page.goto("/settings/exchange-rates");
      await expect(page.getByRole("heading", { name: heading })).toBeVisible();
      const search = page.getByRole("searchbox", { name: "Search settings" });
      for (const name of ["ČNB", "Deutsche Bundesbank"]) {
        await search.fill(name);
        await expect(page.locator('a[href="/settings/exchange-rates"]')).toHaveCount(
          name === source ? 1 : 0,
        );
      }
    } finally {
      await page.context().close();
      await company.request.dispose();
    }
  });
}

for (const [country, currency] of [
  ["CZ", "CZK"],
  ["DE", "EUR"],
  ["US", "USD"],
  ["SK", "EUR"],
  ["GB", "GBP"],
] as const) {
  test(`${country} company sees its own tools in the Czech interface`, async ({ browser }) => {
    const company = await createAccount(`Studio ${country}`, { country });
    const page = await pageFor(browser, company);
    const czech = country === "CZ" ? 1 : 0;
    try {
      await page.goto("/dashboard");
      await page.evaluate(() => localStorage.setItem("language", "cs"));
      await page.reload();
      await expect(page.getByRole("button", { name: "Rychle vytvořit" })).toBeVisible();
      await page.getByRole("button", { name: "Nastavit widgety" }).click();
      await page.getByRole("button", { name: "Přidat widget" }).click();
      const gallery = page.getByRole("dialog", { name: "Galerie widgetů" });
      await expect(gallery).toBeVisible();
      const turnover = gallery.getByRole("button", { name: "Obrat pro registraci k DPH" });
      await expect(turnover).toHaveCount(czech);
      await expect(gallery.getByRole("button", { name: "Průběžný výpočet odvodů" })).toHaveCount(
        czech,
      );
      if (czech) {
        await turnover.click();
        await gallery.getByRole("button", { name: "Přidat widget" }).click();
        await page.getByRole("button", { name: "Uložit" }).click();
        await expect(
          page.getByRole("link", { name: /^Obrat pro registraci k DPH/ }),
        ).toHaveAttribute("href", /^\/reports\/vat-threshold/);
      }
      await page.goto("/dashboard");
      await expect(page.getByRole("button", { name: "Rychle vytvořit" })).toBeVisible();
      await page.keyboard.press("p");
      const hints = page.getByRole("status", { name: "Klávesové zkratky" });
      await expect(hints).toBeVisible();
      await expect(hints.getByText("Přiznání a hlášení k DPH")).toHaveCount(czech);
      await page.keyboard.press("ControlOrMeta+k");
      const palette = page.getByRole("dialog", { name: "Rozcestník" });
      await expect(palette.getByRole("option", { name: /^Statistiky/ }).first()).toBeVisible();
      for (const name of [/^Přiznání a hlášení k DPH/, /^Tržby EET/]) {
        await expect(palette.getByRole("option", { name })).toHaveCount(czech);
      }

      await page.goto("/settings");
      const directory = page.getByRole("navigation", { name: "Nastavení firmy" });
      await expect(directory.locator('a[href="/settings/exchange-rates"]')).toBeVisible();
      await expect(directory.locator('a[href="/settings/vat-filing-profile"]')).toHaveCount(czech);
      await expect(directory.locator('a[href="/settings/reports"]')).toBeVisible();
      await expect(directory.locator('a[href="/settings/eet"]')).toHaveCount(czech);
      await expect(directory.locator('a[href="/settings/taxes/profile"]')).toHaveCount(czech);

      await page.goto("/settings/documents");
      const settings = page.getByRole("dialog");
      await expect(settings.locator("#currency")).toHaveValue(currency);
      await expect(settings.locator("#registry_updates")).toHaveCount(czech);
      await expect(settings.locator('a[href="/settings/exchange-rates"]').first()).toBeVisible();

      await page.goto("/settings/appearance?tab=options");
      await expect(page.locator("#domestic")).toBeVisible();
      await expect(page.locator("#qr")).toBeVisible();
      await expect(page.getByRole("heading", { name: "Zpráva pro příjemce platby" })).toHaveCount(
        czech,
      );
      await expect(page.getByText("Tiskne se na faktury v eurech placené na IBAN.")).toHaveCount(
        1 - czech,
      );

      await page.goto("/contacts/create");
      await expect(page.locator("#s-country")).toHaveValue(country);
      await expect(page.locator("#ares-lookup")).toHaveCount(czech);
      const slovak = country === "SK";
      const german = country === "DE";
      await expect(
        page.getByLabel(czech || slovak ? "IČO" : "Registrační číslo", { exact: true }),
      ).toBeVisible();
      await expect(page.getByLabel(czech ? "DIČ" : "ID pro DPH", { exact: true })).toBeVisible();
      const localTaxId = page.locator(
        slovak
          ? "#s-identities-sk-dic"
          : german
            ? "#s-identities-de-tax-number"
            : "#s-identities-local-tax-number",
      );
      await expect(localTaxId).toHaveCount(1 - czech);
      if (!czech) {
        await expect(localTaxId).toHaveAccessibleName(
          slovak ? "SK DIČ" : german ? "Steuernummer" : "Místní daňové číslo",
        );
        await localTaxId.fill("0012345678");
      }
      await page.locator("#s-country").selectOption("CZ");
      await expect(page.getByLabel("IČO", { exact: true })).toBeVisible();
      await expect(page.getByLabel("DIČ", { exact: true })).toBeVisible();
      await expect(localTaxId).toHaveCount(0);
      await expect(page.locator("#ares-lookup")).toHaveCount(czech);
      if (!czech) {
        await page.locator("#s-country").selectOption(country);
        await expect(localTaxId).toHaveValue("");
      }

      await page.goto("/invoices/create");
      await expect(page.locator("#currency")).toHaveValue(currency);
      await page.getByRole("button", { name: "Další možnosti", exact: true }).click();
      await expect(page.locator("#language")).toBeVisible();
      await expect(page.locator('label[for="payment_reference"]')).toHaveText(
        czech ? "Variabilní symbol" : "Reference platby",
      );
      if (!czech) await expect(page.locator("#payment_reference")).toHaveValue("");
      await expect(page.locator('label[for="order"]')).toHaveText(
        german ? "Reference odběratele" : "Číslo objednávky",
      );

      await page.goto("/settings/reports");
      await expect(page.locator("#goal_basis")).toBeVisible();
      await expect(page.locator("#vat_turnover_limit")).toHaveCount(czech);
      await expect(page.locator("#business_start_year")).toHaveCount(german ? 1 : 0);

      await page.goto("/exports");
      await expect(page.locator('a[href="/reports/accounting"]')).toHaveCount(german ? 1 : 0);

      await page.evaluate(() => localStorage.setItem("language", "en"));
      await page.goto("/contacts/create");
      await expect(page.getByLabel("Registration number", { exact: true })).toBeVisible();
      await expect(page.getByLabel("VAT ID", { exact: true })).toBeVisible();
      if (czech) await expect(localTaxId).toHaveCount(0);
      else
        await expect(localTaxId).toHaveAccessibleName(
          slovak ? "Slovak tax ID" : german ? "Tax number (Steuernummer)" : "Local tax ID",
        );
      await expect(page.locator("#ares-lookup")).toHaveCount(czech);
    } finally {
      await page.context().close();
      await company.request.dispose();
    }
  });
}

for (const [country, city, zip, amount] of [
  ["PT", "Lisboa", "1100-148", /125,00\s*€/],
  ["SK", "Bratislava", "811 01", /125,00\s*€/],
  ["GB", "London", "SW1A 1AA", /125,00\s*£/],
  ["US", "Boston", "02108", /125,00\s*(?:US)?\$/],
] as const) {
  test(`${country} invoices and expense vouchers use the company's defaults in a Czech UI`, async ({
    browser,
  }) => {
    const company = await createAccount(`Studio ${city}`, { country });
    const page = await pageFor(browser, company);
    try {
      await page.goto("/dashboard");
      await page.evaluate(() => localStorage.setItem("language", "cs"));
      const customer = await createContact(company.request, {
        name: `${city} Books`,
        country,
        city,
        zip,
      });
      await page.goto("/invoices/create");
      await page.getByRole("combobox", { name: "Odběratel" }).fill(customer.name);
      await page.getByRole("option", { name: /Books/ }).click();
      await page.getByRole("textbox", { name: "Popis" }).fill("Design");
      await page.getByRole("textbox", { name: "Cena za MJ" }).fill("125");
      await page.getByRole("button", { name: "Vytvořit fakturu", exact: true }).click();
      await expect(page).toHaveURL(/\/invoices\/\d+$/);
      const path = new URL(page.url()).pathname;
      await expect(page.getByText(amount).first()).toBeVisible();
      await page.getByRole("button", { name: "Více", exact: true }).click();
      await expect(page.getByRole("menuitem", { name: "Stáhnout Peppol UBL" })).toBeVisible();
      for (const format of ["ISDOC", "XRechnung", "ZUGFeRD"]) {
        await expect(page.getByRole("menuitem", { name: `Stáhnout ${format}` })).toHaveCount(0);
      }
      await page.keyboard.press("Escape");
      await expect(page.getByRole("menu")).toBeHidden();
      await page.getByRole("button", { name: "Dodací list" }).click();
      const print = page.getByRole("dialog");
      await expect(print.getByRole("heading", { name: /^Delivery note/ })).toBeVisible();
      await expect(print.getByText("Registration number: 12345678")).toBeVisible();
      await expect(print.getByText(/125\.00/).first()).toBeVisible();
      await page.goto(path + "?dialog=payment");
      await page.getByRole("button", { name: /Zaplacena dnes|Zaznamenat platbu/ }).click();
      await expect(page).toHaveURL(path);
      await expect(page.getByText(/Zaplacena \d/)).toBeVisible();

      const expense = await createExpense(company.request, {
        price: "125",
        payment_method: "cash",
      });
      const cash = (await ledgerAccounts(company.request)).find((a) => a.kind === "cash")!;
      await recordExpensePayment(company.request, expense.id, {
        amount: "125",
        bank_account_id: cash.id,
      });
      await page.goto(`/expenses/${expense.id}`);
      await page.getByRole("button", { name: "Výdajový doklad" }).click();
      await expect(print.getByRole("heading", { name: /^Cash payment voucher/ })).toHaveCount(2);
      await expect(print.getByText(/One hundred twenty-five/)).toHaveCount(2);
    } finally {
      await page.context().close();
      await company.request.dispose();
    }
  });
}

test("a German company without a tax number issues invoices with a warning and no e-invoices", async ({
  browser,
}) => {
  const company = await createAccount("Studio Berlin", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    await page.goto("/dashboard");
    await page.evaluate(() => localStorage.setItem("language", "cs"));
    const customer = await createContact(company.request, {
      name: "Berlin Books",
      country: "DE",
      city: "Berlin",
      zip: "10115",
    });
    const issueText =
      "Doklad se vystaví bez Steuernummer nebo ID pro DPH, takže nemusí splňovat § 34a UStDV a nepůjde stáhnout jako e-faktura.";
    const vatIdIssueText =
      "Doklad se vystaví bez Steuernummer nebo ID pro DPH, takže nemusí splňovat § 14 UStG a nepůjde stáhnout jako e-faktura.";
    const anyIssueText = /^Doklad se vystaví bez Steuernummer/;
    const issueWarning = page.getByText(issueText);
    const anyIssueWarning = page.getByText(anyIssueText);
    const createInvoice = async ({ warning }: { warning: Locator | null }) => {
      await page.goto("/invoices/create");
      await page.getByRole("combobox", { name: "Odběratel" }).fill(customer.name);
      await page.getByRole("option", { name: /Books/ }).click();
      await page.getByRole("textbox", { name: "Popis" }).fill("Design");
      await page.getByRole("textbox", { name: "Cena za MJ" }).fill("125");
      if (warning) await expect(warning).toBeVisible();
      else await expect(anyIssueWarning).toHaveCount(0);
      await page.getByRole("button", { name: "Vytvořit fakturu", exact: true }).click();
      await expect(page).toHaveURL(/\/invoices\/\d+$/);
    };
    const eInvoiceReason = page.getByText(
      "Pro e-faktury doplňte Steuernummer nebo ID pro DPH v nastavení firmy.",
    );
    await createInvoice({ warning: issueWarning });
    const issuedWithout = new URL(page.url()).pathname;
    await page.getByRole("button", { name: "Více", exact: true }).click();
    await expect(
      page.getByText(
        "Tato faktura byla vystavena bez Steuernummer nebo ID pro DPH, takže z ní nejde udělat e-fakturu. Doplňte Steuernummer nebo ID pro DPH, aby faktury, které vystavíte odteď, už e-fakturou být mohly.",
      ),
    ).toBeVisible();
    for (const format of ["XRechnung", "ZUGFeRD"]) {
      await expect(page.getByRole("menuitem", { name: `Stáhnout ${format}` })).toBeDisabled();
    }
    await page.getByRole("menuitem", { name: "Stáhnout XRechnung" }).click({ force: true });
    await expect(page.getByRole("dialog", { name: /XRechnung/ })).toHaveCount(0);
    await expect(page.getByRole("menuitem", { name: "Otevřít nastavení firmy" })).toHaveAttribute(
      "href",
      /\/settings\/company$/,
    );
    await page.keyboard.press("Escape");
    await page.goto("/exports/create?kind=invoices");
    await expect(page.getByRole("radio", { name: "XRechnung (ZIP)" })).toBeDisabled();
    await expect(eInvoiceReason).toBeVisible();
    await page.goto("/invoices/create?proforma=true");
    await expect(issueWarning).toBeVisible();
    await page.getByRole("button", { name: "Faktura k úpravě" }).click();
    await expect(anyIssueWarning).toHaveCount(0);
    await page.getByRole("button", { name: "Daňový doklad" }).click();
    await expect(anyIssueWarning).toHaveCount(0);
    const proforma = await createInvoiceRecord(company.request, {
      contact_id: customer.id,
      document_type: "proforma",
      proforma_followup: "final_invoice_paid",
    });
    await page.goto(`/invoices/${proforma.id}?dialog=payment`);
    const payment = page.getByRole("dialog");
    await expect(payment.getByText(issueText)).toBeVisible();
    await payment.getByRole("button", { name: "Faktura k úpravě" }).click();
    await expect(payment.getByText(anyIssueText)).toHaveCount(0);
    await payment.getByRole("button", { name: "Daňový doklad" }).click();
    await expect(payment.getByText(anyIssueText)).toHaveCount(0);
    await payment.getByRole("button", { name: "Zaplacená faktura" }).click();
    await expect(payment.getByText(issueText)).toBeVisible();
    await payment.getByRole("textbox", { name: "Zaplacená částka" }).fill("1");
    await expect(payment.getByText(anyIssueText)).toHaveCount(0);
    await expect(
      payment.getByRole("switch", { name: "Označit fakturu jako zaplacenou" }),
    ).not.toBeChecked();
    await payment.getByRole("textbox", { name: "Zaplacená částka" }).fill("-100000");
    await expect(payment.getByText(anyIssueText)).toHaveCount(0);
    await payment.getByRole("textbox", { name: "Zaplacená částka" }).fill("100000");
    await expect(payment.getByText(issueText)).toBeVisible();
    await expect(
      payment.getByRole("switch", { name: "Označit fakturu jako zaplacenou" }),
    ).toBeChecked();
    await page.keyboard.press("Escape");
    const invoiceNumber = (await invoiceOf(company.request, Number(issuedWithout.split("/").pop())))
      .number;
    await page.goto(`/invoices?q=${encodeURIComponent(customer.name)}`);
    const select = (number: string | null) =>
      page.getByRole("checkbox", { name: `Vybrat ${number} pro hromadnou akci` }).click();
    const bulkPay = page.getByRole("dialog", { name: "Označit jako zaplacené" });
    await select(invoiceNumber);
    await page.getByRole("toolbar").getByRole("button", { name: "Zaplaceno" }).click();
    await expect(bulkPay.getByText("Při hromadném zadání plateb")).toBeVisible();
    await expect(bulkPay.getByText(anyIssueText)).toHaveCount(0);
    await page.keyboard.press("Escape");
    await select(proforma.number);
    await page.getByRole("toolbar").getByRole("button", { name: "Zaplaceno" }).click();
    await expect(bulkPay.getByText(issueText)).toBeVisible();
    await page.keyboard.press("Escape");
    const taxProforma = await createInvoiceRecord(company.request, {
      contact_id: customer.id,
      document_type: "proforma",
      proforma_followup: "tax_document",
    });
    const issuedAdvance = await createInvoiceRecord(company.request, {
      contact_id: customer.id,
      document_type: "proforma",
      proforma_followup: "tax_document",
    });
    await page.goto(`/invoices/${taxProforma.id}`);
    await page.getByRole("button", { name: "Více", exact: true }).click();
    await page.getByRole("menuitem", { name: "Zaplacena dnes" }).click();
    await expect
      .poll(async () => (await invoiceOf(company.request, taxProforma.id)).status)
      .toBe("paid");
    await expect(page.getByRole("alertdialog")).toHaveCount(0);
    await page.goto(`/invoices/${proforma.id}`);
    await page.getByRole("button", { name: "Více", exact: true }).click();
    await page.getByRole("menuitem", { name: "Zaplacena dnes" }).click();
    const payTodayConfirmation = page.getByRole("alertdialog", {
      name: "Označit jako zaplacenou a vystavit fakturu?",
    });
    await expect(payTodayConfirmation.getByText(issueText)).toBeVisible();
    await payTodayConfirmation
      .getByRole("button", { name: "Označit jako zaplacenou a vystavit" })
      .click();
    await expect(payTodayConfirmation).toHaveCount(0);
    await expect
      .poll(async () => (await invoiceOf(company.request, proforma.id)).status)
      .toBe("paid");
    const warning = page.getByText(
      "Faktury vystavit můžete, ale bez Steuernummer nebo ID pro DPH nemusí splňovat § 34a UStDV. E-faktury jako XRechnung a ZUGFeRD budou k dispozici u faktur, které vystavíte po doplnění jednoho z nich.",
    );
    await page.goto("/invoices/create");
    await expect(warning).toBeVisible();
    await expect(
      page.getByText("Chybí Steuernummer nebo ID pro DPH", { exact: true }),
    ).toBeVisible();
    await expect(page.getByRole("textbox", { name: "Reference odběratele" })).toBeVisible();
    const draft = await createInvoiceRecord(company.request, {
      contact_id: customer.id,
      draft: true,
    });
    await page.goto(`/invoices/${draft.id}/edit`);
    await expect(warning).toBeVisible();
    await expect(issueWarning).toBeVisible();
    await expect(page.getByRole("link", { name: "Otevřít nastavení firmy" })).toHaveAttribute(
      "href",
      /\/settings\/company$/,
    );
    await page.goto("/generators?recurring=true");
    await expect(warning).toBeVisible();
    await page.goto("/generators/create?recurring=true");
    await expect(warning).toBeVisible();
    for (const [documentType, warned] of [
      ["invoice", true],
      ["proforma", false],
    ] as const) {
      const template = await createGenerator(company.request, {
        name: unique("Template"),
        contact_id: customer.id,
        document_type: documentType,
        recurring: false,
        lines: [line(800, "Design")],
      });
      await page.goto(`/generators/${template.id}`);
      await page.getByRole("button", { name: "Vystavit fakturu" }).click();
      const confirmation = page.getByRole("alertdialog");
      await expect(confirmation.getByText(/Faktura se vystaví hned s dnešním datem/)).toBeVisible();
      await expect(warning).toHaveCount(0);
      await expect(confirmation.getByText(issueText)).toHaveCount(warned ? 1 : 0);
      await page.keyboard.press("Escape");
    }
    const email = `${unique("reader").replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
    const { token } = await invite(company.request, { email, role: "read" });
    const reader = await acceptInvitation(token, {
      email,
      name: "Reader",
      password: "reader-password-123",
    });
    const readerPage = await pageFor(browser, { email, request: reader });
    try {
      await readerPage.goto("/generators?recurring=true");
      await expect(
        readerPage.getByText(
          "You can issue invoices, but without the Steuernummer or VAT ID they may not meet § 34a UStDV. E-invoices such as XRechnung and ZUGFeRD become available for invoices issued after someone who can edit company settings adds one.",
        ),
      ).toBeVisible();
      await expect(readerPage.getByRole("link", { name: "Open company settings" })).toHaveCount(0);
    } finally {
      await readerPage.context().close();
      await reader.dispose();
    }
    await updateCompany(company.request, { vat_mode: "vat_payer" });
    await createInvoice({ warning: page.getByText(vatIdIssueText) });
    await page.goto("/invoices/create");
    await expect(
      page.getByText(
        "Faktury vystavit můžete, ale bez Steuernummer nebo ID pro DPH nemusí splňovat § 14 UStG. E-faktury jako XRechnung a ZUGFeRD budou k dispozici u faktur, které vystavíte po doplnění jednoho z nich.",
      ),
    ).toBeVisible();
    await expect(
      page.getByText("Chybí Steuernummer nebo ID pro DPH", { exact: true }),
    ).toBeVisible();
    await page.goto("/invoices/create?proforma=true");
    await page.getByRole("button", { name: "Daňový doklad" }).click();
    await expect(page.getByText(vatIdIssueText)).toBeVisible();
    await page.goto(`/invoices/${issuedAdvance.id}/edit`);
    await expect(page.getByText(vatIdIssueText)).toBeVisible();
    const advance = await createInvoiceRecord(company.request, {
      contact_id: customer.id,
      document_type: "proforma",
      proforma_followup: "none",
      lines: [line("1000", "Design", { vat_rate: "19" })],
    });
    await recordInvoicePayment(company.request, advance.id, { amount: "500", mark_as_paid: false });
    await page.goto(`/invoices/${advance.id}`);
    await page.getByRole("button", { name: "Vystavit daňový doklad", exact: true }).click();
    await expect(page.getByRole("alertdialog").getByText(vatIdIssueText)).toBeVisible();
    await page.keyboard.press("Escape");
    await updateCompany(company.request, {
      vat_mode: "non_vat_payer",
      identities: [{ type: "de-tax-number", code: "21/815/08150" }],
    });
    await page.goto(`/invoices/${draft.id}/edit`);
    await expect(page.getByRole("heading", { name: "Koncept faktury" })).toBeVisible();
    await expect(warning).toHaveCount(0);
    await expect(issueWarning).toHaveCount(0);
    await page.goto("/exports/create?kind=invoices");
    await expect(page.getByRole("radio", { name: "XRechnung (ZIP)" })).toBeEnabled();
    await expect(eInvoiceReason).toHaveCount(0);
    await page.goto(issuedWithout);
    await page.getByRole("button", { name: "Více", exact: true }).click();
    await expect(
      page.getByText(
        "Tato faktura byla vystavena bez Steuernummer nebo ID pro DPH, takže z ní nejde udělat e-fakturu. Faktury, které vystavíte odteď, už e-fakturou být můžou.",
        { exact: true },
      ),
    ).toBeVisible();
    await expect(page.getByRole("menuitem", { name: "Stáhnout XRechnung" })).toBeDisabled();
    await expect(page.getByRole("menuitem", { name: "Otevřít nastavení firmy" })).toHaveCount(0);
    await page.keyboard.press("Escape");
    await createInvoice({ warning: null });
    const path = new URL(page.url()).pathname;
    await page.getByRole("button", { name: "Více", exact: true }).click();
    await expect(page.getByRole("menuitem", { name: "Stáhnout ZUGFeRD" })).toBeEnabled();
    await expect(page.getByText(/byla vystavena bez Steuernummer/)).toHaveCount(0);
    await page.getByRole("menuitem", { name: "Stáhnout XRechnung" }).click();
    const refusal = page.getByRole("dialog", { name: "XRechnung potřebuje ještě pár údajů" });
    const onInvoice = refusal.locator("section").filter({ hasText: "Na faktuře" });
    await expect(onInvoice).toContainText("Reference odběratele");
    await expect(onInvoice).toContainText(
      "Číslo objednávky odběratele, u úřadů jejich Leitweg-ID.",
    );
    await expect(onInvoice.getByRole("link", { name: "Upravit fakturu" })).toHaveAttribute(
      "href",
      new RegExp(`${path}/edit$`),
    );
    await expect(
      refusal
        .locator("section")
        .filter({ hasText: "V nastavení firmy" })
        .getByRole("link", { name: "Nastavení firmy" }),
    ).toHaveAttribute("href", /\/settings\/company$/);
    await expect(
      refusal
        .locator("section")
        .filter({ hasText: "V kontaktu odběratele" })
        .getByRole("link", { name: "Upravit kontakt" }),
    ).toHaveAttribute("href", new RegExp(`/contacts/${customer.id}/edit$`));
    await refusal.getByRole("button", { name: "Zavřít" }).click();
    await expect(refusal).toHaveCount(0);
    await page.getByRole("button", { name: "Dodací list" }).click();
    const print = page.getByRole("dialog");
    await expect(print.getByRole("heading", { name: /^Lieferschein/ })).toBeVisible();
    await expect(print.getByText("Steuernummer: 21/815/08150")).toBeVisible();
    const issued = await invoiceOf(company.request, Number(path.split("/").pop()));
    const visitor = await browser.newContext({ storageState: { cookies: [], origins: [] } });
    try {
      const shared = await visitor.newPage();
      await shared.goto(`/public/invoices/${issued.token}`);
      await expect(shared.getByRole("link", { name: "Download", exact: true })).toBeVisible();
      await expect(shared.getByRole("link", { name: "XRechnung" })).toHaveCount(0);
    } finally {
      await visitor.close();
    }
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("a German interface labels a contact's identifiers by the contact's country", async ({
  browser,
}) => {
  const company = await createAccount("Studio Praha", { country: "CZ" });
  const page = await pageFor(browser, company);
  try {
    await page.goto("/dashboard");
    await page.evaluate(() => localStorage.setItem("language", "de-DE"));
    await page.goto("/contacts/create");
    await expect(page.locator("html")).toHaveAttribute("lang", "de-DE");
    await expect(page.getByLabel("IČO", { exact: true })).toBeVisible();
    await expect(page.getByLabel("DIČ", { exact: true })).toBeVisible();
    await page.locator("#s-country").selectOption("DE");
    await expect(page.getByLabel("Registernummer", { exact: true })).toBeVisible();
    await expect(page.getByLabel("USt-IdNr.", { exact: true })).toBeVisible();
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});
