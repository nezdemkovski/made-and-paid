import { chromium } from "@playwright/test";
import type { FullConfig, Page } from "@playwright/test";

import { app } from "./fixtures/app.ts";
import { TEST_USER } from "./fixtures/user.ts";
import { authFile, webUrl, workerApiAuthFile, workerAuthFile } from "./scripts/stack.ts";

const COMPANY = {
  name: "Demo s.r.o.",
  street: "Testovací 1",
  city: "Praha",
  zip: "110 00",
  country: "CZ",
  vat_mode: "non_vat_payer",
};

const signIn = async (page: Page) => {
  await page.goto("/login");
  await page.locator("#email").fill(TEST_USER.email);
  await page.locator("#password").fill(TEST_USER.password);
  await page.getByRole("checkbox").check();
  await page.locator("form button[type=submit]").click();
  await page.waitForURL((url) => !url.pathname.startsWith("/login"), { timeout: 30_000 });
};

export default async function globalSetup(config: FullConfig) {
  const browser = await chromium.launch();
  const setup = await browser.newContext({ baseURL: webUrl, locale: "cs-CZ" });
  await signIn(await setup.newPage());
  const client = app(setup.request);
  await client.expectOk("POST", "/settings/user/confirm-password", {
    password: TEST_USER.password,
  });
  await client.expectOk("PUT", "/settings/company", COMPANY);
  await setup.close();
  const session = async (path: string) => {
    const context = await browser.newContext({
      baseURL: webUrl,
      locale: "cs-CZ",
      timezoneId: "Europe/Prague",
    });
    await signIn(await context.newPage());
    await context.storageState({ path });
    await context.close();
  };
  const workers = Array.from({ length: Math.max(1, config.workers) }, (_, index) => index);
  await Promise.all([
    session(authFile),
    ...workers.flatMap((index) => [
      session(workerAuthFile(index)),
      session(workerApiAuthFile(index)),
    ]),
  ]);
  await browser.close();
}
