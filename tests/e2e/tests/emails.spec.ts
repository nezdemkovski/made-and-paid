import { expect, test } from "../fixtures/test";
import { createAccount } from "../fixtures/accounts";
import type { APIRequestContext } from "@playwright/test";

import { app, inDays, unique, uniqueEmail } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { emailDraftOf, sendEmail } from "../fixtures/emails";
import { createInvoice, invoiceOf } from "../fixtures/invoices";
import { settledMails } from "../fixtures/mail";

const CLIENT_EMAIL = uniqueEmail("klient");
const COPY_EMAIL = uniqueEmail("ucetni");

const day = inDays;

const customer = (request: APIRequestContext, email = CLIENT_EMAIL) =>
  createContact(request, {
    name: unique("Klient s emailem"),
    email,
    email_copy: COPY_EMAIL,
  });

const invoiceFor = async (request: APIRequestContext, issued_on = day(), due = 14) => {
  const contact = await customer(request);
  return createInvoice(request, {
    contact_id: contact.id,
    issued_on,
    due,
    price: "1500",
    name: "Konzultace",
  });
};

const mailsAbout = async (text: string, expected = true) =>
  (
    await settledMails(
      CLIENT_EMAIL,
      (items) => !expected || items.some((m) => m.subject.includes(text)),
    )
  ).filter((m) => m.subject.includes(text) && m.to.includes(CLIENT_EMAIL));

test.describe("sending invoices by email", () => {
  test("sends an invoice from the send dialog", async ({ page, request }) => {
    const invoice = await invoiceFor(request);
    await page.goto(`/invoices/${invoice.id}`);

    await page.getByRole("button", { name: "Send by email" }).click();
    await expect(
      page.getByRole("heading", { name: `Send invoice ${invoice.number}` }),
    ).toBeVisible();
    await expect(page.getByLabel("Recipient email")).toHaveValue(CLIENT_EMAIL);
    await expect(page.getByLabel("Cc")).toHaveValue(COPY_EMAIL);
    const attachPdf = page.getByRole("checkbox", { name: "Attach PDF" });
    await expect(page.getByText("Your customer gets the PDF.")).toBeVisible();
    await expect(attachPdf).toBeChecked();
    await expect(attachPdf).toBeDisabled();
    await page.getByRole("button", { name: "Send email" }).click();

    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
    await expect(page.getByText("Sent by email")).toBeVisible();
    const received = await mailsAbout(invoice.number!);
    expect(received).toHaveLength(1);
    const [mail] = received;
    expect(mail.from).toBe("hello@example.com");
    expect((await invoiceOf(request, invoice.id)).status).toBe("sent");
    expect(mail?.subject).toBe(`Faktura č. ${invoice.number}`);
    expect(mail?.to).toEqual([CLIENT_EMAIL]);
    expect(mail?.cc).toEqual([COPY_EMAIL]);
    expect(mail?.text).toContain("PDF v příloze");
    expect(mail?.text).not.toContain(invoice.token);
    expect(mail?.attachments).toHaveLength(1);
  });

  test("marks an invoice as sent without an email", async ({ page, request }) => {
    const invoice = await invoiceFor(request);
    await page.goto(`/invoices/${invoice.id}?dialog=email`);

    await page.getByRole("button", { name: "Only mark as sent" }).click();

    await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
    const detail = await invoiceOf(request, invoice.id);
    expect(detail.status).toBe("sent");
    expect(await mailsAbout(invoice.number!, false)).toHaveLength(0);
  });

  test("attaches the invoice PDF", async ({ request }) => {
    const invoice = await invoiceFor(request);
    const draft = await emailDraftOf(request, "invoices", invoice.id);

    await sendEmail(request, "invoices", invoice.id, {
      ...draft,
      kind: "invoice",
      attach_pdf: true,
    });

    const [mail] = await mailsAbout(invoice.number!);
    const { slug } = (await app(request).props("/settings/appearance")) as { slug: string };
    expect(mail?.attachments).toEqual([
      expect.objectContaining({
        filename: `${slug}-${invoice.number}.pdf`,
        contentType: "application/pdf",
      }),
    ]);
  });

  test("offers an overdue reminder for an overdue invoice", async ({ page, request }) => {
    const invoice = await invoiceFor(request, day(-30), 7);
    await page.goto(`/invoices/${invoice.id}`);

    await page.getByRole("button", { name: "Overdue reminder" }).click();
    await expect(page.getByLabel("Subject")).toHaveValue("[PO SPLATNOSTI] Faktura č. #no#");
    await page.getByRole("button", { name: "Send reminder" }).click();

    await expect(page.getByText("Overdue reminder sent")).toBeVisible();
    const [mail] = await mailsAbout(invoice.number!);
    expect(mail?.subject).toBe(`[PO SPLATNOSTI] Faktura č. ${invoice.number}`);
  });

  test("keeps the edited email when correcting an invalid recipient", async ({ page, request }) => {
    const invoice = await invoiceFor(request);
    await page.goto(`/invoices/${invoice.id}?dialog=email`);

    const body = page.getByLabel("Message");
    const message = unique("Naše faktura");
    await body.fill(message);
    await page.getByLabel("Recipient email").fill("neplatny-email");
    await page.getByRole("button", { name: "Send email" }).click();

    await expect(page.getByText("Invalid email address")).toBeVisible();
    await expect(body).toHaveValue(message);
    await page.getByLabel("Recipient email").fill(CLIENT_EMAIL);
    await page.getByRole("button", { name: "Send email" }).click();
    await expect(page.getByText("Sent by email")).toBeVisible();
    const [mail] = await mailsAbout(invoice.number!);
    expect(mail?.text).toContain(message);
  });
});

test.describe("email settings", () => {
  test.use({
    // oxlint-disable-next-line no-empty-pattern
    storageState: async ({}, use) => {
      const { request } = await createAccount("Email texts");
      await use(await request.storageState());
      await request.dispose();
    },
  });

  test("edits an email template and loads the default back", async ({ page }) => {
    await page.goto("/settings/emails");
    await page.getByRole("link", { name: "Thank you" }).click();
    await page.getByLabel("Template language").selectOption("en");
    await expect(page).toHaveURL(/language=en/);

    await page.getByLabel("Subject").fill("Thanks for invoice #no#");
    await page.getByRole("button", { name: "Save" }).click();
    await expect(page.getByText("Email text saved")).toBeVisible();
    await expect(page.getByText("Custom text")).toBeVisible();

    await page.getByRole("button", { name: "Load the default text" }).click();
    await expect(page.getByLabel("Subject")).toHaveValue("[Paid] Invoice No. #no#");
  });

  test("lists the placeholders of the email's kind", async ({ page }) => {
    await page.goto("/settings/email-templates/estimate/edit");
    await expect(page.getByText("#expiration#", { exact: true })).toBeVisible();
    await expect(page.getByText("#payment_reference#", { exact: true })).toHaveCount(0);

    await page.goto("/settings/email-templates/invoice/edit");
    await expect(page.getByText("#payment_reference#", { exact: true })).toBeVisible();
    await expect(page.getByText("#expiration#", { exact: true })).toHaveCount(0);
  });
});
