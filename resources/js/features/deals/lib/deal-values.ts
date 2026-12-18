import { decimalString } from "@/lib/amount";
import { decimalInput, storedDecimalInput } from "@/lib/format";

export type DealValues = {
  contact_id: number | null;
  name: string;
  deal_flow_id: number | null;
  amount: string;
  currency: string;
  exchange_rate: string;
  start_date: string;
  note: string;
};

export const dealValues = (v: {
  contact_id: number | null;
  name: string;
  deal_flow_id: number | null;
  amount: string | null;
  currency: string;
  exchange_rate: string;
  start_date: string;
}): DealValues => ({
  contact_id: v.contact_id,
  name: v.name,
  deal_flow_id: v.deal_flow_id,
  amount: v.amount == null ? "" : storedDecimalInput(v.amount),
  currency: v.currency,
  exchange_rate: decimalInput(v.exchange_rate),
  start_date: v.start_date,
  note: "",
});

export const toDealInput = (v: DealValues, localCurrency: string, withNote: boolean) => ({
  contact_id: v.contact_id,
  name: v.name,
  deal_flow_id: v.deal_flow_id,
  amount: v.amount.trim() === "" ? null : decimalString(v.amount),
  currency: v.currency,
  exchange_rate: v.currency === localCurrency ? "1" : decimalString(v.exchange_rate),
  start_date: v.start_date,
  ...(withNote ? { note: v.note || null } : {}),
});
