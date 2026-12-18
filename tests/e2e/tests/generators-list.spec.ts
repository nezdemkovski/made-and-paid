import { expect, test } from "../fixtures/test";

import { createAccount, pageFor } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { today, unique } from "../fixtures/app";
import { line } from "../fixtures/documents";
import { createGenerator, generators } from "../fixtures/generators";

const generator = (account: Account, name: string, recurring: boolean) =>
  createGenerator(account.request, {
    name,
    recurring,
    start_on: recurring ? today() : undefined,
    lines: [line(800, "Správa webu")],
  });

test.describe("templates and recurring invoices lists", () => {
  test("lists simple templates under their heading", async ({ browser }) => {
    const account = await createAccount("Templates");
    const name = unique("Template");
    await generator(account, name, false);
    const page = await pageFor(browser, account);

    await page.goto("/generators");

    await expect(page.getByRole("heading", { name: "Simple templates" })).toBeVisible();
    await expect(page.getByRole("link", { name })).toBeVisible();
  });

  test("searches recurring invoices and deletes them all", async ({ browser }) => {
    const account = await createAccount("Pravidelné");
    const hosting = unique("Hosting");
    const domain = unique("Domain");
    await generator(account, hosting, true);
    await generator(account, domain, true);
    const page = await pageFor(browser, account);

    await page.goto("/generators?recurring=true");
    await expect(page.getByRole("heading", { name: "Active" })).toBeVisible();
    await expect(page.getByText(/^Next \d{1,2} [A-Z][a-z]{2,3} \d{4}/).first()).toBeVisible();
    await page.getByRole("searchbox", { name: "Search" }).fill(domain);
    await expect(page.getByRole("link", { name: hosting })).toBeHidden();
    await expect(page.getByRole("link", { name: domain })).toBeVisible();

    await page.getByRole("searchbox", { name: "Search" }).fill("");
    await page.getByRole("button", { name: "Delete all recurring invoices" }).click();
    await page
      .getByRole("alertdialog")
      .getByRole("button", { name: "Delete all recurring invoices" })
      .click();

    await expect(page.getByText("The recurring invoices were deleted.")).toBeVisible();
    await expect(page.getByRole("link", { name: domain })).toBeHidden();
    expect(await generators(account.request, "?recurring=true")).toHaveLength(0);
  });
});
