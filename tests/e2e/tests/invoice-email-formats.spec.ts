import { expect, test } from "../fixtures/test";
import { createAccount, pageFor } from "../fixtures/accounts";
import { updateEmailSettings } from "../fixtures/emails";
import { inDays, uniqueEmail } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createInvoice } from "../fixtures/invoices";
import { settledMails } from "../fixtures/mail";

test("a German invoice can override a recipient's XRechnung preference for one email", async ({
  browser,
}) => {
  const company = await createAccount("Berlin", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    await updateEmailSettings(company.request, { invoice_pdf_attachments: "attach" });
    const email = uniqueEmail("berlin");
    const customer = await createContact(company.request, {
      email,
      country: "DE",
      identities: [],
      zip: "10115",
      city: "Berlin",
    });
    await page.goto("/dashboard");
    await page.evaluate(() => localStorage.setItem("language", "en"));
    await page.goto(`/contacts/${customer.id}/edit`);
    await page.getByRole("button", { name: "More options" }).click();
    const attachment = page.getByLabel("Invoice attachment", { exact: true });
    await attachment.selectOption("xrechnung");
    await page.getByRole("button", { name: "Save contact" }).click();
    await expect(page).toHaveURL(new RegExp("/contacts/" + customer.id + "$"));
    const inv = await createInvoice(company.request, {
      contact_id: customer.id,
      currency: "EUR",
      order_number: "DE-123",
    });
    await page.goto(`/invoices/${inv.id}?dialog=email`);
    await expect(attachment).toHaveValue("xrechnung");
    const message = page.getByLabel("Message");
    await message.fill("Please see your invoice.");
    await attachment.selectOption("");
    await message.fill("Please see your invoice. #link#");
    await expect(attachment).toHaveValue("xrechnung");
    await attachment.selectOption("pdf");
    await page.getByLabel("Basis for PDF delivery").selectOption("exception");
    await page.getByRole("checkbox", { name: "All recipients agreed to PDF delivery" }).check();
    await page.getByRole("button", { name: "Send email", exact: true }).click();
    await expect(page.getByText("Sent by email")).toBeVisible();
    const mails = await settledMails(email, (items) => items.length > 0);
    expect(mails).toHaveLength(1);
    expect(mails[0]?.attachments).toHaveLength(1);
    expect(mails[0]?.attachments[0]?.filename).toMatch(/\.pdf$/);
    await page.goto(`/contacts/${customer.id}/edit`);
    await page.getByRole("button", { name: "More options" }).click();
    await expect(attachment).toHaveValue("xrechnung");
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("the email draft shows both missing XRechnung fields without losing the recipient", async ({
  browser,
}) => {
  const company = await createAccount("Berlin", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    const customer = await createContact(company.request, {
      country: "DE",
      identities: [],
      zip: "10115",
      city: "Berlin",
    });
    const invoice = await createInvoice(company.request, {
      contact_id: customer.id,
      currency: "EUR",
    });
    await page.goto("/dashboard");
    await page.evaluate(() => localStorage.setItem("language", "en"));
    await page.goto(`/invoices/${invoice.id}?dialog=email`);
    const recipient = page.getByLabel("Recipient email");
    const email = uniqueEmail("berlin");
    await recipient.fill(email);
    const attachment = page.getByLabel("Invoice attachment", { exact: true });
    await attachment.selectOption("xrechnung");
    await page.getByRole("button", { name: "Send email", exact: true }).click();
    await expect(attachment).toHaveAccessibleDescription(/Customer’s email.*Buyer reference/);
    await expect(recipient).toHaveValue(email);
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("removing a private link restores the disabled attachment setting", async ({ browser }) => {
  const company = await createAccount("Berlin", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    await updateEmailSettings(company.request, { invoice_pdf_attachments: "disabled" });
    const email = uniqueEmail("no-attachment");
    const customer = await createContact(company.request, {
      email,
      country: "DE",
      identities: [],
      zip: "10115",
      city: "Berlin",
      invoice_email_format: "xrechnung",
    });
    const invoice = await createInvoice(company.request, {
      contact_id: customer.id,
      currency: "EUR",
    });
    await page.goto("/dashboard");
    await page.evaluate(() => localStorage.setItem("language", "en"));
    await page.goto(`/invoices/${invoice.id}?dialog=email`);
    const attachment = page.getByLabel("Invoice attachment", { exact: true });
    await expect(attachment).toHaveValue("xrechnung");
    await expect(attachment.getByRole("option", { name: "No attachment" })).toHaveCount(0);
    await page.getByLabel("Message").fill("Thank you.");
    await expect(attachment).toHaveValue("");
    await page.getByRole("button", { name: "Send email", exact: true }).click();
    await expect(page.getByText("Sent by email")).toBeVisible();
    const mails = await settledMails(email, (items) => items.length > 0);
    expect(mails).toHaveLength(1);
    expect(mails[0]?.attachments).toHaveLength(0);
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("German proforma reminders and thank-you emails only offer PDF", async ({ browser }) => {
  const company = await createAccount("Berlin", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    await updateEmailSettings(company.request, { invoice_pdf_attachments: "attach" });
    const email = uniqueEmail("proforma");
    const customer = await createContact(company.request, {
      email,
      country: "DE",
      identities: [],
      zip: "10115",
      city: "Berlin",
      invoice_email_format: "xrechnung",
      federal_recipient: true,
    });
    const proforma = await createInvoice(company.request, {
      contact_id: customer.id,
      currency: "EUR",
      document_type: "proforma",
      proforma_followup: "none",
      issued_on: inDays(-30),
      due: 7,
    });
    await page.goto("/dashboard");
    await page.evaluate(() => localStorage.setItem("language", "en"));
    const path = `/invoices/${proforma.id}`;
    const pdf = page.getByRole("checkbox", { name: "Attach PDF" });
    const picker = page.getByLabel("Invoice attachment", { exact: true });
    await page.goto(path);
    await page.getByRole("button", { name: "Overdue reminder" }).click();
    await expect(page.getByRole("button", { name: "Send reminder" })).toBeEnabled();
    await expect(picker).toHaveCount(0);
    await expect(pdf).toBeVisible();
    await page.goto(`${path}?dialog=email&email_kind=due_date_reminder`);
    await expect(page.getByRole("button", { name: "Send reminder" })).toBeEnabled();
    await expect(pdf).toBeVisible();
    await page.goto(`${path}?dialog=email&email_kind=thank_you`);
    await expect(page.getByRole("button", { name: "Send thanks" })).toBeEnabled();
    await expect(pdf).toBeVisible();
    await expect(picker).toHaveCount(0);
    await page.goto(`${path}?dialog=email&email_kind=invoice`);
    await expect(pdf).toBeChecked();
    await page.getByRole("button", { name: "Send email", exact: true }).click();
    await expect(page.getByText("Sent by email")).toBeVisible();
    const mails = await settledMails(email, (items) => items.length > 0);
    expect(mails).toHaveLength(1);
    expect(mails[0]?.attachments).toHaveLength(1);
    expect(mails[0]?.attachments[0]?.filename).toMatch(/\.pdf$/);
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});

test("the German owner downloads the archive for the company on the exports page", async ({
  browser,
}) => {
  const company = await createAccount("Berlin", { country: "DE" });
  const page = await pageFor(browser, company);
  try {
    await page.goto("/dashboard");
    await page.evaluate(() => localStorage.setItem("language", "en"));
    await page.goto("/exports");
    const downloading = page.waitForEvent("download");
    await page.getByRole("link", { name: "Document archive and history (ZIP)" }).click();
    const file = await downloading;
    expect(file.suggestedFilename()).toBe("document-archive.zip");
    expect(await file.failure()).toBeNull();
  } finally {
    await page.context().close();
    await company.request.dispose();
  }
});
