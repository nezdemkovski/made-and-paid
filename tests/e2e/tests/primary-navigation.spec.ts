import { expect, test } from "../fixtures/test";

const destinations = [
  "/invoices",
  "/estimates",
  "/expenses",
  "/contacts/overview",
  "/deal-board",
  "/inventory-items",
  "/bank",
  "/inbox",
  "/reports",
  "/exports",
  "/dashboard",
];

test.describe("primary navigation", () => {
  for (const { width, height, drawer } of [
    { width: 375, height: 812, drawer: true },
    { width: 1024, height: 768, drawer: true },
    { width: 1440, height: 900, drawer: false },
  ]) {
    test(`every section opens with one current destination at ${width}px`, async ({ page }) => {
      await page.setViewportSize({ width, height });
      await page.goto("/dashboard");
      const menu = page.getByRole("navigation", { name: "Main navigation" });
      const toggle = page.getByRole("button", { name: "Menu", exact: true });
      const current = menu.locator('a[aria-current="page"]');
      const heading = page
        .getByRole("navigation", { name: "You are here" })
        .getByRole("heading", { level: 1 });
      if (drawer) await toggle.click();
      await expect(current).toHaveAttribute("href", "/dashboard");
      for (const path of destinations) {
        await test.step(path, async () => {
          await menu.locator(`a[href="${path}"]`).click();
          await expect(page).toHaveURL((url) => url.pathname === path);
          if (drawer) await expect(page.getByRole("dialog", { name: "Menu" })).toBeHidden();
          await expect(heading).toBeVisible();
          await expect(page.getByRole("main")).toBeVisible();
          if (drawer) await toggle.click();
          await expect(current).toHaveAttribute("href", path);
        });
      }
    });
  }
});
