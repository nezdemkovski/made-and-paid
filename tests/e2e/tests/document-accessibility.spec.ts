import { createAccount } from "../fixtures/accounts";
import { expect, test } from "../fixtures/test";
import { createContact } from "../fixtures/contacts";
import { createEstimate } from "../fixtures/estimates";
import { createExpense } from "../fixtures/expenses";
import { createInvoice } from "../fixtures/invoices";

for (const [path, title, create] of [
  ["invoices", "Invoice view", createInvoice],
  ["estimates", "Estimate view", createEstimate],
  ["expenses", "Expense view", createExpense],
] as const) {
  test(`${path} exposes its columns and keyboard sort direction`, async ({ page, request }) => {
    const contact = await createContact(request, { type: "both" });
    const doc = await create(request, { contact_id: contact.id });
    await page.goto(`/${path}?contact_id=${contact.id}`);
    const table = page.getByRole("table", { name: title });
    const header = table.getByRole("columnheader");
    const row = table.getByRole("row").filter({ hasText: doc.number! });
    const number = table.getByRole("columnheader", { name: "Number", exact: true });
    const date = header.filter({ has: page.getByRole("button", { name: /Sort by/ }) });
    const session = await page.context().newCDPSession(page);
    for (const width of [1280, 375]) {
      await page.setViewportSize({ width, height: 720 });
      await expect(header).toHaveCount(path === "estimates" ? 6 : 7);
      const { nodes } = await session.send("Accessibility.getFullAXTree");
      const headers = nodes.filter((node) => node.role?.value === "columnheader");
      expect(headers).toHaveLength(path === "estimates" ? 6 : 7);
      expect(headers.every((node) => node.name?.value)).toBe(true);
      expect(
        nodes.some(
          (node) => node.role?.value === "rowheader" && node.name?.value.includes(doc.number),
        ),
      ).toBe(true);
      await expect(row.getByRole("rowheader")).toContainText(doc.number!);
      await expect(row.getByRole("cell")).toHaveCount(path === "estimates" ? 5 : 6);
      await expect(row.getByRole("cell").filter({ hasText: contact.name })).toContainText(
        contact.name,
      );
    }
    await session.detach();
    await expect(date.getByRole("button")).toHaveAccessibleName(/Sort by.*Date/);
    const announcement = table.getByRole("status");
    const button = number.getByRole("button");
    await button.focus();
    await page.keyboard.press("Enter");
    await expect(number).toHaveAttribute("aria-sort", "descending");
    await expect(announcement).toHaveText("Number, descending");
    await button.press("Space");
    await expect(number).toHaveAttribute("aria-sort", "ascending");
    await expect(announcement).toHaveText("Number, ascending");
    await date.getByRole("button").press("Enter");
    await page.getByRole("menuitemradio", { name: "issue date", exact: true }).press("Enter");
    await expect(date).toHaveAttribute("aria-sort", "ascending");
    await expect(announcement).toHaveText("Date, ascending");
    await expect(number).not.toHaveAttribute("aria-sort", /.+/);
    await date.getByRole("button").press("Enter");
    await page.getByRole("menuitemradio", { name: "Newest" }).press("Enter");
    await expect(date).toHaveAttribute("aria-sort", "descending");
    await expect(announcement).toHaveText("Date, descending");
    await expect(table.locator("[aria-sort]")).toHaveCount(1);
  });
}

test.describe("touch input", () => {
  test.use({ hasTouch: true, isMobile: true, viewport: { width: 375, height: 720 } });
  test("identifies a line error and corrects the line", async ({ page, request }) => {
    const contact = await createContact(request);
    const doc = await createInvoice(request, { contact_id: contact.id });
    await page.goto(`/invoices/${doc.id}/edit`);
    const line = page.getByRole("group", { name: "Item 1", exact: true });
    const price = line.getByRole("textbox", { name: "Unit price" });
    await expect(price).toHaveAttribute("inputmode", "decimal");
    await price.tap();
    await price.fill("123.45");
    const unit = line.getByRole("textbox", { name: "Unit of measure" });
    await unit.fill("x".repeat(51));
    const save = page.getByRole("button", { name: "Save invoice", exact: true });
    await save.tap();
    await expect(unit).toHaveAttribute("aria-invalid", "true");
    await expect(unit).toHaveAccessibleDescription(/50/);
    await expect(line.getByRole("alert")).toBeVisible();
    await expect(unit).toBeFocused();
    await expect(unit).toBeInViewport();
    await unit.tap();
    await unit.fill("ks");
    await save.tap();
    await expect(page).toHaveURL(`/invoices/${doc.id}`);
  });

  test("saves document settings", async ({ page }) => {
    const account = await createAccount("Touch");
    await page.context().addCookies((await account.request.storageState()).cookies);
    await account.request.dispose();
    await page.goto("/settings/documents");
    await page.getByLabel("Due date", { exact: true }).selectOption("custom");
    const days = page.getByRole("spinbutton", { name: "Custom due date in days" });
    await days.fill("27");
    const submit = page.getByRole("button", { name: "Save", exact: true });
    await expect(submit).toBeInViewport();
    await submit.tap();
    await expect(
      page.locator('[aria-live="polite"]').getByText("The document defaults were saved."),
    ).toBeVisible();
  });
});

test("invoice page links preserve ascending number order without implying dates", async ({
  page,
  request,
}) => {
  const contact = await createContact(request);
  for (let i = 0; i < 41; i++) await createInvoice(request, { contact_id: contact.id });
  await page.goto(`/invoices?contact_id=${contact.id}`);
  const number = page.getByRole("columnheader", { name: "Number", exact: true });
  await number.getByRole("button").click();
  await expect(number).toHaveAttribute("aria-sort", "descending");
  await number.getByRole("button").click();
  await expect(number).toHaveAttribute("aria-sort", "ascending");
  await page.getByRole("link", { name: "Next", exact: true }).click();
  await expect(number).toHaveAttribute("aria-sort", "ascending");
  await expect(page.getByRole("link", { name: "Previous", exact: true })).toBeVisible();
});
