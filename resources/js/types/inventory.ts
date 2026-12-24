export const InventoryItemKind = {
  Stock: "stock",
  PriceList: "price_list",
} as const;
export type InventoryItemKind = (typeof InventoryItemKind)[keyof typeof InventoryItemKind];
export const ArticleNumberType = {
  Ian: "ian",
  Ean: "ean",
  Isbn: "isbn",
} as const;
export type ArticleNumberType = (typeof ArticleNumberType)[keyof typeof ArticleNumberType];
export const InventorySuggestFor = {
  Invoices: "invoices",
  Expenses: "expenses",
  Both: "both",
} as const;
export type InventorySuggestFor = (typeof InventorySuggestFor)[keyof typeof InventorySuggestFor];
export const SupplyType = {
  Goods: "goods",
  Service: "service",
} as const;
export type SupplyType = (typeof SupplyType)[keyof typeof SupplyType];
export const InventoryMoveDirection = {
  In: "in",
  Out: "out",
} as const;
export type InventoryMoveDirection =
  (typeof InventoryMoveDirection)[keyof typeof InventoryMoveDirection];
export const InventoryFilter = {
  All: "all",
  Stock: "stock",
  PriceList: "price_list",
  LowQuantity: "low_quantity",
  MoveIn: "move_in",
  MoveOut: "move_out",
  Archived: "archived",
} as const;
export type InventoryFilter = (typeof InventoryFilter)[keyof typeof InventoryFilter];

export interface RetailPrice {
  currency: string;
  amount: string;
}

export interface InventoryItem {
  id: number;
  kind: InventoryItemKind;
  name: string;
  sku: string | null;
  article_number_type: ArticleNumberType;
  article_number: string | null;
  suggest_for: InventorySuggestFor;
  unit_name: string | null;
  min_quantity: string | null;
  max_quantity: string | null;
  allow_below_zero: boolean;
  net_realizable_price?: string | null;
  purchase_price: string | null;
  retail_price: string;
  retail_prices: RetailPrice[];
  supply_type: SupplyType;
  private_note: string | null;
  created_at: string;
}

export interface InventoryItemView extends InventoryItem {
  archived: boolean;
  quantity: string | null;
  below_minimum: boolean;
  sale_value: string | null;
}

export interface InventoryMove {
  id: number;
  inventory_item_id: number;
  moved_on: string;
  quantity: string;
  price: string;
  currency: string;
  currency_price: string | null;
  invoice_id: number | null;
  expense_id: number | null;
  private_note: string | null;
}

export interface InventoryMoveView extends InventoryMove {
  margin: string | null;
  invoice_number: string | null;
  expense_number: string | null;
}

export interface InventoryItemDetail extends InventoryItemView {
  average_cost: string | null;
  stocktake_value: string | null;
  purchase_value: string | null;
  margin: string | null;
  margin_amount: string | null;
  moves: InventoryMoveView[];
}

export interface InventoryMovePrice {
  currency: string;
  price: string | null;
  native_price: string | null;
}

export interface InventoryMoveValues {
  direction: InventoryMoveDirection;
  moved_on: string;
  quantity: string | null;
  purchase: InventoryMovePrice;
  retail: InventoryMovePrice;
  private_note: string | null;
}

export interface InventoryRemoved {
  deleted: number;
  archived: number;
}

export const PriceSide = {
  Purchase: "purchase",
  Retail: "retail",
} as const;
export type PriceSide = (typeof PriceSide)[keyof typeof PriceSide];

export const InventoryExportFilter = {
  All: "all",
  PriceList: "price_list",
  StockItems: "stock_items",
} as const;
export type InventoryExportFilter =
  (typeof InventoryExportFilter)[keyof typeof InventoryExportFilter];
