import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type Widget = {
  content: string;
  variant?: string;
  cell?: { x: number; y: number; w: number; h: number };
};
export type Layout = { custom: boolean; widgets: Widget[] };

export const dashboardLayoutOf = async (request: APIRequestContext) =>
  (await app(request).props("/dashboard")).layout as Layout;

export const dashboardPanel = async (
  request: APIRequestContext,
  prop: string,
  widget: Widget,
): Promise<any> => {
  const client = app(request);
  const layout = await dashboardLayoutOf(request);
  const shown = layout.widgets.some(
    (w) => w.content === widget.content && (!widget.variant || w.variant === widget.variant),
  );
  if (!shown)
    await client.expectOk("PUT", "/dashboard/layout", { widgets: [...layout.widgets, widget] });
  try {
    const props = await client.partial("/dashboard", [prop]);
    return props[prop];
  } finally {
    if (!shown) {
      if (layout.custom)
        await client.expectOk("PUT", "/dashboard/layout", { widgets: layout.widgets });
      else await client.expectOk("DELETE", "/dashboard/layout");
    }
  }
};
