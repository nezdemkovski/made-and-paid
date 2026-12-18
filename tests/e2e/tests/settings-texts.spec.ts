import { expect, test } from "../fixtures/test";

test("invoice defaults explain their fields", async ({ page }) => {
  await page.goto("/settings/documents");
  await expect(page.getByLabel("Contact updates from ARES")).toHaveValue("on");
  await expect(page.getByText("Leave this blank if you don’t want a default unit.")).toBeVisible();
  await expect(page.getByText("Reports show amounts in CZK.")).toBeVisible();
  await expect(page.getByText("Invoice text")).toBeVisible();
  await expect(
    page.getByText(/You can also put your phone number, email or website in the footer/),
  ).toBeVisible();
});

test("invoice options explain the QR message", async ({ page }) => {
  await page.goto("/settings/appearance?tab=options");
  await expect(page.getByText(/is shortened to 60 characters/)).toBeVisible();
  await expect(
    page.getByText(/New foreign currency invoices will also show the exchange rate/),
  ).toBeVisible();
});
