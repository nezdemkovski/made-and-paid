import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export const tagDocument = (
  request: APIRequestContext,
  kind: "invoices" | "expenses" | "estimates",
  id: number,
  tags: string[],
) => app(request).expectOk("PUT", `/${kind}/${id}/tags`, { tags });
