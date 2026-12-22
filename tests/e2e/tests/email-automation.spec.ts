import { expect, test } from "../fixtures/test";

import { app, inDays, uniqueEmail } from "../fixtures/app";
import { createAccount } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { createContact, updateContact } from "../fixtures/contacts";
import { emailDraftOf, sendEmail, updateEmailSettings } from "../fixtures/emails";
import { createEstimate } from "../fixtures/estimates";
import { runJob } from "../fixtures/jobs";
import { createInvoice as storeInvoice, markInvoiceSent, payInvoice } from "../fixtures/invoices";
import { settledMails, type Mail } from "../fixtures/mail";

const CLIENT_EMAIL = uniqueEmail("robot-klient");

test.describe.configure({ mode: "serial" });

let account: Account;
let contactId: number;

const day = inDays;

const settings = (data: Record<string, unknown>) => updateEmailSettings(account.request, data);

const createInvoice = async (issued_on: string, due: number) => {
  const invoice = await storeInvoice(account.request, {
    contact_id: contactId,
    issued_on,
    due,
    price: "2000",
    name: "Servis",
  });
  return { ...invoice, number: invoice.number! };
};

const mailsAbout = async (number: string, minimum = 1) => {
  const aboutInvoice = (mail: Mail) =>
    mail.subject.includes(number) && mail.to.includes(CLIENT_EMAIL);
  const messages = await settledMails(
    CLIENT_EMAIL,
    (received) => received.filter(aboutInvoice).length >= minimum,
  );
  return messages.filter(aboutInvoice);
};

const pdfOf = (number: string | null) => [
  { filename: expect.stringContaining(`-${number}.pdf`), contentType: "application/pdf" },
];

const runRobot = async (today?: string) => {
  runJob("emails:send-reminders", today);
};

const closedWindow = () => {
  const [h, m] = new Intl.DateTimeFormat("en-GB", {
    timeZone: "Europe/Prague",
    hour: "2-digit",
    minute: "2-digit",
    hourCycle: "h23",
  })
    .format(new Date())
    .split(":")
    .map(Number);
  const minutes = h! * 60 + m!;
  return minutes >= 6 * 60 && minutes < 6 * 60 + 30
    ? { send_emails_since: "21:30", send_emails_until: "22:00" }
    : { send_emails_since: "06:00", send_emails_until: "06:30" };
};

test.beforeAll(async () => {
  account = await createAccount("Robot");
  contactId = (
    await createContact(account.request, {
      name: "Klient robota",
      email: CLIENT_EMAIL,
    })
  ).id;
});

test.afterAll(async () => {
  await account?.request.dispose();
});

test.beforeEach(async ({ context }) => {
  await context.clearCookies();
  await context.addCookies((await account.request.storageState()).cookies);
});

test("holds an email outside the sending window until sent by hand", async ({ page }) => {
  await settings({ scheduled_emails_enabled: true, ...closedWindow() });
  const invoice = await createInvoice(day(), 14);
  const draft = await emailDraftOf(account.request, "invoices", invoice.id);

  const sent = await sendEmail(account.request, "invoices", invoice.id, draft);
  const flash = await app(account.request).flashAfter(sent);
  expect(flash.toast?.code).toBe("EMAIL_SCHEDULED");
  expect(await mailsAbout(invoice.number, 0)).toHaveLength(0);

  await page.goto("/scheduled-emails");
  const row = page.getByRole("listitem").filter({ hasText: invoice.number });
  await expect(row).toBeVisible();
  await row.getByRole("button", { name: "Send now" }).click();

  await expect(page.getByRole("heading", { name: "No emails scheduled" })).toBeVisible();
  await expect(page.getByRole("link", { name: "Sending preferences" })).toHaveAttribute(
    "href",
    "/settings/emails/edit",
  );
  expect(await mailsAbout(invoice.number)).toHaveLength(1);
  await settings({ scheduled_emails_enabled: false });
});

