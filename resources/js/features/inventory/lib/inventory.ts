import { decimalString } from "@/lib/amount";
import { currencyPrecision, decimalInput } from "@/lib/format";
import type { InventoryExportFilter } from "@/types/inventory";

export const inventoryExportUrl = (filter: InventoryExportFilter) =>
  `/inventory-export?filter=${filter}`;

export const stocktakeUrl = (date: string) => `/inventory-stocktake?date=${date}`;

export const IMPORT_PAGE = "/inventory-imports/create";

export const amountText = (v: string | null | undefined, currency?: string) =>
  v ? decimalInput(v, 6, currency ? currencyPrecision(currency) : 2) : "";

export const decimalOrNull = (v: string) => (v.trim() === "" ? null : decimalString(v));

export const isNegative = (v: string) => v.trim().startsWith("-");

export const isZero = (v: string) => /^-?0*(\.0*)?$/.test(v.trim());
