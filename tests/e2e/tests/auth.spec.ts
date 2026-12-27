import { expect, test } from "../fixtures/test";

import { createAccount, invite } from "../fixtures/accounts";
import { app, unique, uniqueEmail } from "../fixtures/app";
import { TEST_USER } from "../fixtures/user";

test.describe("authentication", () => {
  test.use({ storageState: { cookies: [], origins: [] } });

  test("shows the inviting company and locks the invited email before registration", async ({
    page,
  }) => {
    const owner = await createAccount("Invitation");
    try {
      const email = uniqueEmail("invitation");
      const { token, url } = await invite(owner.request, {
        email,
        role: "read",
        sections: ["invoices"],
      });
      await page.goto("/register?invitation=" + encodeURIComponent(token));
      await expect(page).toHaveURL(new URL(url).pathname);
      await expect(
        page.getByRole("heading", { name: "Invitation to Invitation s.r.o." }),
      ).toBeVisible();
      const address = page.getByLabel("Email");
      await expect(address).toHaveValue(email);
      await expect(address).not.toBeEditable();
    } finally {
      await owner.request.dispose();
    }
  });

  test("Back after signing out cannot reopen the company dashboard", async ({ page }) => {
    const account = await createAccount("History");
    await page.context().addCookies((await account.request.storageState()).cookies);
    await account.request.dispose();
    await page.goto("/dashboard");
    await page.getByRole("button", { name: "History s.r.o." }).click();
    await page.getByRole("menuitem", { name: "Sign out" }).click();
    await expect(page).toHaveURL(/\/login$/);
    await page.goBack();
    await expect(page.getByRole("heading", { name: "Sign in to Made & Paid" })).toBeVisible();
    await expect(page).toHaveURL(/\/login$/);
  });

  test("redirects a signed-out visitor to the login page", async ({ page }) => {
    await page.goto("/invoices");
    await expect(page).toHaveURL(/\/login/);
    await expect(page.getByRole("heading", { name: "Sign in to Made & Paid" })).toBeVisible();
  });

  test("rejects a wrong password", async ({ page }) => {
    await page.goto("/login");
    await page.getByLabel("Email").fill(TEST_USER.email);
    const password = page.getByLabel("Password", { exact: true });
    await password.fill("not-the-password");
    await page.getByRole("button", { name: "Show password" }).click();
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
    await expect(page.getByText("These credentials do not match our records.")).toBeVisible();
    await expect(password).toBeFocused();
    await expect(password).toHaveAttribute("type", "password");
    await expect(password).toHaveValue("");
    await expect(page.getByLabel("Email")).toHaveValue(TEST_USER.email);
  });

  test("uses the browser language for a server-rendered reset error", async ({ page }) => {
    await page.addInitScript(() => localStorage.setItem("language", "de-AT"));
    await page.goto("/reset-password/expired?email=expired%40example.test");
    await expect(page.locator("html")).toHaveAttribute("lang", "de-AT");
    await page.locator("#password").fill("synthetic-password-for-reset");

    const result = page.waitForResponse(
      (response) =>
        response.ok() &&
        response.url().includes("/reset-password/expired?") &&
        response.headers()["content-type"]?.includes("application/json") === true,
    );
    await page.locator('button[type="submit"]').click();

    const response = await result;
    const message =
      "Dieser Link ist ungültig oder abgelaufen. Prüfen Sie Ihre E-Mail-Adresse oder fordern Sie einen neuen Link an.";
    const submission = response.request().redirectedFrom();
    expect(await submission?.headerValue("x-interface-language")).toBe("de-AT");
    expect((await response.json()).props.errors.email).toBe(message);
    await expect(page.getByRole("alert").filter({ hasText: message })).toHaveText(message);
  });

  test("signs in and stays signed in across pages", async ({ page }) => {
    await page.goto("/login");
    await page.getByLabel("Email").fill(TEST_USER.email);
    await page.getByLabel("Password", { exact: true }).fill(TEST_USER.password);
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
    await expect(page).toHaveURL("/dashboard");
    await page.getByRole("link", { name: "Invoices", exact: true }).first().click();
    await expect(page).toHaveURL(/\/invoices/);
    await expect(page.getByRole("link", { name: "New invoice" })).toBeVisible();
  });

  test("shows the password on request", async ({ page }) => {
    await page.goto("/login");
    const password = page.getByLabel("Password", { exact: true });
    await password.fill("secret-value");
    await page.getByRole("button", { name: "Show password" }).click();
    await expect(password).toHaveAttribute("type", "text");
    await expect(password).toBeFocused();
    await password.press("Tab");
    await page.keyboard.press("Enter");
    await expect(password).toHaveAttribute("type", "password");
    await expect(password).toHaveValue("secret-value");
  });

  test("offers to resend the reset link and lets the user correct their email", async ({
    page,
  }) => {
    await page.clock.install();
    const email = uniqueEmail("obnova");
    await page.goto("/login");
    await page.getByRole("link", { name: "Forgot your password?" }).click();
    await expect(page).toHaveURL("/forgot-password");
    await page.getByLabel("Email").fill(email);
    await page.getByRole("button", { name: "Send the link" }).click();
    await expect(page.getByRole("heading", { name: "Check your inbox" })).toBeVisible();
    await expect(page.getByLabel("Email")).toHaveValue(email);
    const resend = page.getByRole("button", { name: "Send another link" });
    await expect(resend).toBeDisabled();
    await page.getByLabel("Email").fill("corrected@fakturace.test");
    await expect(page.getByRole("button", { name: "Send the link", exact: true })).toBeEnabled();
    await page.getByLabel("Email").fill(email);
    await expect(resend).toBeDisabled();
    await page.clock.fastForward(61_000);
    await expect(resend).toBeEnabled();
  });

  test("offers a new link if a password reset link is invalid", async ({ page }) => {
    await page.goto("/reset-password/expired?email=expired%40fakturace.test");
    await expect(page.getByLabel("Email")).toHaveValue("expired@fakturace.test");
    await page.getByLabel("New password").fill("obnovene-heslo-2026");
    await page.getByRole("button", { name: "Save the password" }).click();
    await expect(page.getByText(/This link is invalid or expired/)).toBeVisible();
    await page.getByRole("link", { name: "Request a new link" }).click();
    await expect(page).toHaveURL("/forgot-password");
  });

  test("registers a new account through the signup page", async ({ page }) => {
    const email = `${unique("signup").replace(/\W+/g, "-")}@fakturace.test`;
    await page.goto("/register");

    await page.getByLabel(/Company name/).fill("Nová firma s.r.o.");
    await expect(page.locator("#country")).toHaveValue("");
    await expect(page.getByText(/You can’t change the country later/)).toBeVisible();
    await page.locator("#country").selectOption("AQ");
    await expect(page.locator("#local_currency")).toHaveValue("");
    await page.locator("#local_currency").selectOption("EUR");
    await page.locator("#country").selectOption("US");
    await expect(page.locator("#local_currency")).toHaveValue("USD");
    await expect(page.locator("#time_zone")).toHaveValue("America/Chicago");
    await page.locator("#time_zone").selectOption("America/Los_Angeles");
    await page.getByLabel(/^Email/).fill(email);
    await page.getByLabel("Password", { exact: true }).fill("signup-password-1");
    await page.getByRole("button", { name: "Create account" }).click();

    await expect(page).toHaveURL("/dashboard");
    await expect(page.getByRole("button", { name: "Quick create" })).toBeVisible();
    expect((await app(page.context().request).props("/dashboard")).account).toMatchObject({
      time_zone: "America/Los_Angeles",
      local_currency: "USD",
    });
  });
});