test("sends a due-date reminder once for a sent invoice", async () => {
  await settings({ due_date_reminders: "send", due_date_reminder_days: 3 });
  const invoice = await createInvoice(day(), 2);
  await markInvoiceSent(account.request, invoice.id);

  await runRobot();
  await runRobot();

  const mails = await mailsAbout(invoice.number);
  expect(mails.map((m) => m.subject)).toEqual([`Blíží se splatnost faktury č. ${invoice.number}`]);
  await settings({ due_date_reminders: "disabled" });
});

test("repeats overdue reminders a week apart, three at most", async () => {
  await settings({ overdue_reminders: "send", overdue_reminder_days: 3, repeated_reminders: true });
  const invoice = await createInvoice(day(-30), 7);

  await runRobot();
  await runRobot();
  expect(await mailsAbout(invoice.number)).toHaveLength(1);
  await runRobot(day(7));
  await runRobot(day(14));
  await runRobot(day(21));
  await runRobot(day(28));

  const mails = await mailsAbout(invoice.number, 3);
  expect(mails).toHaveLength(3);
  expect(mails[0]?.subject).toBe(`[PO SPLATNOSTI] Faktura č. ${invoice.number}`);
  const { events } = (await app(account.request).props(`/invoices/${invoice.id}`)) as {
    events: { name: string }[];
  };
  expect(events.map((e) => e.name)).toContain("invoice_reminders_exhausted");
  await settings({ overdue_reminders: "disabled" });
});

test("thanks for a payment automatically", async () => {
  await settings({ thank_you_email: "automatic" });
  const invoice = await createInvoice(day(), 14);

  await payInvoice(account.request, invoice.id);

  const mails = await mailsAbout(invoice.number);
  expect(mails.map((m) => m.subject)).toEqual([`[Zaplacena] Faktura č. ${invoice.number}`]);
  await settings({ thank_you_email: "manual" });
});

test("thanks for a payment from the payment form", async ({ page }) => {
  const invoice = await createInvoice(day(), 14);
  await page.goto(`/invoices/${invoice.id}?dialog=payment`);

  await page.getByRole("switch", { name: "Send a thank-you email" }).click();
  await page.getByRole("button", { name: "Paid today" }).click();

  await expect(page).toHaveURL(new RegExp(`/invoices/${invoice.id}$`));
  await expect(page.getByText("The payment was recorded.")).toBeVisible();
  expect(await mailsAbout(invoice.number)).toHaveLength(1);
});

test("saves the sending window on the settings page", async ({ page }) => {
  await page.goto("/settings/emails/edit");

  await page.getByRole("switch", { name: "Set a time window for sending emails" }).click();
  await page.getByLabel("Start sending").selectOption("08:00");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Email settings saved")).toBeVisible();
  await expect(page.getByText(/^8:00 – /)).toBeVisible();

  await page.goto("/settings/emails/edit");
  await expect(page.getByLabel("Start sending")).toHaveValue("08:00");
  await expect(page.getByText("Emails with #link# always include attachments")).toBeVisible();
  await settings({ scheduled_emails_enabled: false });
});

