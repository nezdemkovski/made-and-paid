import { expect, test } from "../fixtures/test";
import { createContact, contactOf } from "../fixtures/contacts";
import { createInvoice, invoiceOf } from "../fixtures/invoices";
import { createExpense, expenseOf } from "../fixtures/expenses";
import { createEstimate, estimateOf } from "../fixtures/estimates";

for (const [resource, create, read, button] of [
  ["invoices", createInvoice, invoiceOf, "Save invoice"],
  ["expenses", createExpense, expenseOf, "Save expense"],
  ["estimates", createEstimate, estimateOf, "Save estimate"],
] as const) {
  test(`${resource} keep the revised price when an older description edit arrives later`, async ({
    page,
    context,
    request,
  }) => {
    const contact = await createContact(request, { type: "both" });
    const doc = await create(request, { contact_id: contact.id, price: "125", name: "Draft" });
    const path = `/${resource}/${doc.id}`;
    const other = await context.newPage();
    await Promise.all([page.goto(path + "/edit"), other.goto(path + "/edit")]);
    await page
      .getByRole("group", { name: "Item 1", exact: true })
      .getByRole("textbox", { name: "Description", exact: true })
      .fill("Final");
    const release = Promise.withResolvers<void>();
    const started = Promise.withResolvers<void>();
    await page.route("**" + path, async (route) => {
      if (
        route.request().method() === "PUT" &&
        !route.request().headers()["x-inertia-partial-data"]
      ) {
        started.resolve();
        await release.promise;
      }
      await route.continue();
    });
    const result = page.waitForResponse(
      (res) =>
        res.request().method() === "PUT" &&
        new URL(res.url()).pathname === path &&
        !res.request().headers()["x-inertia-partial-data"],
    );
    try {
      await page.getByRole("button", { name: button, exact: true }).click();
      await started.promise;
      await other.getByRole("textbox", { name: "Unit price", exact: true }).fill("250");
      await other.getByRole("button", { name: button, exact: true }).click();
      await expect(other).toHaveURL(new RegExp(path + "$"));
      expect((await read(request, doc.id)).total).toBe("250.00");
    } finally {
      release.resolve();
    }
    await result;
    await expect(page.getByRole("link", { name: "Open latest version" })).toBeVisible();
    await expect(
      page
        .getByRole("group", { name: "Item 1", exact: true })
        .getByRole("textbox", { name: "Description", exact: true }),
    ).toHaveValue("Final");
    const saved = await read(request, doc.id);
    expect(saved.total).toBe("250.00");
  });
}

test("a stale contact edit preserves a new billing email from another tab", async ({
  page,
  context,
  request,
}) => {
  const contact = await createContact(request, { email: "original@example.test" });
  const path = "/contacts/" + contact.id;
  const other = await context.newPage();
  await Promise.all([page.goto(path + "/edit"), other.goto(path + "/edit")]);
  await page.locator("#s-street").fill("Testovací 2");
  await other.locator("#s-email").fill("revised@example.test");
  await other.getByRole("button", { name: "Save contact" }).click();
  await expect(other).toHaveURL(new RegExp(path + "$"));
  expect((await contactOf(request, contact.id)).email).toBe("revised@example.test");
  const done = page.waitForResponse(
    (res) => res.request().method() === "PUT" && new URL(res.url()).pathname === path,
  );
  await page.getByRole("button", { name: "Save contact" }).click();
  await done;
  await expect(page.getByRole("link", { name: "Open latest version" })).toBeVisible();
  await expect(page.locator("#s-street")).toHaveValue("Testovací 2");
  expect((await contactOf(request, contact.id)).email).toBe("revised@example.test");
});
