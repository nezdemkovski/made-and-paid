import { spawn } from "node:child_process";
import { once } from "node:events";
import { ACCOUNT_PASSWORD, createAccount } from "../fixtures/accounts";
import { mailsTo } from "../fixtures/mail";
import { expect, test } from "../fixtures/test";
import { assertPortFree } from "../scripts/port";
import { appEnv, binary, E2E, stackDir } from "../scripts/stack";

test.use({
  storageState: { cookies: [], origins: [] },
  baseURL: async ({ playwright }, use) => {
    const port = E2E.appPort + 200;
    await assertPortFree(port);
    const url = `http://localhost:${port}`;
    const app = spawn(binary, [], {
      cwd: stackDir,
      stdio: "inherit",
      env: {
        ...process.env,
        ...appEnv(),
        APP_URL: url,
        SERVER_PORT: String(port),
        CACHE_STORE: "database",
      },
    });
    const stopped = once(app, "exit");
    const health = await playwright.request.newContext({ baseURL: url });
    try {
      await expect
        .poll(async () =>
          health.get("/up").then(
            (r) => r.ok(),
            () => false,
          ),
        )
        .toBe(true);
      await use(url);
    } finally {
      await health.dispose();
      app.kill("SIGTERM");
      await stopped;
    }
  },
});

test("a mailed reset link changes the password only once", async ({ page }) => {
  const account = await createAccount("Reset");
  const email = account.email;
  await account.request.dispose();
  await page.goto("/forgot-password");
  await page.getByLabel("Email").fill(email);
  await page.getByRole("button", { name: "Send the link" }).click();
  await expect(page.getByRole("heading", { name: "Check your inbox" })).toBeVisible();
  const resetLink = async () =>
    (await mailsTo(email)).flatMap(
      (mail) => mail.text.match(/https?:\/\/[^\s]+\/reset-password\/[^\s]+/g) ?? [],
    )[0];
  await expect.poll(resetLink, { timeout: 15000 }).toBeTruthy();
  const link = new URL((await resetLink())!);
  expect(link.origin).toBe(new URL(page.url()).origin);
  expect(link.searchParams.get("email")).toBe(email);
  const reset = async (password: string) => {
    await page.goto(link.href);
    await expect(page.getByLabel("Email")).toHaveValue(email);
    await page.getByLabel("New password").fill(password);
    await page.getByRole("button", { name: "Save the password" }).click();
  };
  const replacement = "changed-password-2026";
  await reset(replacement);
  await expect(page).toHaveURL("/login");
  await reset("another-password-2026");
  await expect(page.getByText(/This link is invalid or expired/)).toBeVisible();
  await page.goto("/login");
  await page.getByLabel("Email").fill(email);
  const login = async (password: string) => {
    await page.getByLabel("Password", { exact: true }).fill(password);
    await page.getByRole("button", { name: "Sign in", exact: true }).click();
  };
  await login(ACCOUNT_PASSWORD);
  await expect(page.getByText("These credentials do not match our records.")).toBeVisible();
  await login(replacement);
  await expect(page).toHaveURL("/dashboard");
});
