import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { inDays, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createEstimate, orderEstimate } from "../fixtures/estimates";
import { createExpense, recordExpensePayment } from "../fixtures/expenses";
import { createInvoice, payInvoice } from "../fixtures/invoices";
import { bulk } from "../fixtures/bulk";
import { listed } from "../fixtures/search";

const day = inDays;

const clientWithInvoices = async (request: APIRequestContext) => {
  const name = unique("Hledaný klient");
  const subject = await createContact(request, { name, country: "SK" });
  const make = (price: string, issued_on: string) =>
    createInvoice(request, { contact_id: subject.id, issued_on, name: "Analýza", price });
  const paid = await make("5000", day());
  const open = await make("1000", day(-40));
  await payInvoice(request, paid.id);
  return { name, paid, open };
};

test.describe("list filters (what the advanced search did)", () => {
  test("finds paid invoices of a client from the list's filters", async ({ page, request }) => {
    const { name, paid, open } = await clientWithInvoices(request);
    await page.goto("/invoices");

    await page.getByRole("searchbox", { name: "Quick invoice search" }).fill(name);
    await expect(page.getByRole("link", { name: open.number! })).toBeVisible();
    await page.getByRole("button", { name: "More", exact: true }).click();
    await page.getByRole("button", { name: "Status" }).click();
    await page.getByRole("option", { name: /Paid/ }).click();

    await expect(page.getByRole("link", { name: paid.number! })).toBeVisible();
    await expect(page.getByRole("link", { name: open.number! })).toHaveCount(0);
    await expect(page.getByRole("button", { name: /Status\s*Paid/ })).toBeVisible();
  });

  test("filters invoices by amount, date and client country", async ({ request }) => {
    const { name, paid, open } = await clientWithInvoices(request);
    const q = name;

    const cheap = await listed(request, "invoices", { q, amount_to: "2000" });
    expect(cheap.items.map((i) => i.id)).toEqual([open.id]);
    const recent = await listed(request, "invoices", {
      q,
      date_from: day(-7),
    });
    expect(recent.items.map((i) => i.id)).toEqual([paid.id]);
    const overdue = await listed(request, "invoices", { q, statuses: ["overdue"] });
    expect(overdue.items.map((i) => i.id)).toEqual([open.id]);

    const domestic = await createContact(request, { name: q + " Praha", country: "CZ" });
    const invoice = await createInvoice(request, { contact_id: domestic.id });
    const czech = await listed(request, "invoices", { q, countries: ["CZ"] });
    expect(czech.items.map((i) => i.id)).toEqual([invoice.id]);
    const slovak = await listed(request, "invoices", { q, countries: ["SK"] });
    expect(new Set(slovak.items.map((i) => i.id))).toEqual(new Set([paid.id, open.id]));
  });

  test("finds ordered estimates", async ({ request }) => {
    const subject = await createContact(request, { name: unique("Poptávka") });
    const make = () =>
      createEstimate(request, { contact_id: subject.id, name: "Website", price: "9000" });
    const ordered = await make();
    await make();
    await orderEstimate(request, ordered.id);

    const found = await listed(request, "estimates", {
      q: subject.name,
      statuses: ["ordered"],
    });
    expect(found.items.map((e) => e.id)).toEqual([ordered.id]);
  });

  test("finds unpaid expenses by text", async ({ request }) => {
    const text = unique("Hledaný náklad");
    const make = () => createExpense(request, { description: text, name: text, price: "450" });
    const unpaid = await make();
    const paid = await make();
    await bulk(request, "expenses", { action: "pay", ids: [paid.id] });

    const found = await listed(request, "expenses", { q: text, statuses: ["open", "overdue"] });
    expect(found.items.map((e) => e.id)).toEqual([unpaid.id]);
  });

  test("filters expenses by document type, tax deductibility, received date and paid amount", async ({
    page,
    request,
  }) => {
    const text = unique("Účtenka hledání");
    const make = (data: Record<string, unknown>) =>
      createExpense(request, { description: text, name: text, price: "500", ...data });
    const receipt = await make({
      document_type: "bill",
      tax_deductible: false,
      received_on: "2026-02-10",
    });
    const invoice = await make({ received_on: day() });
    await recordExpensePayment(request, invoice.id, {
      paid_on: day(),
      amount: "200",
      mark_as_paid: false,
    });
    const q = text;

    const receipts = await listed(request, "expenses", {
      q,
      documents: ["bill"],
      tax_deductible: "no",
    });
    expect(receipts.items.map((e) => e.id)).toEqual([receipt.id]);
    const received = await listed(request, "expenses", {
      q,
      date_basis: "received",
      date_from: "2026-02-01",
      date_to: "2026-02-28",
    });
    expect(received.items.map((e) => e.id)).toEqual([receipt.id]);
    const partial = await listed(request, "expenses", { q, paid_amount: "less" });
    expect(partial.items.map((e) => e.id)).toEqual([invoice.id]);
    const withoutFile = await listed(request, "expenses", { q, attachment: "without" });
    expect(withoutFile.total).toBe(2);

    await page.goto("/expenses");
    await page.getByRole("button", { name: "Date", exact: true }).click();
    await expect(page.getByRole("button", { name: "Received" })).toBeVisible();
    await page.keyboard.press("Escape");
    await page.getByRole("button", { name: "More", exact: true }).click();
    for (const name of ["Attachment", "Document type", "VAT self-assessment", "Tax deductible"]) {
      await expect(page.getByRole("button", { name })).toBeVisible();
    }
    await page.getByRole("button", { name: "Status", exact: true }).click();
    await expect(page.getByRole("option", { name: /Received/ })).toBeVisible();
  });
});
