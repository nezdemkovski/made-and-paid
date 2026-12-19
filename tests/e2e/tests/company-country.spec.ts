import { expect, test } from "../fixtures/test";
import { createExpense } from "../fixtures/expenses";
import { createContact } from "../fixtures/contacts";
import { createAccount, pageFor } from "../fixtures/accounts";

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
      await expect(
        page.getByLabel(czech || slovak ? "IČO" : "Registrační číslo", { exact: true }),
      ).toBeVisible();
      await expect(page.getByLabel(czech ? "DIČ" : "ID pro DPH", { exact: true })).toBeVisible();
      const localTaxId = page.locator(
        slovak ? "#s-identities-sk-dic" : "#s-identities-local-tax-number",
      );
      await expect(localTaxId).toHaveCount(1 - czech);
      if (!czech) {
        await expect(localTaxId).toHaveAccessibleName(slovak ? "SK DIČ" : "Místní daňové číslo");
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

      await page.goto("/settings/reports");
      await expect(page.locator("#goal_basis")).toBeVisible();
      await expect(page.locator("#vat_turnover_limit")).toHaveCount(czech);

      await page.evaluate(() => localStorage.setItem("language", "en"));
      await page.goto("/contacts/create");
      await expect(page.getByLabel("Registration number", { exact: true })).toBeVisible();
      await expect(page.getByLabel("VAT ID", { exact: true })).toBeVisible();
      if (czech) await expect(localTaxId).toHaveCount(0);
      else await expect(localTaxId).toHaveAccessibleName(slovak ? "Slovak tax ID" : "Local tax ID");
      await expect(page.locator("#ares-lookup")).toHaveCount(czech);
    } finally {
      await page.context().close();
      await company.request.dispose();
    }
  });
}

for (const [country, city, zip, amount] of [
  ["DE", "Berlin", "10115", /125,00\s*€/],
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
      await expect(page.getByRole("menuitem", { name: "Stáhnout ISDOC" })).toHaveCount(0);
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
