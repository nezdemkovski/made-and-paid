import { expect, test } from "../fixtures/test";
import type { APIRequestContext, Page } from "@playwright/test";

import { breadcrumb, today, unique, uniqueEmail } from "../fixtures/app";
import { bulk } from "../fixtures/bulk";
import { createContact } from "../fixtures/contacts";
import { createExpense, expenseOf } from "../fixtures/expenses";
import { createInvoice, invoiceOf, payInvoice } from "../fixtures/invoices";
import { settledMails } from "../fixtures/mail";

const CLIENT_EMAIL = uniqueEmail("hromadne");

const twoInvoices = async (request: APIRequestContext) => {
  const name = unique("Hromadný klient");
  const subject = await createContact(request, { name, email: CLIENT_EMAIL });
  const make = async () => {
    const invoice = await createInvoice(request, {
      contact_id: subject.id,
      price: "1200",
      name: "Práce",
    });
    return { ...invoice, number: invoice.number! };
  };
  return { name, invoices: [await make(), await make()] };
};

const selectAll = async (page: Page, numbers: string[]) => {
  for (const n of numbers) {
    await page.getByRole("checkbox", { name: `Select ${n} for a bulk action` }).click();
  }
  await expect(page.getByRole("toolbar").getByText(`${numbers.length} selected`)).toBeVisible();
};

const selectInvoices = selectAll;

const moreAction = async (page: Page, name: string) => {
  await page.getByRole("toolbar").getByRole("button", { name: "More actions" }).click();
  await page.getByRole("menuitem", { name }).click();
};

