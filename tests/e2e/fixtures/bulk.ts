import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type BulkResult = {
  done: number[];
  skipped: { id: number; number: string | null; reason: string }[];
};

export const bulk = async (
  request: APIRequestContext,
  kind: "invoices" | "expenses",
  data: { action: string; ids: number[] } & Record<string, unknown>,
): Promise<BulkResult> => {
  const client = app(request);
  const sent = await client.expectOk("POST", `/bulk-${kind}`, data, {
    headers: { Referer: `/${kind}` },
  });
  const flash = await client.flashAfter(sent);
  if (!flash.bulkResult) throw new Error(`no bulkResult flashed: ${JSON.stringify(flash)}`);
  return flash.bulkResult as BulkResult;
};
