import type { APIRequestContext } from "@playwright/test";

import { webUrl } from "../scripts/stack";
import { app } from "./app";

export type StoredFile = { id: number; name: string; [key: string]: unknown };

export const uploadFile = async (
  request: APIRequestContext,
  name: string,
  mimeType = "application/pdf",
  buffer = Buffer.from("%PDF-1.4\n"),
) => {
  const client = app(request);
  const sent = await client.send("POST", "/files", undefined, {
    multipart: { file: { name, mimeType, buffer } },
    headers: { Referer: `${webUrl}/invoices/create` },
  });
  if (sent.status >= 400) return { sent, file: null };
  const flash = await client.flashAfter(sent);
  const flashed = flash.uploadedFile;
  const file = (typeof flashed === "string" ? JSON.parse(flashed) : flashed) as
    | StoredFile
    | undefined;
  if (!file) throw new Error(`POST /files flashed no uploadedFile: ${JSON.stringify(flash)}`);
  return { sent, file };
};
