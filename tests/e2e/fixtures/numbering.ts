import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type Series = {
  id: number;
  type: string;
  format: string;
  next: string;
  first: string;
  second: string;
  last: string;
};

export const createSeries = async (request: APIRequestContext, type: string, format: string) => {
  const client = app(request);
  await client.expectOk("POST", "/settings/number-series", { type, format });
  const { series } = await client.props("/settings/number-series");
  const found = (series as Series[]).filter((s) => s.type === type && s.format === format).at(-1);
  if (!found) throw new Error(`series ${format} is not on /settings/number-series`);
  return found;
};

export const nextNumber = async (
  request: APIRequestContext,
  lookup: { type: string; series_id: number; issued_on: string },
) => {
  const query = new URLSearchParams({ ...lookup, series_id: String(lookup.series_id) });
  const props = await app(request).partial(`/settings/number-series?${query}`, ["nextNumber"]);
  return props.nextNumber as { number: string; payment_reference: string; series_id: number };
};
