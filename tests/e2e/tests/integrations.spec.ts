import { createServer } from "node:http";
import type { IncomingHttpHeaders, Server } from "node:http";
import type { AddressInfo } from "node:net";

import { request as playwrightRequest } from "@playwright/test";
import { expect, test } from "../fixtures/test";
import type { APIRequestContext } from "@playwright/test";

import { ACCOUNT_PASSWORD, createAccount } from "../fixtures/accounts";
import type { Account } from "../fixtures/accounts";
import { unique } from "../fixtures/app";
import { createContact } from "../fixtures/contacts";
import { createExpense } from "../fixtures/expenses";
import { createWebhook, webhookDeliveriesOf } from "../fixtures/webhooks";
import { webUrl } from "../scripts/stack";

test.describe.configure({ mode: "serial" });

type Received = { headers: IncomingHttpHeaders; body: Record<string, any> };

let api: APIRequestContext;
let account: Account;
let server: Server;
let port: number;
const received: Received[] = [];
const failing = new Set<string>();

test.beforeAll(async () => {
  server = createServer((req, res) => {
    let data = "";
    req.on("data", (chunk) => (data += chunk));
    req.on("end", () => {
      if (failing.has(req.url ?? "")) {
        res.writeHead(500).end("nope");
        return;
      }
      received.push({ headers: req.headers, body: JSON.parse(data || "{}") });
      res.writeHead(200).end("ok");
    });
  });
  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  port = (server.address() as AddressInfo).port;

  account = await createAccount("Napojení");
  api = account.request;
});

test.afterAll(async () => {
  await api?.dispose();
  await new Promise((resolve) => server?.close(resolve));
});

test.beforeEach(async ({ context }) => {
  await context.clearCookies();
  await context.addCookies((await api.storageState()).cookies);
});

const noCookies = { cookies: [], origins: [] };

const bearer = async (token: string) => {
  const ctx = await playwrightRequest.newContext({
    baseURL: webUrl,
    storageState: noCookies,
    extraHTTPHeaders: { authorization: `Bearer ${token}` },
  });
  return ctx;
};

const exchange = async (clientId: string, clientSecret: string) => {
  const ctx = await playwrightRequest.newContext({ baseURL: webUrl, storageState: noCookies });
  const sent = await ctx.post("/api/oauth/token", {
    form: { grant_type: "client_credentials" },
    headers: {
      authorization: `Basic ${Buffer.from(`${clientId}:${clientSecret}`).toString("base64")}`,
    },
  });
  const body = sent.ok() ? await sent.json() : null;
  await ctx.dispose();
  return { status: sent.status(), body };
};

