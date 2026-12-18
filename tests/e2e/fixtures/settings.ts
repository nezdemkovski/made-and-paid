import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type Appearance = {
  theme: string;
  header_cover: string;
  condensed_lines: boolean;
  webinvoice_history: string;
  invoice_qr_message: string;
  pdf_name_with_slug: boolean;
  [key: string]: unknown;
};

export const appearanceOf = async (request: APIRequestContext) => {
  const props = await app(request).props("/settings/appearance");
  return {
    appearance: props.appearance as Appearance,
    signature: props.signature as { name: string } | null,
  };
};

export const updateAppearance = async (
  request: APIRequestContext,
  changes: Partial<Appearance>,
) => {
  const { appearance } = await appearanceOf(request);
  return app(request).expectOk("PUT", "/settings/appearance", { ...appearance, ...changes });
};
