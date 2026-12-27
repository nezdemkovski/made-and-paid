import { ACCOUNT_PASSWORD, createAccount, pageFor } from "../fixtures/accounts";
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
    await client.expectOk("POST", "/settings/user/confirm-password", {
      password: ACCOUNT_PASSWORD,
    });
    await client.expectOk("POST", "/settings/user/two-factor");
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
    await page.getByLabel("Verification code").fill(totp(enrolment.secret, Date.now() + 30_000));
    await page.getByRole("button", { name: "Verify" }).click();
    await page.locator("summary").click();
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

test("full assistant permissions stay collapsed and edits only affect the chosen company", async ({
  browser,
  request,
}) => {
  const owner = await createAccount("Studio");
  const page = await pageFor(browser, owner);
  try {
    const { scopes_supported: scopes } = await (
      await request.get("/.well-known/oauth-authorization-server")
    ).json();
    const scope = scopes.join(" ");
    await beginConnection(page, request, scope);
    const studio = page.getByRole("region", { name: "Studio s.r.o." });
    await expect(studio.getByRole("switch").first()).toBeChecked();
    await expect(studio.getByText("Company details", { exact: true })).toBeHidden();
    await app(page.request).expectOk("POST", "/settings/accounts", {
      country: "DE",
      name: "Zweite GmbH",
    });
    const complete = await beginConnection(page, request, scope);
    const second = page.getByRole("region", { name: "Zweite GmbH" });
    for (const company of [studio, second]) {
      await company.getByRole("switch").click();
      await expect(company.locator("strong")).toHaveText(
        "Can make changes · You confirm emails, automatic invoicing, recipient changes",
      );
      await expect(company.getByText("Company details", { exact: true })).toBeHidden();
    }
    const summary = studio.locator("summary");
    await summary.press("Enter");
    const changes = studio.getByRole("group", { name: "Can make changes" });
    await changes.getByText("Clear all").click();
    await changes.getByText("Select all").click();
    await expect(studio.getByRole("switch", { name: "Record payments" })).toBeChecked();
    await changes.getByText("Clear all").click();
    await studio.getByRole("group", { name: "Read access" }).getByText("Clear all").click();
    await expect(page.getByRole("button", { name: "Connect app" })).toBeDisabled();
    await studio.getByRole("switch", { name: "Company details" }).click();
    await summary.press("Space");
    await expect(studio.getByText("Read only", { exact: true })).toBeVisible();
    await expect(studio.getByText("15 minutes")).toBeVisible();
    await expect(second.getByText(/including after sign-out/)).toBeVisible();
    await expect(second.locator("strong")).toHaveText(
      "Can make changes · You confirm emails, automatic invoicing, recipient changes",
    );
    await summary.press("Enter");
    await expect(studio.getByRole("switch", { name: "Company details" })).toBeChecked();
    await expect(studio.getByRole("switch", { name: "Record payments" })).not.toBeChecked();
    const studioId = Number(await studio.locator("[data-company]").getAttribute("data-company"));
    const secondId = Number(await second.locator("[data-company]").getAttribute("data-company"));
    const sent = page.waitForRequest(
      (r) => r.method() === "POST" && r.url().endsWith("/oauth/authorize"),
    );
    await page.getByRole("button", { name: "Connect app" }).click();
    const { companies } = (await sent).postDataJSON();
    expect(companies).toHaveLength(2);
    expect(companies).toContainEqual({ account_id: studioId, scopes: ["company:read"] });
    const other = companies.find((c: { account_id: number }) => c.account_id === secondId);
    expect(other.scopes.toSorted()).toEqual(scopes.toSorted());
    const { redeem } = await complete();
    expect((await redeem()).status()).toBe(200);
  } finally {
    await page.close();
    await owner.request.dispose();
  }
});

