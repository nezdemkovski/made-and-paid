import type { APIRequestContext } from "@playwright/test";

import { app } from "./app";

export type Found = { items: { id: number; number: string | null }[]; total: number };

export const listed = async (
  request: APIRequestContext,
  kind: "invoices" | "expenses" | "estimates",
  filters: Record<string, string | string[]>,
): Promise<Found> => {
  const query = new URLSearchParams();
  for (const [key, value] of Object.entries(filters))
    for (const v of Array.isArray(value) ? value : [value])
      query.append(Array.isArray(value) ? `${key}[]` : key, v);
  const page = (await app(request).props(`/${kind}?${query}`)) as Record<
    string,
    { data: Found["items"]; total: number }
  >;
  return { items: page[kind]!.data, total: page[kind]!.total };
};

export const findContacts = async (request: APIRequestContext, q: string) =>
  (await app(request).props(`/contacts?q=${encodeURIComponent(q)}`)).contacts.data as {
    id: number;
    name: string;
    type: string;
    due: number | null;
  }[];
