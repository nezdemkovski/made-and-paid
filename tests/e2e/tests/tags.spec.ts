import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { app, unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createExpense as expenseWith } from "../fixtures/expenses";
import { createInvoice } from "../fixtures/invoices";
import { tagDocument } from "../fixtures/tags";

const createExpense = (request: APIRequestContext, tags: string[]) =>
  expenseWith(request, { name: "Hosting", price: "500", tags });

test.describe("tags", () => {
  test("selects the tag just created when another user added a tag first", async ({
    page,
    request,
  }) => {
    const name = unique("Tag");
    await page.goto("/settings/tags");

    const add = page.getByRole("button", { name: "New tag" });
    const input = page.getByRole("textbox", { name: "New tag" });
    await expect(input.or(add).first()).toBeVisible();
    if (!(await input.isVisible())) await add.click();
    await input.fill(name);
    await app(request).expectOk("POST", "/settings/tags", { name: unique("AAA") });
    await page.getByRole("radio", { name: "Colour (HEX code): #29B973" }).click();
    await page.getByRole("button", { name: "Add tag" }).click();

    await expect(page.getByRole("button", { name: new RegExp(name) })).toHaveAttribute(
      "aria-pressed",
      "true",
    );
    await expect(page.getByRole("textbox", { name: "Name" })).toHaveValue(name);
  });

  test("adds a tag to an invoice on its detail page", async ({ page, request }) => {
    const subject = await createContact(request);
    const invoice = await createInvoice(request, { contact_id: subject.id });
    const name = unique("Projekt");
    await page.goto(`/invoices/${invoice.id}`);

    await page.getByRole("button", { name: "Add tag" }).click();
    await page.getByRole("combobox", { name: "Tag name" }).fill(name);
    await page.getByRole("button", { name: "Save" }).click();

    await expect(page.getByRole("link", { name })).toBeVisible();
  });

  test("tags a new invoice from the form", async ({ page, request }) => {
    const subject = await createContact(request);
    const name = unique("Zakázka");
    await page.goto("/invoices/create");

    await page.getByRole("button", { name: "Add tag" }).click();
    await page.getByRole("combobox", { name: "Tag name" }).fill(name);
    await page.keyboard.press("Enter");
    await page.getByRole("combobox", { name: "Client" }).fill(subject.name);
    await page.getByRole("option", { name: new RegExp(subject.name) }).click();
    await page.getByRole("textbox", { name: "Description" }).fill("Konzultace");
    await page.getByRole("textbox", { name: "Unit price" }).fill("1000");
    await page.getByRole("button", { name: "Create invoice", exact: true }).click();

    await expect(page).toHaveURL(/\/invoices\/\d+$/);
    await expect(page.getByRole("link", { name })).toBeVisible();
  });

  test("lists only the invoices with the clicked tag", async ({ page, request }) => {
    const subject = await createContact(request);
    const tagged = await createInvoice(request, { contact_id: subject.id });
    const other = await createInvoice(request, { contact_id: subject.id });
    const name = unique("Filtr");
    await tagDocument(request, "invoices", tagged.id, [name]);
    await page.goto(`/invoices/${tagged.id}`);

    await page.getByRole("link", { name }).click();

    await expect(page).toHaveURL(/\/invoices\?tag_id=\d+/);
    await expect(page.getByRole("link", { name: tagged.number! })).toBeVisible();
    await expect(page.getByRole("link", { name: other.number! })).toHaveCount(0);
  });

  test("keeps the order of tags, the first one first", async ({ request }) => {
    const [first, second] = [unique("První"), unique("Druhý")];

    const expense = await createExpense(request, [first, second]);

    expect(expense.tags.map((t: { name: string }) => t.name)).toEqual([first, second]);
  });

  test("filters the expense list by tag", async ({ page, request }) => {
    const name = unique("Provoz");
    const expense = await createExpense(request, [name]);
    await page.goto(`/expenses?tag_id=${expense.tags[0]!.id}`);

    await expect(page.getByRole("link", { name: expense.number })).toBeVisible();
    await expect(page.getByRole("link", { name })).toBeVisible();
  });
});
