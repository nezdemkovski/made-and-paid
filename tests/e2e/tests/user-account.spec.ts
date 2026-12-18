import { request as playwrightRequest } from "@playwright/test";
import { expect, test } from "../fixtures/test";
import { addDays, app, endOfMonth } from "../fixtures/app";
import type { Page } from "@playwright/test";

import { ACCOUNT_PASSWORD, createAccount, newSession, pageFor, signIn } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { runJob } from "../fixtures/jobs";
import { mailsTo } from "../fixtures/mail";
import { webUrl } from "../scripts/stack";

test.describe.configure({ mode: "serial" });

let account: Account;
let page: Page;

test.beforeAll(async ({ browser }) => {
  account = await createAccount("User");
  page = await pageFor(browser, account);
});

test.afterAll(async () => {
  await page?.close();
  await account?.request.dispose();
});

test("user account: links, accounts, important events and sign-ins", async () => {
  const other = await playwrightRequest.newContext({
    baseURL: webUrl,
    storageState: { cookies: [], origins: [] },
    extraHTTPHeaders: { "user-agent": "Mozilla/5.0 (Windows NT 10.0) Firefox/140.0" },
  });
  const signedIn = await signIn(other, { email: account.email, password: ACCOUNT_PASSWORD });
  expect(signedIn.location, signedIn.text).toMatch(/\/dashboard$/);

  await page.goto("/settings/user");
  await expect(page.getByRole("heading", { name: "User account", level: 1 })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Personal details" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Sign-in details" })).toBeVisible();

  const nav = page.getByRole("navigation", { name: "My profile" });
  for (const link of [
    "Two-factor authentication",
    "Active sessions",
    "Security history",
    "My companies",
    "Appearance & language",
  ]) {
    await expect(nav.getByRole("link", { name: link })).toBeVisible();
  }
  await nav.getByRole("link", { name: "My companies" }).click();
  const company = page.locator("main nav").getByRole("button", { name: /User s\.r\.o\..*Default/ });
  await expect(company).toHaveAttribute("aria-pressed", "true");
  await expect(page.getByRole("region", { name: "User s.r.o." })).toContainText("Owner");

  await page.goto("/settings/user/events");
  await expect(page.getByText("User added")).toBeVisible();
  await expect(page.getByText("Signed in on the web").first()).toBeVisible();

  await page.goto("/settings/user/sessions");
  const firefox = page.getByRole("listitem").filter({ hasText: "Firefox 140.0 Windows" });
  await expect(firefox).toBeVisible();
  await firefox.getByRole("button", { name: "Sign out", exact: true }).click();
  await expect(page.getByText("Session ended.")).toBeVisible();
  await expect(page.getByText("Firefox 140.0 Windows")).toHaveCount(0);
  const after = await other.get("/dashboard", { maxRedirects: 0 });
  expect(after.headers()["location"]).toMatch(/\/login$/);
  await other.dispose();
});

test("personal details: full name and the monthly summary", async () => {
  await page.goto("/settings/user");
  const personal = page.getByRole("region", { name: "Personal details" });
  await personal.getByLabel("Full name").fill("Jana Nováková");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Personal details saved.")).toBeVisible();
  await expect(page.getByRole("heading", { name: "Jana Nováková" })).toBeVisible();
});

test("the monthly summary can be switched off and is sent by email", async () => {
  await app(account.request).expectOk("PUT", "/settings/interface", {
    app_theme: "auto",
    language: "en",
  });
  runJob("notifications:send-monthly-summaries", addDays(endOfMonth(), 1));

  await page.goto("/settings/user");
  const personal = page.getByRole("region", { name: "Personal details" });
  const monthly = personal.getByRole("switch", { name: "Monthly summary by email?" });
  await expect(monthly).toBeChecked();
  await monthly.click();
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("Monthly emails turned off")).toBeVisible();

  const summary = (await mailsTo(account.email)).find((m) =>
    m.subject.startsWith("Monthly summary for "),
  );
  expect(summary?.subject).toMatch(/^Monthly summary for /);
  expect(summary?.text).toContain("Invoiced:");
});

test("sign-in details: wrong password refused, email and password changed", async () => {
  await page.goto("/settings/user");
  const security = page.getByRole("region", { name: "Sign-in details" });
  await page.getByLabel("Full name").fill("Eva Malá");
  await security.getByRole("button", { name: "Change email" }).click();
  await expect(security.getByLabel("New password")).toHaveCount(0);
  const email = `zmena-${Date.now()}@fakturace.test`;
  await security.getByRole("textbox", { name: "Current password" }).fill("spatne-heslo-123");
  await security.getByRole("textbox", { name: "Email" }).fill(email);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The password is incorrect.")).toBeVisible();
  await expect(page.getByLabel("Full name")).toHaveValue("Eva Malá");

  await security.getByRole("button", { name: "Change password" }).click();
  await security.getByRole("textbox", { name: "Current password" }).fill(ACCOUNT_PASSWORD);
  await security.getByRole("textbox", { name: "New password" }).fill("nove-heslo-12345");
  await page.getByLabel("Full name").fill("   ");
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByLabel("Full name")).toHaveAttribute("aria-invalid", "true");
  await expect(security.getByRole("textbox", { name: "Email" })).toHaveValue(email);
  await page.getByLabel("Full name").fill("Eva Malá");
  await security.getByRole("textbox", { name: "Current password" }).fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Save" }).click();
  await expect(page.getByText("The sign-in details were saved.")).toBeVisible();
  await expect(page.getByRole("main").getByText(email)).toBeVisible();
  await expect(page.getByRole("heading", { name: "Eva Malá" })).toBeVisible();
  await expect(page.getByRole("button", { name: "Undo changes" })).toHaveCount(0);
  await page.goto("/settings/user/events");
  await expect(page.getByText("Sign-in email changed")).toBeVisible();
  await expect(page.getByText("Password changed")).toBeVisible();
  await expect(page.getByText("Monthly summaries disabled")).toBeVisible();

  const fresh = await newSession();
  const signedIn = await signIn(fresh, { email, password: "nove-heslo-12345" });
  expect(signedIn.location, signedIn.text).toMatch(/\/dashboard$/);
  await fresh.dispose();
});
