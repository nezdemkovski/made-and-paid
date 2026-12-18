import type { GeneratorFormProps, GeneratorValues, RecurrenceUnit } from "@/types/generators";
import type { InvoiceFormProps } from "@/types/invoices";

export const SCHEDULE_FIELDS = [
  "name",
  "recurring",
  "document_type",
  "tax_date_at_end_of_last_month",
  "start_on",
  "last_day_in_month",
  "period_unit",
  "period_count",
  "end_on",
  "send_email",
] as const;

export const PeriodPreset = {
  Week: "7_day",
  TwoWeeks: "14_day",
  Month: "1_month",
  Quarter: "3_month",
  HalfYear: "6_month",
  Year: "12_month",
  Custom: "custom",
} as const;
export type PeriodPreset = (typeof PeriodPreset)[keyof typeof PeriodPreset];

export const PERIOD_PRESETS = [
  PeriodPreset.Week,
  PeriodPreset.TwoWeeks,
  PeriodPreset.Month,
  PeriodPreset.Quarter,
  PeriodPreset.HalfYear,
  PeriodPreset.Year,
] as const;

export const presetOf = (count: number, unit: RecurrenceUnit): PeriodPreset => {
  const key = `${count}_${unit}`;
  return (PERIOD_PRESETS as readonly string[]).includes(key)
    ? (key as PeriodPreset)
    : PeriodPreset.Custom;
};

export const toGeneratorInput = (v: GeneratorValues, wantEnd: boolean, defaultName: string) => ({
  name: v.name.trim() || defaultName,
  contact_id: v.contact_id,
  document_type: v.document_type,
  payment_method: v.payment_method,
  custom_payment_method: v.custom_payment_method,
  hide_bank_account: v.hide_bank_account,
  due: v.due,
  currency: v.currency,
  exchange_rate: v.exchange_rate,
  language: v.language,
  bank_account_id: v.bank_account_id,
  iban_visibility: v.iban_visibility,
  order_number: v.order_number,
  theme: v.theme,
  show_already_paid_note: v.show_already_paid_note,
  fiscalization: v.fiscalization,
  note: v.note,
  footer_note: v.footer_note,
  round_total: v.round_total,
  vat_price_mode: v.vat_price_mode,
  transferred_tax_liability: v.transferred_tax_liability,
  reverse_charge_code: v.reverse_charge_code ?? null,
  lines: v.lines,
  recurring: v.recurring,
  start_on: v.recurring ? v.start_on : null,
  end_on: v.recurring && wantEnd ? v.end_on : null,
  period_unit: v.period_unit,
  period_count: v.period_count,
  last_day_in_month: v.last_day_in_month,
  send_email: v.send_email,
  tax_date_at_end_of_last_month: v.tax_date_at_end_of_last_month,
});

export const generatorFormOptions = (props: GeneratorFormProps): InvoiceFormProps => ({
  ...props,
  tags: [],
  proformaFollowups: [],
  nextSteps: [],
  numberSeries: [],
});
