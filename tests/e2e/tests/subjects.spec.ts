import { expect, test } from "../fixtures/test";

import { unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createExpense } from "../fixtures/expenses";

test.describe("contacts", () => {
  test("creates a contact and opens its detail", async ({ page }) => {
    const name = unique("Company");
    await page.goto("/contacts/create");

    await page.getByLabel(/Company name or full name/).fill(name);
    await page.getByLabel("Street").fill("Dlouhá 5");
    await page.getByLabel("City").fill("Brno");
    await page.getByRole("button", { name: "Create contact" }).click();

    await expect(page).toHaveURL(/\/contacts\/\d+$/);
    await expect(page.getByRole("heading", { level: 1, name })).toBeVisible();
  });

  test("lists the new contact under its first letter", async ({ page }) => {
    const name = unique("Zelená firma");
    await page.goto("/contacts/create");
    await page.getByLabel(/Company name or full name/).fill(name);
    await page.getByRole("button", { name: "Create contact" }).click();
    await expect(page).toHaveURL(/\/contacts\/\d+$/);

    await page.goto("/contacts");
    await page.getByRole("searchbox").fill(name);

    await expect(page.getByRole("link", { name })).toBeVisible();
  });

  test("charts a supplier by its expenses", async ({ page, request }) => {
    const supplier = await createContact(request, { name: unique("Supplier"), type: "supplier" });
    await createExpense(request, { contact_id: supplier.id, name: "Hosting", price: "1210" });

    await page.goto(`/contacts/${supplier.id}`);

    await expect(page.getByText("1 expense totalling")).toBeVisible();
    await expect(page.getByRole("region", { name: "Unpaid invoices" })).toHaveCount(0);
  });

  test("adds a private note in place", async ({ page, request }) => {
    const contact = await createContact(request, { name: unique("Note") });
    await page.goto(`/contacts/${contact.id}`);

    const note = page.getByRole("region", { name: "Private note" });
    await note.getByRole("button", { name: "Add" }).click();
    await note.getByRole("textbox", { name: "Private note" }).fill("Platí vždy pozdě");
    await note.getByRole("button", { name: "Save" }).click();

    await expect(note.getByText("Platí vždy pozdě")).toBeVisible();
    await expect(note.getByRole("button", { name: "Edit" })).toBeVisible();
  });
});
