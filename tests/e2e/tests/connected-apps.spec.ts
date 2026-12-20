import { createAccount, pageFor } from "../fixtures/accounts";
import { app } from "../fixtures/app";
import { beginConnection, listTools } from "../fixtures/mcp";
import { expect, test } from "../fixtures/test";

test("disconnecting an assistant only revokes the selected company's access", async ({
  browser,
  request,
}) => {
  const owner = await createAccount("První firma", { name: "První firma" });
  const page = await pageFor(browser, owner);
  try {
    await app(page.request).expectOk("POST", "/settings/accounts", {
      country: "DE",
      name: "Zweite GmbH",
    });
    const first = await beginConnection(page, request, "contacts:write offline_access");
    await page.getByRole("switch", { name: "První firma" }).click();
    await page.getByText("Review permissions").click();
    await expect(page.getByText("Create and edit contacts")).toBeVisible();
    await expect(page.getByText(/You approve changes to recipients/)).toBeVisible();
    await page.getByRole("button", { name: "Connect app" }).click();
    const { redeem, refresh } = await first();
    const { access_token, refresh_token } = await (await redeem()).json();
    const tools = await listTools(request, access_token);
    expect(
      (await tools.json()).result.tools.map((tool: { name: string }) => tool.name).toSorted(),
    ).toEqual(["create_contact", "update_contact"]);

    const other = await beginConnection(page, request, "company:read");
    await page.getByRole("switch", { name: "Zweite GmbH" }).click();
    await page.getByRole("button", { name: "Allow read access" }).click();
    const otherCode = await other();
    const second = await (await otherCode.redeem()).json();

    const create = async (token: string, key = "company-contact") => {
      const response = await request.post("/mcp", {
        headers: {
          Authorization: `Bearer ${token}`,
          Accept: "application/json, text/event-stream",
        },
        data: {
          jsonrpc: "2.0",
          id: 1,
          method: "tools/call",
          params: {
            name: "create_contact",
            arguments: { request_id: key, input: { name: key, country: "CZ" } },
          },
        },
      });
      return response.json();
    };
    const [created, denied] = await Promise.all([
      create(access_token),
      create(second.access_token),
    ]);
    expect(denied.error.code).toBe(-32602);
    const saved = created.result.structuredContent;
    expect(saved).not.toHaveProperty("approval_url");
    expect(saved.id).toBeGreaterThan(0);
    expect((await create(access_token)).result.structuredContent.id).toBe(saved.id);

    const batch = async () =>
      Promise.all(
        Array.from({ length: 10 }, (_, index) => create(access_token, `contact-${index}`)),
      );
    const ids = (await batch()).map((response) => response.result.structuredContent.id);
    expect(new Set(ids).size).toBe(10);
    expect((await batch()).map((response) => response.result.structuredContent.id)).toEqual(ids);

    await page.goto("/settings");
    const assistants = page.getByRole("link", { name: "AI assistants", exact: true });
    await expect(assistants).toBeVisible();
    await expect(assistants).toHaveAttribute("href", "/settings/user/connected-apps");
    await page.getByRole("searchbox").fill("mcp");
    await page.getByRole("link", { name: "AI assistants" }).click();
    await expect(page).toHaveURL(/\/user\/connected-apps$/);
    await page.getByRole("button", { name: "MCP Inspector První firma" }).click();
    const card = page.getByRole("article").filter({ hasText: "První firma" });
    await expect(card.getByRole("heading", { name: "MCP Inspector" })).toBeVisible();
    await expect(card.locator("dl time")).toHaveCount(3);
    await card.locator("summary").click();
    await expect(card.getByText("Create contact").first()).toBeVisible();
    await expect(card.getByText("Create and edit contacts")).toBeVisible();
    await expect(card.getByText("Renew access after sign-out")).toBeVisible();
    await card.getByRole("button", { name: "Disconnect" }).click();
    await expect(page.getByRole("dialog")).toHaveCount(1);
    const decision = page.getByRole("region", {
      name: /Disconnect MCP Inspector from První firma/,
    });
    await decision.getByRole("button", { name: "Disconnect" }).click();
    await expect(card).toHaveCount(0);
    await page.getByRole("button", { name: "MCP Inspector Zweite GmbH" }).click();
    await expect(page.getByRole("article")).toContainText("Zweite GmbH");
    expect((await listTools(request, access_token)).status()).toBe(401);
    expect((await refresh(refresh_token)).status()).toBe(400);
    expect((await listTools(request, second.access_token)).status()).toBe(200);

    await page.evaluate(() => localStorage.setItem("language", "en"));
    await page.setViewportSize({ width: 375, height: 720 });
    await page.reload();
    await expect(page.getByRole("heading", { name: "AI assistants" })).toBeVisible();
    await page.locator("article summary").click();
    await expect(page.getByText("Company details", { exact: true })).toBeVisible();
    await page.getByRole("button", { name: "Disconnect" }).click();
    await page.getByRole("button", { name: "Cancel" }).click();
    await expect(page.getByRole("article")).toContainText("Zweite GmbH");
    expect((await listTools(request, second.access_token)).status()).toBe(200);
  } finally {
    await page.context().close();
    await owner.request.dispose();
  }
});