test("API credentials are shown once, give a token and can be revoked", async ({ page }) => {
  await page.goto("/settings");
  await page.getByRole("link", { name: "API credentials" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await expect(page.getByRole("heading", { level: 1, name: "API access" })).toBeVisible();
  await expect(page.getByRole("heading", { name: "Password confirmation" })).toBeVisible();
  await page.getByRole("textbox", { name: "Password" }).fill(ACCOUNT_PASSWORD);
  await page.getByRole("button", { name: "Confirm password" }).click();
  await expect(page.getByRole("heading", { name: "Password confirmation" })).toHaveCount(0);
  await expect(page.getByRole("heading", { name: "API access", level: 1 })).toBeVisible();

  await page.getByRole("button", { name: "Create credentials" }).click();
  await page.getByLabel("Name").fill("Eshop");
  await page.getByRole("button", { name: "Create credentials" }).click();
  await expect(page.getByText("Credentials created")).toBeVisible();
  const clientId = await page.getByLabel("Client ID").inputValue();
  const clientSecret = await page.getByLabel("Client Secret").inputValue();
  expect(clientId).toMatch(/^[0-9a-f]{40}$/);
  expect(clientSecret).not.toBe("");
  await expect(page.getByRole("cell", { name: "Eshop", exact: true })).toBeVisible();

  await page.reload();
  await expect(page.getByRole("cell", { name: clientId })).toBeVisible();
  await expect(page.getByLabel("Client Secret")).toHaveCount(0);
  await expect(page.getByText(clientSecret)).toHaveCount(0);

  const token = await exchange(clientId, clientSecret);
  expect(token.status).toBe(200);
  expect(token.body).toMatchObject({ token_type: "Bearer", expires_in: 7200 });
  const client = await bearer(token.body.access_token);
  const me = await client.get("/api/user");
  expect(me.ok()).toBeTruthy();
  const user = (await me.json()) as { name: string; accounts: { id: number; role: string }[] };
  expect(user.name).toBe("Napojení");
  expect(user.accounts).toEqual([expect.objectContaining({ role: "owner" })]);
  const own = await client.get(`/api/accounts/${user.accounts[0].id}`);
  expect(own.ok()).toBeTruthy();
  const pages = await client.get("/settings/user/api-credentials", { maxRedirects: 0 });
  expect(pages.headers().location).toMatch(/\/login$/);

  await page.goto("/settings/webhooks");
  const usage = page.getByRole("region", { name: "API requests" });
  await expect(usage.getByRole("term")).toHaveText(["This month", "Last month"]);
  await expect(usage.getByRole("definition")).toHaveText([/^[1-9]\d*$/, "0"]);
  await page.goto("/settings/user/api-credentials");

  await page.getByRole("button", { name: "Revoke Eshop" }).click();
  await page
    .getByRole("region", { name: /Revoke credentials/ })
    .getByRole("button", { name: "Revoke credentials" })
    .click();
  await expect(page.getByText("Credentials revoked")).toBeVisible();
  await page.goto("/settings/user/events");
  await expect(page.getByText("API credential created", { exact: true })).toBeVisible();
  await expect(page.getByText("API credential revoked", { exact: true })).toBeVisible();
  await expect(page.getByText(clientSecret)).toHaveCount(0);
  await expect(page.getByText(clientId)).toHaveCount(0);
  expect((await client.get("/api/user")).status()).toBe(401);
  expect((await exchange(clientId, clientSecret)).status).toBe(401);
  await client.dispose();
});

test("a wrong token is rejected", async () => {
  const client = await bearer("not-a-real-token");
  const sent = await client.get("/api/user");
  expect(sent.status()).toBe(401);
  expect(await sent.json()).toEqual({ error: { code: "UNAUTHORIZED", message: "Unauthorized" } });
  await client.dispose();
});

test("a webhook receives subscribed events with its Authorization header", async ({ page }) => {
  await page.goto("/settings/webhooks");
  await expect(page.getByRole("heading", { name: "Webhooks", level: 1 })).toBeVisible();
  await page.getByRole("button", { name: "Create your first webhook" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await expect(page.getByRole("navigation", { name: "Webhooks" })).toHaveCount(0);

  await expect(page.getByLabel("Webhook URL")).toBeFocused();
  await page.getByLabel("Webhook URL").fill(`http://127.0.0.1:${port}/hook`);
  await page.getByLabel("Authorization").fill("Bearer s3cret");
  await page.getByRole("button", { name: "Invoice", exact: true }).click();
  await expect(page.getByRole("checkbox", { name: "Paid" })).toBeChecked();
  await page.getByRole("button", { name: "Expense", exact: true }).click();
  await expect(page.getByRole("checkbox", { name: "Paid", exact: true })).toHaveCount(2);
  await expect(page.locator("#event-invoice_paid")).toBeChecked();
  await expect(page.locator("#event-expense_paid")).not.toBeChecked();
  await page.getByRole("checkbox", { name: "Check all: Contact" }).check();
  await page.getByRole("button", { name: "Save" }).click();

  await expect(page).toHaveURL(/\/webhooks\/\d+$/);
  await expect(page.getByText("Webhook created")).toBeVisible();

  const name = unique("Klient");
  await createContact(api, { name });

  await expect
    .poll(() => received.find((r) => r.body.event_name === "subject_created"), { timeout: 10_000 })
    .toBeTruthy();
  const hit = received.find((r) => r.body.event_name === "subject_created")!;
  expect(hit.headers.authorization).toBe("Bearer s3cret");
  expect(hit.body.body.name).toBe(name);
  expect(hit.body.webhook_id).toEqual(expect.any(Number));

  await page.reload();
  const row = page.getByRole("row").filter({ hasText: "Contact: Created" });
  await expect(row.getByText("Delivered")).toBeVisible();
  await row.getByRole("button", { name: /Contact: Created/ }).click();
  await expect(page.locator("pre")).toContainText(name);
  await page.getByRole("button", { name: "Delivery history", exact: true }).click();
  await expect(row).toBeHidden();
  await expect(page.getByLabel("Authorization")).toHaveAttribute("type", "password");
  const secret = page.getByRole("region", { name: "Signing secret" });
  await expect(secret.locator("code")).toHaveCount(0);
  await secret.getByRole("button", { name: "Show" }).click();
  await expect(secret.locator("code")).toBeVisible();
});

test("events outside the subscription are not sent", async () => {
  const before = received.length;
  await createExpense(api, { price: "100", name: "Hosting" });
  await new Promise((r) => setTimeout(r, 1500));
  expect(received.slice(before).some((r) => r.body.event_name === "expense_created")).toBe(false);
});

test("searching and retrying a delivery leave the webhook draft alone", async ({ page }) => {
  const hook = await createWebhook(api, {
    url: `http://127.0.0.1:${port}/history`,
    active: true,
    auth_header: null,
    events: ["subject_created"],
  });
  const hits = () => received.filter((r) => r.body.webhook_id === hook.id).length;
  for (let i = 0; i < 4; i++) await createContact(api, { name: unique("History") });
  await expect.poll(hits, { timeout: 10_000 }).toBe(4);
  await page.goto(`/settings/webhooks/${hook.id}`);
  const history = page.getByRole("region", { name: "Delivery history" });
  const search = history.getByRole("searchbox");
  const url = page.getByLabel("Webhook URL");
  const draft = `http://127.0.0.1:${port}/draft`;
  await url.fill(draft);
  await search.fill("subject_created");
  await search.press("Enter");
  await history.getByRole("button", { name: "Next page" }).click();
  await history.getByRole("button", { name: "Send again" }).click();
  await expect.poll(hits, { timeout: 10_000 }).toBe(5);
  await expect(url).toHaveValue(draft);
  await expect(page.getByRole("button", { name: "Save", exact: true })).toBeEnabled();
  await page.getByRole("button", { name: "Undo changes" }).click();
  await expect(url).toHaveValue(/\/history$/);
});

test("a failed delivery waits for a retry and shows the response", async ({ page }) => {
  failing.add("/broken");
  const hook = await createWebhook(api, {
    url: `http://127.0.0.1:${port}/broken`,
    active: true,
    auth_header: null,
    events: ["subject_created"],
  });
  await createContact(api, { name: unique("Neúspěch") });

  await page.goto(`/settings/webhooks/${hook.id}`);
  const row = page.getByRole("row").filter({ hasText: "Contact: Created" });
  await expect(row.getByText("Pending")).toBeVisible();
  await expect(row.getByRole("cell", { name: "500" })).toBeVisible({ timeout: 10_000 });
  await expect(row.getByText(/next attempt/)).toBeVisible();
});

test("an inactive webhook sends nothing", async () => {
  const hook = await createWebhook(api, {
    url: `http://127.0.0.1:${port}/inactive`,
    active: false,
    auth_header: null,
    events: ["subject_created"],
  });
  await createContact(api, { name: unique("Ticho") });
  const deliveries = await webhookDeliveriesOf(api, hook.id);
  expect(deliveries).toEqual([]);
});

const addInactive = (path: string) =>
  createWebhook(api, {
    url: `http://127.0.0.1:${port}/${path}`,
    active: false,
    auth_header: null,
    events: ["invoice_paid"],
  });

test("switches webhook endpoints in place, protects drafts and cancels inline creation", async ({
  page,
}) => {
  const first = await addInactive("orders");
  const second = await addInactive("sales");
  await page.goto(`/settings/webhooks/${first.id}`);
  const nav = page.getByRole("navigation", { name: "Webhooks" });
  const url = page.getByLabel("Webhook URL");
  await expect(nav.getByRole("link", { name: /orders/ })).toHaveAttribute("aria-current", "page");
  await url.fill("https://example.test/unsaved");
  await nav.getByRole("link", { name: /sales/ }).click();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await page.getByRole("button", { name: "Stay" }).click();
  await expect(url).toHaveValue("https://example.test/unsaved");
  await nav.getByRole("link", { name: /sales/ }).click();
  await page.getByRole("button", { name: "Don’t save" }).click();
  await expect(page).toHaveURL(`/settings/webhooks/${second.id}`);
  await expect(url).toHaveValue(/sales$/);
  await nav.getByRole("button", { name: "New webhook" }).click();
  await expect(url).toHaveValue("");
  await page.keyboard.press("Escape");
  await expect(url).toHaveValue(/sales$/);
  await url.fill("https://example.test/renamed");
  await nav.getByRole("link", { name: /orders/ }).click();
  await page.getByRole("button", { name: "Save", exact: true }).click();
  await expect(page).toHaveURL(`/settings/webhooks/${first.id}`);
  await expect(nav.getByRole("link", { name: /renamed/ })).toBeVisible();
  await page.setViewportSize({ width: 375, height: 720 });
  await nav.getByRole("link", { name: /renamed/ }).click();
  await expect(url).toHaveValue("https://example.test/renamed");
  await page.getByRole("button", { name: "Delete webhook" }).click();
  await expect(page.getByRole("dialog")).toHaveCount(1);
  await page
    .getByRole("region", { name: "Delete the webhook?" })
    .getByRole("button", { name: "Delete webhook" })
    .click();
  await expect(page).toHaveURL("/settings/webhooks");
  await expect(nav.getByRole("link", { name: /renamed/ })).toHaveCount(0);
});

test("opens a new webhook from a direct link and finds a saved endpoint on later pages", async ({
  page,
}) => {
  const first = await addInactive("find-me");
  for (let i = 0; i < 10; i++) await addInactive(`sample-${i}`);
  await page.goto("/settings/webhooks/create");
  const nav = page.getByRole("navigation", { name: "Webhooks" });
  const url = page.getByLabel("Webhook URL");
  await expect(url).toHaveValue("");
  await nav.getByRole("searchbox").fill("find-me");
  await nav.getByRole("link", { name: /find-me/ }).click();
  await expect(page).toHaveURL(`/settings/webhooks/${first.id}`);
  await nav.getByRole("button", { name: "New webhook" }).click();
  await url.fill(`http://127.0.0.1:${port}/saved-endpoint`);
  await page.getByRole("switch").click();
  await page.getByRole("button", { name: "Save", exact: true }).click();
  const created = nav.getByRole("link", { name: /saved-endpoint/ });
  await expect(created).toHaveAttribute("aria-current", "page");
  await expect(created).toContainText("Inactive");
  await expect(url).toHaveValue(/saved-endpoint$/);
  await expect(nav.getByRole("button", { name: "Previous page" })).toBeEnabled();
  await expect(page.getByRole("button", { name: "Save", exact: true })).toHaveCount(0);
});