test("German consent keeps long return addresses and full permissions within the mobile viewport", async ({
  browser,
  request,
}) => {
  const owner = await createAccount("Studio");
  const page = await pageFor(browser, owner);
  try {
    const callback = "https://assistant.example/" + "a".repeat(180);
    const registration = await request.post("/mcp/register", {
      data: {
        client_name: "Studio AI",
        grant_types: ["authorization_code", "refresh_token"],
        token_endpoint_auth_method: "none",
        redirect_uris: [callback],
      },
    });
    const { client_id: client } = await registration.json();
    const { scopes_supported } = await (
      await request.get("/.well-known/oauth-authorization-server")
    ).json();
    await page.addInitScript(() => localStorage.setItem("language", "de-DE"));
    await page.setViewportSize({ width: 320, height: 568 });
    for (const multiple of [false, true]) {
      if (multiple)
        await app(page.request).expectOk("POST", "/settings/accounts", {
          country: "US",
          name: "West Studio",
        });
      await beginConnection(page, request, scopes_supported.join(" "), { client, callback });
      await expect(page.getByRole("alert").filter({ hasText: callback })).toBeVisible();
      if (multiple)
        for (const company of await page.locator("[data-company]").all())
          await company.press("Space");
      const details = page.locator("summary").filter({ hasText: "Berechtigungen prüfen" });
      await expect(details).toHaveCount(multiple ? 2 : 1);
      await details.first().press("Enter");
      await expect(page.getByRole("group", { name: "Lesezugriff" })).toBeVisible();
      if (multiple) await details.last().press("Enter");
      const companies = page.getByRole("region").filter({ has: details });
      await expect(companies).toHaveCount(multiple ? 2 : 1);
      for (const company of await companies.all()) {
        await company.locator("summary").focus();
        const switches = company.getByRole("switch");
        await expect(switches).toHaveCount(scopes_supported.length + 1);
        const controls = company
          .locator("details")
          .getByRole("switch")
          .or(company.getByRole("button"));
        await expect(controls.first()).toBeVisible();
        for (const control of await controls.all()) {
          await page.keyboard.press("Tab");
          await expect(control).toBeFocused();
          expect(
            await control.evaluate((el) => {
              const rect = el.getBoundingClientRect();
              return el.contains(
                document.elementFromPoint(rect.x + rect.width / 2, rect.y + rect.height / 2),
              );
            }),
          ).toBe(true);
        }
      }
      for (const name of ["Ablehnen", "App verbinden"])
        await expect(page.getByRole("button", { name })).toBeInViewport({ ratio: 1 });
      expect(await page.evaluate(() => document.documentElement.scrollWidth)).toBeLessThanOrEqual(
        320,
      );
    }
  } finally {
    await page.close();
    await owner.request.dispose();
  }
});

test("collapsed companies distinguish direct issuance from email requiring approval", async ({
  browser,
  request,
}) => {
  const owner = await createAccount("Studio");
  const page = await pageFor(browser, owner);
  try {
    await beginConnection(page, request, "mail:send");
    await expect(page.getByRole("region", { name: "Studio s.r.o." }).locator("strong")).toHaveText(
      "Email with your approval",
    );
    await page.getByText("Review permissions").click();
    await expect(
      page.getByRole("switch", { name: "Email documents with your approval" }),
    ).toBeChecked();
    await app(page.request).expectOk("POST", "/settings/accounts", {
      country: "DE",
      name: "North",
    });
    await beginConnection(page, request, "invoices:issue mail:send");
    for (const [name, remove, summary] of [
      ["Studio s.r.o.", "Email documents", "Can make changes"],
      ["North", "Issue invoices, estimates and tax documents", "Email with your approval"],
    ] as const) {
      const company = page.getByRole("region", { name });
      await company.getByRole("switch").click();
      const details = company.locator("summary");
      await details.click();
      await company.getByRole("switch", { name: remove }).click();
      await details.click();
      await expect(company.locator("strong")).toHaveText(summary);
    }
  } finally {
    await page.close();
    await owner.request.dispose();
  }
});
