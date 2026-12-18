import { acceptInvitation, createAccount, invite, pageFor } from "../fixtures/accounts";
import { app, unique } from "../fixtures/app";
import { dashboardLayoutOf } from "../fixtures/dashboard";
import { expect, test } from "../fixtures/test";

test("omits the quick links row when a member cannot use any of its links", async ({ browser }) => {
  const owner = await createAccount("Dashboard shortcuts");
  const widgets = [
    { content: "quick_links", links: [{ href: "/expenses/create" }] },
    { content: "todos" },
  ];
  const email = `${unique("writer").replace(/\W+/g, "-")}@fakturace.test`.toLowerCase();
  const { token } = await invite(owner.request, { email, role: "write", sections: ["invoices"] });
  const request = await acceptInvitation(token, {
    email,
    name: "Writer",
    password: "writer-password-123",
  });
  const page = await pageFor(browser, { email, request });
  try {
    await app(request).expectOk("PUT", "/dashboard/layout", { widgets });
    await page.goto("/dashboard");
    await expect(page.getByRole("heading", { name: "Notifications", exact: true })).toBeVisible();
    await expect(page.getByRole("navigation", { name: "Quick links" })).toHaveCount(0);
    await expect(page.locator(".react-grid-item")).toHaveCount(1);
    await page.getByRole("button", { name: "Customize widgets" }).click();
    await page.getByRole("button", { name: /^Edit links/ }).click();
    const drawer = page.getByRole("dialog", { name: "Edit links" });
    await drawer.getByRole("button", { name: /^Record expense/ }).click();
    await expect(drawer.getByLabel("Web address or app path")).toHaveValue("/expenses/create");
    expect((await dashboardLayoutOf(request)).widgets).toEqual(widgets);
  } finally {
    await page.context().close();
    await request.dispose();
    await owner.request.dispose();
  }
});
