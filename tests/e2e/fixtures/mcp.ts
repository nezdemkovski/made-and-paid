import { createHash, randomBytes } from "node:crypto";
import type { APIRequestContext, Page } from "@playwright/test";
import { expect } from "./test";
import { webUrl } from "../scripts/stack";

const resource = webUrl + "/mcp";

export async function beginConnection(
  page: Page,
  request: APIRequestContext,
  scope: string,
  { client, callback } = {
    client: "made-and-paid-inspector",
    callback: "http://localhost:6274/oauth/callback",
  },
) {
  const verifier = randomBytes(32).toString("base64url");
  const state = randomBytes(16).toString("hex");
  const query = new URLSearchParams({
    response_type: "code",
    client_id: client,
    redirect_uri: callback,
    scope,
    state,
    resource,
    code_challenge: createHash("sha256").update(verifier).digest("base64url"),
    code_challenge_method: "S256",
  });
  await page.route(callback + "?*", (route) => route.fulfill({ status: 200, body: "Connected" }), {
    times: 1,
  });
  await page.goto("/oauth/authorize?" + query);
  const exchange = (fields: Record<string, string>) =>
    request.post("/mcp/token", { form: { resource, client_id: client, ...fields } });
  return async () => {
    await page.waitForURL(callback + "?*");
    const result = new URL(page.url()).searchParams;
    expect(result.get("state")).toBe(state);
    const code = result.get("code");
    if (!code) throw new Error("Missing code");
    return {
      redeem: () =>
        exchange({
          grant_type: "authorization_code",
          code,
          code_verifier: verifier,
          redirect_uri: callback,
        }),
      refresh: (refresh_token: string) => exchange({ grant_type: "refresh_token", refresh_token }),
    };
  };
}

export const listTools = (request: APIRequestContext, token: string) =>
  request.post("/mcp", {
    headers: {
      Authorization: "Bearer " + token,
      Accept: "application/json, text/event-stream",
    },
    data: { jsonrpc: "2.0", id: 1, method: "tools/list" },
  });
