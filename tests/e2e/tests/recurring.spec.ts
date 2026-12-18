import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { addDays, addMonths, app, endOfMonth, today, unique, uniqueEmail } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createGenerator, generatorOf } from "../fixtures/generators";
import { invoiceOf } from "../fixtures/invoices";
import { runJob } from "../fixtures/jobs";
import { mailsTo } from "../fixtures/mail";

const CLIENT_EMAIL = uniqueEmail("predplatitel");

const day = (offset = 0, months = 0) => addDays(addMonths(today(), months), offset);
const monthYear = (iso: string) => `${Number(iso.slice(5, 7))}/${iso.slice(0, 4)}`;

const customer = (request: APIRequestContext) =>
  createContact(request, {
    name: unique("Předplatitel"),
    email: CLIENT_EMAIL,
    country: "CZ",
  });

const recurring = async (request: APIRequestContext, data: Record<string, unknown> = {}) => {
  const subject = await customer(request);
  return createGenerator(request, {
    name: unique("Hosting"),
    contact_id: subject.id,
    recurring: true,
    start_on: day(),
    lines: [line(500, "Hosting #m#/#y#")],
    ...data,
  });
};

const invoicesOf = async (request: APIRequestContext, generatorId: number) => {
  const list = (await app(request).props("/invoices?q=Hosting")).invoices.data as { id: number }[];
  const details = await Promise.all(list.map((i) => invoiceOf(request, i.id)));
  return details.filter((d) => d.generator_id === generatorId);
};

const run = async (_request: APIRequestContext, on?: string) => {
  runJob("invoices:issue-recurring", on);
};

test.describe("recurring invoices", () => {
  test.describe.configure({ mode: "serial" });

  test("creates a quarterly recurring invoice that is emailed", async ({ page, request }) => {
    const subject = await customer(request);
    const name = unique("Hosting");
    await page.goto("/generators/create?recurring=true");

    await page.getByLabel("Template name").fill(name);
    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByLabel("Frequency").selectOption({ label: "Quarterly" });
    await page.getByRole("switch", { name: "Send by email" }).click();
    await page.getByRole("textbox", { name: "Description" }).fill("Hosting #m#/#y#");
    await page.getByRole("textbox", { name: "Unit price" }).fill("500");
    await page.getByRole("button", { name: "Create recurring invoice" }).click();

    await expect(page.getByRole("heading", { name: `Recurring invoice ${name}` })).toBeVisible();
    await expect(page.getByText("Active", { exact: true })).toBeVisible();
    await expect(page.getByText("Sent by email")).toBeVisible();
    const id = Number(page.url().split("/").pop());

    await run(request);

    const [invoice] = await invoicesOf(request, id);
    expect(invoice?.lines[0]?.name).toBe(`Hosting ${monthYear(day())}`);
    const g = await generatorOf(request, id);
    expect(g.next_occurrence_on).toBe(day(0, 3));
    await expect
      .poll(async () => (await mailsTo(CLIENT_EMAIL)).map((mail) => mail.subject), {
        timeout: 20_000,
      })
      .toEqual([expect.stringContaining(invoice.number!)]);
  });

  test("issues on the last day of the month", async ({ request }) => {
    const g = await recurring(request, {
      last_day_in_month: true,
      tax_date_at_end_of_last_month: true,
    });

    expect(g.next_occurrence_on).toBe(endOfMonth());
  });

  test("refuses a start in the past", async ({ request }) => {
    await expect(recurring(request, { start_on: day(-1) })).rejects.toThrow(/START_IN_PAST/);
  });

  test("stops at the end date", async ({ request }) => {
    const g = await recurring(request, { end_on: day(0, 1) });

    await run(request, day(0, 2));

    expect(await invoicesOf(request, g.id)).toHaveLength(2);
    const after = await generatorOf(request, g.id);
    expect(after.state).toBe("finished");
  });

  test("pauses and resumes from the detail page", async ({ page, request }) => {
    const g = await recurring(request, { start_on: day(1) });
    await page.goto(`/generators/${g.id}`);

    await page.getByRole("button", { name: "Pause" }).click();
    await expect(page.getByText("Paused", { exact: true })).toBeVisible();
    await run(request, day(40));
    expect(await invoicesOf(request, g.id)).toHaveLength(0);

    await page.getByRole("button", { name: "Resume" }).click();
    const resume = page.getByRole("dialog", { name: "Start again" });
    await expect(resume.getByText("Check the next issue date")).toBeVisible();
    await expect(resume.getByLabel("Next issue date")).not.toHaveValue("");
    await resume.getByRole("button", { name: "Start" }).click();
    await expect(page.getByText("Active", { exact: true })).toBeVisible();
    expect((await generatorOf(request, g.id)).next_occurrence_on).toBe(day(1));
  });

  test("fills the date variables when a template is used", async ({ page, request }) => {
    const subject = await customer(request);
    const template = await createGenerator(request, {
      name: unique("Template"),
      contact_id: subject.id,
      lines: [line(900, "Služby #m#/#y#")],
    });

    await page.goto(`/invoices/create?generator_id=${template.id}`);

    await expect(page.getByRole("textbox", { name: "Description" })).toHaveValue(
      `Služby ${monthYear(day())}`,
    );
  });
});
