import { expect, test } from "../fixtures/test";
import { app, today, unique } from "../fixtures/app";
import { createAccount, pageFor } from "../fixtures/accounts";
import { createContact } from "../fixtures/contacts";
import { line } from "../fixtures/documents";
import { createSeries } from "../fixtures/numbering";

test("finds a contact beyond the first hundred on every document list", async ({ browser }) => {
  test.setTimeout(120_000);
  const account = await createAccount("Filter");
  const { request } = account;
  const page = await pageFor(browser, account);
  try {
    const prefix = unique("Catalogue");
    const client = app(request);
    const expenses = await createSeries(request, "expense", "TEST-#ddd#");
    for (let i = 0; i < 100; i++) {
      const contact = await createContact(request, { name: prefix + " " + i, type: "both" });
      for (const kind of ["invoices", "estimates", "expenses"]) {
        await client.expectOk("POST", "/" + kind, {
          contact_id: contact.id,
          number_series_id: kind === "expenses" ? expenses.id : undefined,
          issued_on: today(),
          lines: [line("10")],
        });
      }
    }
    const last = await createContact(request, { name: unique("ZZZ Rare"), type: "both" });
    for (const kind of ["invoices", "estimates", "expenses"]) {
      const path = "/" + kind;
      const saved = await client.expectOk("POST", path, {
        contact_id: last.id,
        issued_on: today(),
        lines: [line("10")],
      });
      await page.goto(path);
      const expense = kind === "expenses";
      await page
        .getByRole("button", { name: expense ? "Supplier" : "Client", exact: true })
        .click();
      const search = page.getByPlaceholder(expense ? "Find a supplier…" : "Find a client…");
      await expect(page.getByRole("option").filter({ hasText: prefix }).first()).toBeVisible();
      await expect(page.getByRole("option", { name: new RegExp(last.name) })).toHaveCount(0);
      await search.fill(last.name);
      await page.getByRole("option", { name: new RegExp(last.name) }).click({ timeout: 5000 });
      await expect(page).toHaveURL((url) =>
        Array.from(url.searchParams).some(
          ([key, value]) => key.startsWith("contact_ids") && value === String(last.id),
        ),
      );
      await page.reload();
      await expect(page.getByRole("button", { name: new RegExp(last.name) }).first()).toBeVisible();
      await expect(page.locator(`a[href="${path}/${saved.id}"]`).first()).toBeVisible();
      expect(page.url()).not.toContain("contact_query");
    }
  } finally {
    await page.context().close();
    await request.dispose();
  }
});
