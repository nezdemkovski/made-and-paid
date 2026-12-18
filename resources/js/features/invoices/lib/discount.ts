import type { DocumentLine } from "@/types/documents";

export type DiscountInput = {
  lines: DocumentLine[];
  currency: string;
  language: string;
};

export const discountQuery = (percent: string, { lines, currency, language }: DiscountInput) => ({
  discount_percent: percent,
  currency,
  language,
  lines: lines.map(({ name, quantity, unit_name, unit_price, vat_rate }) => ({
    name,
    quantity,
    unit_name,
    unit_price,
    vat_rate,
  })),
});