test.describe("bulk actions on invoices", () => {
  test("hides the old amount while the new selection loads", async ({ page, request }) => {
    const contact = await createContact(request);
    const first = await createInvoice(request, { contact_id: contact.id, price: "321" });
    const second = await createInvoice(request, { contact_id: contact.id, price: "654" });
    await page.goto(`/invoices?q=${encodeURIComponent(contact.name)}`);
    const toggle = (number: string | null) =>
      page.getByRole("checkbox", { name: `Select ${number} for a bulk action` }).click();
    const toolbar = page.getByRole("toolbar");
    await toggle(first.number);
    await expect(toolbar).toContainText("321");
    const ready = Promise.withResolvers<void>();
    const resume = Promise.withResolvers<void>();
    await page.route("**/invoices?*selected*", async (route) => {
      ready.resolve();
      await resume.promise;
      await route.continue();
    });
    try {
      await toggle(first.number);
      await toggle(second.number);
      await ready.promise;
      await expect(toolbar).toBeVisible();
      expect(await toolbar.innerText()).not.toContain("321");
    } finally {
      resume.resolve();
    }
    await expect(toolbar).toContainText("654");
  });

  test("leaves a previously selected invoice unpaid when a search hides it", async ({
    page,
    request,
  }) => {
    const { invoices } = await twoInvoices(request);
    const [hidden, visible] = invoices;
    const select = (number: string) =>
      page.getByRole("checkbox", { name: `Select ${number} for a bulk action` }).click();
    await page.goto(`/invoices?q=${encodeURIComponent(hidden!.number)}`);
    await select(hidden!.number);
    await page.getByRole("toolbar").waitFor();

    await page.getByRole("searchbox", { name: "Quick invoice search" }).fill(visible!.number);
    await select(visible!.number);
    await page.getByRole("toolbar").getByRole("button", { name: "Paid" }).click();
    await page.getByRole("button", { name: "Mark as paid" }).click();

    await expect(page.getByText("Done: 1, skipped: 0")).toBeVisible();
    expect((await invoiceOf(request, hidden!.id)).status).toBe(hidden!.status);
    expect((await invoiceOf(request, visible!.id)).status).toBe("paid");
  });

  test("pays the selected invoices", async ({ page, request }) => {
    const { name, invoices } = await twoInvoices(request);
    await page.goto(`/invoices?q=${encodeURIComponent(name)}`);

    await selectInvoices(
      page,
      invoices.map((i) => i.number),
    );
    await page.getByRole("toolbar").getByRole("button", { name: "Paid" }).click();
    await page.getByRole("button", { name: "Mark as paid" }).click();

    await expect(page.getByText("Done: 2, skipped: 0")).toBeVisible();
    for (const i of invoices) {
      expect((await invoiceOf(request, i.id)).status).toBe("paid");
    }
  });

  test("sends the unpaid ones and skips a paid invoice", async ({ page, request }) => {
    const { name, invoices } = await twoInvoices(request);
    const [paid, open] = invoices;
    await payInvoice(request, paid!.id);
    await page.goto(`/invoices?q=${encodeURIComponent(name)}`);

    await selectInvoices(
      page,
      invoices.map((i) => i.number),
    );
    await page.getByRole("toolbar").getByRole("button", { name: "Send" }).click();
    await page.getByRole("alertdialog").getByRole("button", { name: "Send" }).click();

    await expect(page.getByText(`Skipped: ${paid!.number} is already paid`)).toBeVisible();
    const mails = (
      await settledMails(CLIENT_EMAIL, (items) =>
        items.some((m) => m.subject === `Faktura č. ${open!.number}`),
      )
    )
      .filter((m) => m.to.includes(CLIENT_EMAIL))
      .map((m) => m.subject);
    expect(mails).toContain(`Faktura č. ${open!.number}`);
    expect(mails).not.toContain(`Faktura č. ${paid!.number}`);
  });

  test("adds a tag to the selected invoices", async ({ page, request }) => {
    const { name, invoices } = await twoInvoices(request);
    const tag = unique("Projekt");
    await page.goto(`/invoices?q=${encodeURIComponent(name)}`);

    await selectInvoices(
      page,
      invoices.map((i) => i.number),
    );
    await page.getByRole("toolbar").getByRole("button", { name: "Tags" }).click();
    const dialog = page.getByRole("dialog");
    await dialog.getByRole("combobox", { name: "Tag name" }).first().fill(tag);
    await dialog.getByRole("combobox", { name: "Tag name" }).first().press("Enter");
    await dialog.getByRole("button", { name: "Update documents" }).click();

    await expect(page.getByText("Done: 2, skipped: 0")).toBeVisible();
    for (const i of invoices) {
      const detail = await invoiceOf(request, i.id);
      expect((detail.tags as { name: string }[]).map((t) => t.name)).toContain(tag);
    }
  });

  test("locks, refuses to delete locked ones, unlocks and deletes", async ({ page, request }) => {
    const { name, invoices } = await twoInvoices(request);
    const ids = invoices.map((i) => i.id);
    await bulk(request, "invoices", { action: "lock", ids });

    const refused = await bulk(request, "invoices", { action: "delete", ids });
    expect(refused.skipped.map((s) => s.reason)).toEqual(["INVOICE_LOCKED", "INVOICE_LOCKED"]);

    await page.goto(`/invoices?q=${encodeURIComponent(name)}`);
    await selectInvoices(
      page,
      invoices.map((i) => i.number),
    );
    await moreAction(page, "Unlock");
    await page.getByRole("alertdialog").getByRole("button", { name: "Unlock" }).click();
    await expect(page.getByText("Done: 2, skipped: 0")).toBeVisible();
    await selectInvoices(
      page,
      invoices.map((i) => i.number),
    );
    await moreAction(page, "Delete");
    await page.getByRole("alertdialog").getByRole("button", { name: "Delete" }).click();

    await expect(page.getByRole("link", { name: invoices[0]!.number })).toHaveCount(0);
  });

  test("prints the selected invoices as one PDF", async ({ page, request }) => {
    const { name, invoices } = await twoInvoices(request);
    await page.goto(`/invoices?q=${encodeURIComponent(name)}`);
    await selectInvoices(
      page,
      invoices.map((i) => i.number),
    );
    await page.getByRole("toolbar").getByRole("button", { name: "Print" }).click();
    await expect(page).toHaveURL(/\/invoice-bundles$/);
    await expect(breadcrumb(page)).toHaveText(/Invoices.*Print history/);

    const row = page.locator("#history li").first();
    const file = row.getByRole("link", { name: "invoices.pdf" });
    await expect(file).toBeVisible({ timeout: 15_000 });
    const path = await file.getAttribute("href");
    expect(path).toBeTruthy();
    await page.reload();
    await expect(file).toBeVisible();
    const res = await request.get(path!);
    expect(res.ok()).toBeTruthy();
    expect(res.headers()["content-type"]).toBe("application/pdf");
    expect((await res.body()).subarray(0, 4).toString()).toBe("%PDF");
  });
});

test("pays selected expenses in bulk", async ({ page, request }) => {
  const text = unique("Hromadný náklad");
  const make = () => createExpense(request, { price: "300", name: text, description: text });
  const expenses = [await make(), await make()];
  await page.goto(`/expenses?q=${encodeURIComponent(text)}`);

  await selectAll(
    page,
    expenses.map((e) => e.number),
  );
  await page.getByRole("toolbar").getByRole("button", { name: "Paid" }).click();
  await page.getByRole("button", { name: "Mark as paid" }).click();

  await expect(page.getByText("Done: 2, skipped: 0")).toBeVisible();
  for (const e of expenses) {
    const detail = await expenseOf(request, e.id);
    expect(detail.paid_on).toBe(today());
  }
});

test("exports selected expenses", async ({ page, request }) => {
  const text = unique("Exportovaný náklad");
  const make = () => createExpense(request, { price: "120", name: text, description: text });
  const expenses = [await make(), await make()];
  await page.goto(`/expenses?q=${encodeURIComponent(text)}`);

  await selectAll(
    page,
    expenses.map((e) => e.number),
  );
  await page.getByRole("toolbar").getByRole("button", { name: "Export" }).click();

  await expect(page).toHaveURL(/\/exports\/create\?kind=expenses&ids=/);
  await expect(page.getByText("2 documents selected")).toBeVisible();
});