test.describe("language selection", () => {
  test.use({ locale: "fr-FR", storageState: { cookies: [], origins: [] } });

  test("uses English for an unsupported language and keeps an explicit Czech selection", async ({
    page,
  }) => {
    await page.goto("/login");
    await expect(page.getByRole("button", { name: "Sign in", exact: true })).toBeVisible();
    await expect(page.locator("html")).toHaveAttribute("lang", "en");
    await page.evaluate(() => localStorage.setItem("language", "cs"));
    await page.reload();
    await expect(page.getByRole("button", { name: "Přihlásit", exact: true })).toBeVisible();
    await expect(page.locator("html")).toHaveAttribute("lang", "cs");
    await page.evaluate(() => localStorage.setItem("language", "unknown"));
    await page.reload();
    await expect(page.getByRole("button", { name: "Sign in", exact: true })).toBeVisible();
  });
});

for (const { locale, language } of [
  { locale: "de-AT", language: "de-AT" },
  { locale: "de-CH", language: "de-DE" },
]) {
  test.describe(`browser language ${locale}`, () => {
    test.use({ locale, storageState: { cookies: [], origins: [] } });

    test(`shows the sign-in page in ${language}`, async ({ page }) => {
      await page.goto("/login");
      await expect(page.getByRole("button", { name: "Anmelden", exact: true })).toBeVisible();
      await expect(page.locator("html")).toHaveAttribute("lang", language);
    });

    test(`keeps ${language} after choosing Deutsch on the landing page`, async ({ page }) => {
      await page.goto("/");
      await page.getByRole("link", { name: "Deutsch", exact: true }).first().click();
      await expect(page).toHaveURL(/\/de$/);
      await page.goto("/login");
      await expect(page.locator("html")).toHaveAttribute("lang", language);
    });
  });
}