test("choosing fewer permissions and restricting a connected assistant", async ({
  browser,
  request,
}) => {
  const owner = await createAccount("Access", { name: "Access" });
  const page = await pageFor(browser, owner);
  try {
    const start = await beginConnection(
      page,
      request,
      "company:read contacts:read contacts:write offline_access",
    );
    await page.getByText("Review permissions").click();
    await page.getByRole("switch", { name: "Create and edit contacts" }).click();
    await page.getByRole("button", { name: "Allow read access" }).click();
    const { redeem, refresh } = await start();
    const pair = await (await redeem()).json();
    const names = async (token: string) =>
      (await (await listTools(request, token)).json()).result.tools.map(
        (tool: { name: string }) => tool.name,
      );
    expect(await names(pair.access_token)).not.toContain("create_contact");
    expect(await names(pair.access_token)).toContain("find_contacts");
    await page.goto("/settings/user/connected-apps");
    await page.evaluate(() => localStorage.setItem("language", "en"));
    await page.reload();
    await page.getByRole("switch", { name: "Contact details" }).click();
    await page.getByRole("button", { name: "Save", exact: true }).click();
    await expect(page.getByRole("switch", { name: "Contact details" })).toHaveCount(0);
    expect(await names(pair.access_token)).toEqual(["get_company_context"]);
    expect(await names((await (await refresh(pair.refresh_token)).json()).access_token)).toEqual([
      "get_company_context",
    ]);
    await page.getByRole("button", { name: /Connect an assistant/ }).click();
    await expect(page.getByText(/claude mcp add/)).toBeHidden();
    await expect(page.getByText(/CIMD|DCR|OAuth|MCP server URL/)).toHaveCount(0);
    await page.locator("summary").filter({ hasText: "ChatGPT" }).click();
    await expect(page.getByText(/For ChatGPT, open Made & Paid/)).toBeVisible();
    await page.locator("summary").filter({ hasText: "Claude Code" }).click();
    await expect(page.getByText(/claude mcp add .* made-and-paid http/)).toBeVisible();
    await expect(page.getByText("claude mcp login made-and-paid", { exact: true })).toBeVisible();
    await page.goto("/settings/members");
    await page
      .getByRole("switch", { name: "Allow AI assistants for this company", exact: true })
      .click();
    await page.getByRole("button", { name: "Disable and disconnect" }).click();
    await expect(
      page.getByRole("switch", { name: "Allow AI assistants for this company", exact: true }),
    ).not.toBeChecked();
    await page.goto("/settings/user/connected-apps");
    await expect(page.getByRole("button", { name: /MCP Inspector/ })).toHaveCount(0);
  } finally {
    await page.context().close();
    await owner.request.dispose();
  }
});

test("one assistant keeps distinct permissions when a company is disconnected", async ({
  browser,
  request,
}) => {
  const owner = await createAccount("Studio", { name: "Studio" });
  const page = await pageFor(browser, owner);
  try {
    await page.addInitScript(() => localStorage.setItem("language", "en"));
    await app(page.request).expectOk("POST", "/settings/accounts", {
      country: "DE",
      name: "North GmbH",
    });
    const start = await beginConnection(
      page,
      request,
      "company:read contacts:write offline_access",
    );
    const allow = page.getByRole("button", { name: "Allow read access" });
    await expect(allow).toBeDisabled();
    for (const name of ["Studio", "North GmbH"])
      await page.getByRole("switch", { name, exact: true }).click();
    await page.getByRole("region", { name: "North GmbH" }).locator("summary").click();
    await page
      .getByRole("region", { name: "North GmbH" })
      .getByRole("switch", { name: "Create and edit contacts" })
      .click();
    await page.getByRole("button", { name: "Connect app" }).click();
    const { redeem, refresh } = await start();
    const pair = await (await redeem()).json();
    await page.goto("/settings/user/connected-apps");
    await expect(page.getByRole("button", { name: /MCP Inspector 2 companies/ })).toBeVisible();
    const card = page.getByRole("article");
    await card.getByRole("button", { name: /North GmbH View only/ }).click();
    await expect(card.getByRole("switch", { name: "Create and edit contacts" })).toHaveCount(0);
    await card.getByRole("button", { name: /Studio Can make changes/ }).click();
    await expect(card.getByRole("switch", { name: "Create and edit contacts" })).toBeChecked();
    await card.getByRole("button", { name: "Disconnect", exact: true }).click();
    await page
      .getByRole("region", { name: /Disconnect MCP Inspector/ })
      .getByRole("button", { name: "Disconnect", exact: true })
      .click();
    await expect(card).toContainText("No access through this connection");
    await expect(card).toContainText("North GmbH");
    const renewed = await (await refresh(pair.refresh_token)).json();
    const tools = await (await listTools(request, renewed.access_token)).json();
    expect(tools.result.tools.map((tool: { name: string }) => tool.name).toSorted()).toEqual([
      "get_company_context",
      "list_companies",
    ]);
  } finally {
    await page.context().close();
    await owner.request.dispose();
  }
});
