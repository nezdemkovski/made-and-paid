import { expect, test } from "../fixtures/test";
import { createAccount, pageFor } from "../fixtures/accounts";
import { dashboardLayoutOf } from "../fixtures/dashboard";

test("expands a right-column widget to full width by dragging its inner corner", async ({
  browser,
}) => {
  const account = await createAccount("Šířka widgetů");
  const page = await pageFor(browser, account);
  try {
    await page.setViewportSize({ width: 1500, height: 1200 });
    await page.goto("/dashboard");
    const start = page.getByRole("button", { name: "Customize widgets" });
    await start.click();
    const panel = page
      .locator(".react-grid-item")
      .filter({ has: page.getByRole("button", { name: "Latest invoices", exact: true }) });
    const handle = panel.locator(".react-resizable-handle-sw");
    await expect(handle).toBeVisible();
    const width = (await panel.boundingBox())!.width;
    const full = (await page.locator("#dashboard-slot-0").boundingBox())!;
    const box = (await handle.boundingBox())!;
    await page.mouse.move(box.x + 12, box.y + 12);
    await page.mouse.down();
    await page.mouse.move(box.x - width * 0.8, box.y + 12, { steps: 15 });
    await expect
      .poll(async () => panel.boundingBox())
      .toMatchObject({ width: full.width, x: full.x });
    await page.mouse.up();
    await page.getByRole("button", { name: "Save" }).click();
    await expect(start).toBeVisible();
    const saved = await dashboardLayoutOf(account.request);
    expect(saved.widgets.find((item) => item.content === "latest_invoices")?.cell).toMatchObject({
      x: 0,
      w: 2,
      h: 6,
    });
    await page.reload();
    await start.click();
    await expect
      .poll(async () => panel.boundingBox())
      .toMatchObject({ width: full.width, x: full.x });
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});
