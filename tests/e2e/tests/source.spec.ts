import { expect, test } from "../fixtures/test";

const repo = process.env.VITE_SOURCE_REPOSITORY || "https://github.com/nezdemkovski/made-and-paid";
const sha = process.env.VITE_SOURCE_REVISION;
const source = sha ? `${repo}/tree/${sha}` : repo;

test("the account menu links to the source of the running build", async ({ page }) => {
  await page.goto("/dashboard");
  await page.getByRole("button", { name: "Demo s.r.o.", exact: true }).click();
  await expect(page.getByRole("menuitem", { name: "Source code" })).toHaveAttribute("href", source);
});

test.describe("public source access", () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  test("the landing page links to the same build", async ({ page }) => {
    await page.goto("/");
    await expect(page.getByRole("link", { name: "Open source", exact: true })).toHaveAttribute(
      "href",
      source,
    );
    await expect(page.getByRole("link", { name: "GitHub", exact: true })).toHaveAttribute(
      "href",
      source,
    );
  });
});
