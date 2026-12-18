import { expect, test } from "../fixtures/test";

import {
  ACCOUNT_PASSWORD,
  createAccount,
  pageFor,
  renewLoginWithoutConfirmation,
} from "../fixtures/accounts";
import { app } from "../fixtures/app";
import { appearanceOf } from "../fixtures/settings";

test.describe("unsaved settings", () => {
  for (const action of ["cancel", "close", "renew"]) {
    test(`billing edits survive ${action} after password expiry`, async ({ browser }) => {
      const account = await createAccount("Billing");
      const page = await pageFor(browser, account);
      try {
        await page.goto("/settings/company?edit=1");
        const password = page.getByRole("textbox", { name: "Password" });
        await password.fill(ACCOUNT_PASSWORD);
        await page.getByRole("button", { name: "Confirm password" }).click();
        const name = page.getByLabel(/Company name or full name/);
        await name.fill("Nový název");
        await renewLoginWithoutConfirmation(page, account);
        await page.getByRole("button", { name: "Save", exact: true }).click();
        await expect(password).toBeVisible();
        if (action === "renew") {
          await password.fill(ACCOUNT_PASSWORD);
          await page.getByRole("button", { name: "Confirm password" }).click();
          const prompt = page.getByRole("region", { name: "Save your changes?" });
          await expect(prompt).toBeVisible();
          const companyName = async () =>
            (await app(account.request).props("/settings/company")).company.name;
          expect(await companyName()).toBe("Billing s.r.o.");
          await prompt.getByRole("button", { name: "Save", exact: true }).click();
          await expect(page).toHaveURL(/\/settings\/company$/);
          expect(await companyName()).toBe("Nový název");
          return;
        }
        const close = page.getByRole("button", { name: "Close", exact: true });
        if (action === "cancel") {
          await page.getByRole("button", { name: "Cancel", exact: true }).click();
          await expect(name).toHaveValue("Nový název");
        }
        await close.click();
        const prompt = page.getByRole("region", { name: "Save your changes?" });
        await expect(prompt).toBeVisible();
        await prompt.getByRole("button", { name: "Don’t save" }).click();
        expect((await app(account.request).props("/settings/company")).company.name).toBe(
          "Billing s.r.o.",
        );
      } finally {
        await page.context().close();
        await account.request.dispose();
      }
    });
  }

  test("saving QR preferences preserves a layout changed in another tab", async ({ browser }) => {
    const account = await createAccount("Layout");
    const options = await pageFor(browser, account);
    try {
      await options.goto("/settings/appearance?tab=options");
      await options.getByRole("radio", { name: '"QRPLATBA"' }).first().click();
      const layout = await options.context().newPage();
      await layout.goto("/settings/appearance");
      await layout.getByRole("radio", { name: "Choose look Flare" }).click();
      await layout.getByRole("button", { name: "Save" }).click();
      await expect(layout.getByText("The document appearance was saved.").first()).toBeVisible();
      const { appearance: before } = await appearanceOf(account.request);
      expect(before.theme).toBe("flare");
      await options.getByRole("button", { name: "Save" }).click();
      await expect(options.getByText("The document appearance was saved.").first()).toBeVisible();
      const { appearance: after } = await appearanceOf(account.request);
      expect(after.invoice_qr_message).toBe("qrplatba");
      expect(after.theme).toBe(before.theme);
    } finally {
      await options.context().close();
      await account.request.dispose();
    }
  });
});

test("the notice explains immediate logo saves and layout reset keeps the replacement", async ({
  browser,
}) => {
  const account = await createAccount("Brand");
  const page = await pageFor(browser, account);
  const buffer = Buffer.from(
    "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAEhQGAhKmMIQAAAABJRU5ErkJggg==",
    "base64",
  );
  try {
    await page.goto("/settings/appearance");
    await expect(page.getByText(/Images are saved immediately/)).toBeVisible();
    const logo = page.getByLabel("Logo", { exact: true });
    const read = () => app(account.request).props("/settings/appearance");
    await logo.setInputFiles({ name: "first.png", mimeType: "image/png", buffer });
    await expect.poll(async () => (await read()).logo?.name).toBe("first.png");
    await page.reload();
    await page.getByRole("radio", { name: "Choose look Flare" }).click();
    await logo.setInputFiles({ name: "second.png", mimeType: "image/png", buffer });
    await expect.poll(async () => (await read()).logo?.name).toBe("second.png");
    await page.getByRole("button", { name: "Undo changes" }).click();
    await expect(page.getByRole("radio", { name: "Choose look Folio" })).toHaveAttribute(
      "aria-checked",
      "true",
    );
    const saved = await read();
    expect(saved.logo?.name).toBe("second.png");
    expect(saved.appearance.theme).toBe("folio");
  } finally {
    await page.context().close();
    await account.request.dispose();
  }
});
