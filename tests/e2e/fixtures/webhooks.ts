import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export const createWebhook = async (
  request: APIRequestContext,
  data: { url: string; active: boolean; auth_header: string | null; events: string[] },
) => {
  const sent = await app(request).expectOk("POST", "/settings/webhooks", data);
  return { id: sent.id! };
};

export const webhookDeliveriesOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/settings/webhooks/${id}`)).deliveries as unknown[];
