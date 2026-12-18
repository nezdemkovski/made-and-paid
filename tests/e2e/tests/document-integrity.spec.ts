import { expect, test } from "../fixtures/test";

import type { Page, Request } from "@playwright/test";

import { app } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";

const documents = [
  { path: "invoices", submit: "Create invoice" },
  { path: "estimates", submit: "Create estimate" },
  { path: "expenses", submit: "Add expense" },
];

for (const { path, submit } of documents) {
  const submissions = (page: Page) => {
    const writes: Request[] = [];
    page.on("request", (req) => {
      if (
        ["POST", "PUT"].includes(req.method()) &&
        new RegExp(`^/${path}(/\\d+)?$`).test(new URL(req.url()).pathname) &&
        !req.headers()["x-inertia-partial-data"]
      )
        writes.push(req);
    });
    return writes;
  };

  test.describe(`${path} form integrity`, () => {
    test.beforeEach(async ({ page, request }) => {
      const contact = path === "expenses" ? null : await createContact(request);
      await page.goto(`/${path}/create`);
      if (contact) {
        await page.getByRole("combobox", { name: "Client" }).fill(contact.name);
        await page.getByRole("option", { name: new RegExp(contact.name) }).click();
        await page.getByRole("textbox", { name: "Description" }).fill("Konzultace");
      }
      await page.getByRole("textbox", { name: "Unit price" }).fill("450");
    });

    for (const action of ["Enter", "Save"]) {
      test(`retains invalid issue date and blocks ${action}`, async ({ page }) => {
        const date = page.locator(path === "expenses" ? "#issued" : "#issuedOn");
        const save = page.getByRole("button", { name: submit, exact: true });
        const writes = submissions(page);
        await date.fill("31.02.2026");
        if (action === "Enter") {
          await date.press("Enter");
          await page.keyboard.press("Tab");
        } else if (await save.isEnabled()) await save.click();
        await expect
          .poll(
            async () =>
              writes.length ||
              !(await date.isVisible()) ||
              (await date.inputValue()) !== "31.02.2026" ||
              (await date.getAttribute("aria-invalid")) === "true",
          )
          .toBeTruthy();
        expect(writes.map((req) => req.postDataJSON().issued_on)).toEqual([]);
        expect(await date.inputValue()).toBe("31.02.2026");
        await expect(date).toHaveAttribute("aria-invalid", "true");
      });
    }

    test("keeps a pending receipt when saving", async ({ page, request }) => {
      if (path === "invoices") await page.getByRole("button", { name: "More options" }).click();
      const upload = Promise.withResolvers<void>();
      await page.route("**/files", async (route) => {
        await upload.promise;
        await route.continue();
      });
      const name = "receipt.pdf";
      const save = page.getByRole("button", { name: submit, exact: true });
      const started = page.waitForRequest("**/files");
      const file = page.getByRole("link", { name });
      let blocked;
      try {
        await page.getByLabel("Choose files…").setInputFiles({
          name,
          mimeType: "application/pdf",
          buffer: Buffer.from("%PDF-1.4\n% e2e\n"),
        });
        await started;
        blocked = await save.isDisabled();
        if (!blocked) await save.click();
      } finally {
        upload.resolve();
      }
      if (blocked) {
        await expect(file).toBeVisible();
        await save.click();
      }
      await expect(page).toHaveURL(new RegExp(`/${path}/\\d+$`));
      const saved = await app(request).props(new URL(page.url()).pathname);
      expect(saved[path.slice(0, -1)].attachments).toEqual([expect.objectContaining({ name })]);
    });

    for (const [raw, parsed] of [
      ["1,250.00", "1250"],
      ["CZK 250", "250"],
    ]) {
      test(`never replaces ${raw} with zero`, async ({ page }) => {
        const price = page.getByRole("textbox", { name: "Unit price" });
        const writes = submissions(page);
        const save = page.getByRole("button", { name: submit, exact: true });
        await price.fill(raw);
        if (await save.isEnabled()) await save.click();
        await expect
          .poll(
            async () =>
              writes.length ||
              (await price.and(page.locator('[aria-invalid="true"], :invalid')).count()),
          )
          .toBeGreaterThan(0);
        if (writes.length) {
          expect(writes[0].postDataJSON().lines[0].unit_price).toMatch(
            new RegExp(`^${parsed}(?:\\.0+)?$`),
          );
        } else {
          await expect(price).toHaveValue(raw);
        }
      });
    }
  });
}
