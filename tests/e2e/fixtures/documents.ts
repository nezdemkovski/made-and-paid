export type Line = {
  name: string;
  quantity: string;
  unit_name: string;
  unit_price: string;
  vat_rate: string;
  inventory_item_id?: number;
};

export const line = (
  unit_price: string | number,
  name = "Vývoj softwaru",
  more: Partial<Line> = {},
): Line => ({
  name,
  quantity: "1",
  unit_name: "",
  unit_price: String(unit_price),
  vat_rate: "0",
  ...more,
});
