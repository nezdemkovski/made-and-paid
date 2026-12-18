import { ACCOUNT_PASSWORD, createAccount } from "../fixtures/accounts";
import { app } from "../fixtures/app";
import { beginConnection, listTools } from "../fixtures/mcp";
import { expect, test } from "../fixtures/test";
import { totp } from "../fixtures/totp";
import { TEST_USER } from "../fixtures/user";

for (const replay of ["authorization_code", "refresh_token"] as const) {
  test("only one concurrent redemption succeeds for " + replay, async ({ page, request }) => {
    if (replay === "authorization_code") await page.context().clearCookies();
    const complete = await beginConnection(page, request, "company:read offline_access");
    if (replay === "authorization_code") {
      await expect(page).toHaveURL(/\/login/);
      await page.locator("#email").fill(TEST_USER.email);
      await page.locator("#password").fill(TEST_USER.password);
      await page.locator("form button[type=submit]").click();
    }
    await expect(page.getByRole("heading", { name: /MCP Inspector/ })).toBeVisible();
    const reload = await app(page.request).page(page.url(), {
      "X-Inertia-Partial-Component": "Auth/MCPConsent",
      "X-Inertia-Partial-Data": "inboxCount,todos",
    });
    expect(reload.props).not.toHaveProperty("nonce");
    const select = page.locator("[data-company]").first();
    if (!(await select.isChecked())) await select.click();
    await page.getByRole("button", { name: /Povolit čtení|Allow read access/ }).click();
    const { redeem, refresh } = await complete();
    const prepareRefresh = async () => {
      const initial = await redeem();
      expect(initial.status()).toBe(200);
      const { refresh_token } = await initial.json();
      return () => refresh(refresh_token);
    };
    const run = replay === "authorization_code" ? redeem : await prepareRefresh();
    const responses = await Promise.all([run(), run()]);
    expect(responses.map((r) => r.status()).toSorted()).toEqual([200, 400]);
    const issued = await responses.find((r) => r.ok())!.json();
    expect((await listTools(request, issued.access_token)).status()).toBe(401);
  });
}

test("two-factor login returns to the requested assistant permissions before granting access", async ({
  page,
  request,
}) => {
  const owner = await createAccount("Propojení");
  try {
    const client = app(owner.request);
    await client.expectOk("POST", "/settings/user/two-factor", { password: ACCOUNT_PASSWORD });
    const { enrolment } = await client.props("/settings/user/two-factor");
    await client.expectOk("POST", "/settings/user/two-factor/confirm", {
      code: totp(enrolment.secret),
    });
    await page.context().clearCookies();
    const complete = await beginConnection(page, request, "company:read");
    await page.locator("#email").fill(owner.email);
    await page.locator("#password").fill(ACCOUNT_PASSWORD);
    await page.locator("form button[type=submit]").click();
    await expect(page.getByLabel("Verification code")).toBeVisible();
    await expect(page.getByRole("button", { name: "Allow read access" })).toHaveCount(0);
    await page.getByLabel("Verification code").fill(totp(enrolment.secret));
    await page.getByRole("button", { name: "Verify" }).click();
    await expect(page.getByText("Company details", { exact: true })).toBeVisible();
    await expect(page.getByRole("switch", { name: "Propojení" })).toBeChecked();
    await page.getByRole("button", { name: "Allow read access" }).click();
    const { redeem } = await complete();
    const token = await redeem();
    expect(token.status()).toBe(200);
    expect((await listTools(request, (await token.json()).access_token)).status()).toBe(200);
  } finally {
    await owner.request.dispose();
  }
});

test("declining a connection returns the original state without issuing a code", async ({
  page,
  request,
}) => {
  await beginConnection(page, request, "contacts:write");
  const params = new URL(page.url()).searchParams;
  await page.getByRole("button", { name: "Decline" }).click();
  await page.waitForURL(params.get("redirect_uri") + "?*");
  const result = new URL(page.url()).searchParams;
  expect(result.get("state")).toBe(params.get("state"));
  expect(result.get("error")).toBe("access_denied");
  expect(result.has("code")).toBe(false);
});

test("an automatically registered assistant cannot present its name as verified", async ({
  page,
  request,
}) => {
  const callback = "https://assistant.example/callback";
  const registration = await request.post("/mcp/register", {
    data: {
      client_name: "MCP Inspector",
      token_endpoint_auth_method: "none",
      redirect_uris: [callback],
    },
  });
  expect(registration.status()).toBe(201);
  const { client_id: client } = await registration.json();
  await beginConnection(page, request, "company:read", { client, callback });
  await expect(
    page.getByRole("heading", { name: /Zkontrolujte připojení|Review this connection/ }),
  ).toBeVisible();
  const warning = page
    .getByRole("alert")
    .filter({ hasText: /Neověřený asistent|Unverified assistant/ });
  await expect(warning).toContainText("MCP Inspector");
  await expect(warning).toContainText(client);
  await expect(warning).toContainText(callback);
  await page.getByRole("button", { name: /Zamítnout|Decline/ }).click();
  await page.waitForURL(callback + "?*");
  const result = new URL(page.url()).searchParams;
  expect(result.get("error")).toBe("access_denied");
  expect(result.has("code")).toBe(false);
});
