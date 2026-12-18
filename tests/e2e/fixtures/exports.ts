import { expect } from "@playwright/test";
import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type Export = {
  id: number;
  count: number;
  file_name: string;
  locked: boolean;
  status: "pending" | "ready" | "failed";
};

export const createExport = async (
  request: APIRequestContext,
  data: { kind: string; format: string } & Record<string, unknown>,
) => {
  const client = app(request);
  const flash = await client.flashAfter(await client.expectOk("POST", "/exports", data));
  if (!flash.createdExport) throw new Error(`no export flashed: ${JSON.stringify(flash)}`);
  const created = flash.createdExport as Export;
  if (created.status === "ready") return created;
  let completed: Export | undefined;
  await expect
    .poll(
      async () => {
        const { exports } = (await client.props("/exports")) as { exports: Export[] };
        completed = exports.find((entry) => entry.id === created.id);
        return completed?.status;
      },
      { timeout: 20_000 },
    )
    .toBe("ready");
  return completed!;
};