test("delivers contact-specific text, PDFs and reminders despite opposite account defaults", async () => {
  const request = account.request;
  const email = uniqueEmail("overrides");
  await settings({
    scheduled_emails_enabled: false,
    invoice_pdf_attachments: "attach",
    estimate_pdf_attachments: "dont_attach",
    due_date_reminders: "dont_send",
    overdue_reminders: "dont_send",
    due_date_reminder_days: 3,
    overdue_reminder_days: 3,
  });
  const contact = await createContact(request, {
    email,
    custom_email_text: "Invoice #no#",
    custom_estimate_email_text: "Offer #no#",
    due_date_reminder_email_text: "Due #no#",
    overdue_email_text: "Late #no#",
    pdf_attachments: false,
    estimate_pdf_attachments: true,
    due_reminders: true,
    overdue_reminders: true,
  });
  const invoice = await storeInvoice(request, { contact_id: contact.id, issued_on: day(), due: 2 });
  const offer = await createEstimate(request, { contact_id: contact.id });
  for (const [resource, doc] of [
    ["invoices", invoice],
    ["estimates", offer],
  ] as const) {
    await sendEmail(request, resource, doc.id, await emailDraftOf(request, resource, doc.id));
  }
  await runRobot();
  await runRobot(day(6));
  const delivered = await settledMails(email, (items) => items.length >= 4);
  expect(delivered).toHaveLength(4);
  for (const [prefix, number, pdfs] of [
    ["Invoice", invoice.number, 0],
    ["Offer", offer.number, 1],
    ["Due", invoice.number, 0],
    ["Late", invoice.number, 0],
  ] as const) {
    const message = delivered.find((m) => m.text.includes(`${prefix} ${number}`));
    expect(message?.attachments).toHaveLength(pdfs);
  }
});

test("restores account PDFs and both reminders after clearing contact overrides", async () => {
  const request = account.request;
  const email = uniqueEmail("reset-mail");
  await settings({
    scheduled_emails_enabled: false,
    invoice_pdf_attachments: "dont_attach",
    estimate_pdf_attachments: "attach",
    due_date_reminders: "send",
    overdue_reminders: "send",
    due_date_reminder_days: 3,
    overdue_reminder_days: 3,
  });
  const contact = await createContact(request, {
    email,
    custom_email_text: "Invoice #no# attached",
    custom_estimate_email_text: "Offer #no# attached",
    pdf_attachments: true,
    estimate_pdf_attachments: false,
    due_reminders: false,
    overdue_reminders: false,
  });
  const invoice = await storeInvoice(request, { contact_id: contact.id, issued_on: day(), due: 2 });
  const offer = await createEstimate(request, { contact_id: contact.id });
  const sendPair = async (invoicePdf: boolean) => {
    for (const [resource, doc, pdf] of [
      ["invoices", invoice, invoicePdf],
      ["estimates", offer, !invoicePdf],
    ] as const) {
      const draft = await emailDraftOf(request, resource, doc.id);
      expect(draft.attach_pdf).toBe(pdf);
      await sendEmail(request, resource, doc.id, {
        ...draft,
        body: draft.body.replace("#link#", ""),
      });
    }
  };
  await sendPair(true);
  await runRobot();
  await runRobot(day(6));
  const explicit = await settledMails(email, (items) => items.length >= 2);
  expect(explicit).toHaveLength(2);
  expect(explicit[0]?.text).toContain(`Invoice ${invoice.number} `);
  expect(explicit[0]?.attachments).toEqual(pdfOf(invoice.number));
  expect(explicit[1]?.text).toContain(`Offer ${offer.number} `);
  expect(explicit[1]?.attachments).toEqual([]);

  await updateContact(request, contact.id, {
    custom_email_text: null,
    custom_estimate_email_text: null,
    pdf_attachments: null,
    estimate_pdf_attachments: null,
    due_reminders: null,
    overdue_reminders: null,
  });
  await sendPair(false);
  await runRobot();
  await runRobot(day(6));
  const messages = await settledMails(email, (items) => items.length >= 6);
  expect(messages).toHaveLength(6);
  expect(messages[2]?.text).not.toContain(`Invoice ${invoice.number}`);
  expect(messages[2]?.attachments).toEqual([]);
  expect(messages[3]?.text).not.toContain(`Offer ${offer.number}`);
  expect(messages[3]?.attachments).toEqual(pdfOf(offer.number));
  expect(messages.slice(4).map((m) => m.subject)).toEqual([
    `Blíží se splatnost faktury č. ${invoice.number}`,
    `[PO SPLATNOSTI] Faktura č. ${invoice.number}`,
  ]);
});
