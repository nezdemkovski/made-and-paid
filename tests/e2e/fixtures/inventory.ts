import type { APIRequestContext } from "@playwright/test";

import { app, today, unique } from "./app";

export type InventoryMove = {
  id: number;
  quantity: string;
  price: string;
  currency: string;
  currency_price: string | null;
  margin: string | null;
  invoice_id: number | null;
  [key: string]: unknown;
};

export type InventoryItem = {
  id: number;
  name: string;
  sku: string | null;
  quantity: string | null;
  average_cost: string | null;
  purchase_value: string | null;
  private_note: string | null;
  archived: boolean;
  moves: InventoryMove[];
  [key: string]: any;
};

export const inventoryItemOf = async (request: APIRequestContext, id: number) =>
  (await app(request).props(`/inventory-items/${id}`)).item as InventoryItem;

export const createInventoryItem = async (
  request: APIRequestContext,
  data: Record<string, unknown>,
) => {
  const sent = await app(request).expectOk("POST", "/inventory-items", data);
  return inventoryItemOf(request, sent.id!);
};

export const createStockItem = (
  request: APIRequestContext,
  {
    quantity = "10",
    purchase_price = "100",
    retail_price = "200",
    allow_below_zero = false,
    min_quantity = null as string | null,
  } = {},
) =>
  createInventoryItem(request, {
    kind: "stock",
    name: unique("Šroubek"),
    sku: `${unique("SKU").replace(/\s/g, "-")}-${Math.random().toString(36).slice(2, 6)}`,
    unit_name: "ks",
    quantity,
    purchase_price,
    retail_price,
    allow_below_zero,
    min_quantity,
  });

export const addInventoryMove = async (
  request: APIRequestContext,
  id: number,
  move: Record<string, unknown>,
) => {
  await app(request).expectOk("POST", `/inventory-items/${id}/moves`, {
    moved_on: today(),
    ...move,
  });
  return inventoryItemOf(request, id);
};

export const inventorySuggestionsFor = async (
  request: APIRequestContext,
  form: "invoices" | "expenses",
  q: string,
) =>
  (
    await app(request).partial(`/${form}/create?line_search=${encodeURIComponent(q)}`, [
      "inventorySuggestions",
    ])
  ).inventorySuggestions as { name: string; [key: string]: unknown }[];
