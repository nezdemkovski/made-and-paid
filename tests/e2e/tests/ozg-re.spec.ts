import { expect, test } from "../fixtures/test";
import { ACCOUNT_PASSWORD, createAccount, pageFor } from "../fixtures/accounts";
import { line } from "../fixtures/documents";
import { app, today, unique } from "../fixtures/app";
import { createBankAccount } from "../fixtures/bank";
import { createContact } from "../fixtures/contacts";
import { emailSettingsOf, updateEmailSettings } from "../fixtures/emails";
import { createInvoice } from "../fixtures/invoices";
import { settledMails } from "../fixtures/mail";

test("the owner configures OZG-RE and sends one XRechnung without copying the customer", async ({
  browser,
}) => {
  const company = await createAccount("Berlin", {
    country: "DE",
    name: "Atelier Spree GmbH",
    full_name: "Anna Muster",
    email: "anna@muster.example",
    phone: "+49 30 1234567",
    street: "Torstraße 12",
    city: "Berlin",
    zip: "10119",
    identities: [{ type: "de-tax-number", code: "21/815/08150" }],
  });
  const { request } = company;
  const address = unique("seller").replace(/\W/g, "").toLowerCase() + "@ozg.example";
  const page = await pageFor(browser, company);
  try {
    await createBankAccount(
      request,
      { name: "Geschäftskonto", currency: "EUR", iban: "DE89370400440532013000", is_default: true },
      ACCOUNT_PASSWORD,
    );
    const customer = await createContact(request, {
      name: "Bundesbehörde Berlin",
      country: "DE",
      identities: [],
      street: "Friedrichstraße 23",
      city: "Berlin",
      zip: "10117",
      email: "office@agency.example",
      email_copy: "copy@agency.example",
      federal_recipient: true,
    });
    const invoice = await createInvoice(request, {
      contact_id: customer.id,
      currency: "EUR",
      payment_method: "bank",
      order_number: "991-12345-73",
      name: "Beratung",
    });
    const path = `/invoices/${invoice.id}?dialog=email`;
    await page.goto("/dashboard");
    await page.evaluate(() => localStorage.setItem("language", "en"));
    await page.goto(path);
    await page.getByRole("link", { name: "Sending preferences" }).click();
    const input = page.getByLabel("OZG-RE email address");
    await input.fill(address);
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Email settings saved")).toBeVisible();
    await page.routeWebSocket("**/*", () => {});
    const url = `/invoices/${invoice.id}`;
    await page.goto(url);
    await app(request).expectOk("PUT", url, {
      contact_id: customer.id,
      issued_on: today(),
      currency: "EUR",
      payment_method: "bank",
      order_number: "991-12345-73",
      lines: [line("2345", "Beratung")],
    });
    await page.getByRole("button", { name: "Send by email" }).click();
    const dialog = page.locator("[data-slot=dialog-content]");
    await expect(dialog.getByText(/2.345[.,]00/)).toBeVisible();
    await expect(dialog.getByText("991-12345-73")).toBeVisible();
    await page.route(
      `**${url}/ozg-re`,
      async (route) => {
        const invoicePage = await app(request).page(url);
        await route.fulfill({
          headers: { "X-Inertia": "true" },
          json: {
            ...invoicePage,
            flash: {
              error: {
                code: "OZG_RE_UNCONFIRMED",
                message: "The mail server hasn’t confirmed this submission.",
              },
            },
          },
        });
      },
      { times: 1 },
    );
    await dialog.getByRole("button", { name: "Send to OZG-RE" }).click();
    await expect(dialog.getByText(/hasn’t confirmed this submission/)).toBeVisible();
    await expect(dialog.getByRole("link", { name: "Scheduled emails" })).toBeVisible();
    await expect(
      dialog.getByRole("button", { name: /Send to OZG-RE|Only mark as sent/ }),
    ).toHaveCount(0);
    await page.goto(path);
    await dialog.getByRole("button", { name: "Send to OZG-RE" }).click();
    await expect(
      page.getByText("Emailed to OZG-RE · Check acceptance in the portal"),
    ).toBeVisible();
    const messages = await settledMails(address, (items) => items.length > 0);
    expect(messages).toHaveLength(1);
    expect(messages[0]?.to).toEqual([address]);
    expect(messages[0]?.cc).toEqual([]);
    expect(messages[0]?.attachments).toEqual([
      { filename: expect.stringMatching(/\.xml$/), contentType: expect.stringContaining("xml") },
    ]);
  } finally {
    await page.context().close();
    await request.dispose();
  }
});

test("saving the sender in a stale tab preserves the new OZG-RE address", async ({ browser }) => {
  const company = await createAccount("Berlin", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    await updateEmailSettings(company.request, { ozg_re_address: "previous@ozg.example" });
    await page.goto("/dashboard");
    await page.evaluate(() => localStorage.setItem("language", "en"));
    await page.goto("/settings/emails/edit");
    const address = page.getByLabel("OZG-RE email address");
    await expect(address).toHaveValue("previous@ozg.example");
    await page.getByLabel("Sender", { exact: true }).fill("Atelier Spree");
    await updateEmailSettings(company.request, { ozg_re_address: "current@ozg.example" });
    await expect(address).toHaveValue("previous@ozg.example");
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByText("Email settings saved")).toBeVisible();
    expect(await emailSettingsOf(company.request)).toMatchObject({
      sender_name: "Atelier Spree",
      ozg_re_address: "current@ozg.example",
    });
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});
