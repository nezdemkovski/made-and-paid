import { t } from "@/i18n";
import type { ExpenseGenerator } from "@/types/expense-generators";

const PRESETS: Record<string, string> = {
  "7day": "7_day",
  "14day": "14_day",
  "1month": "1_month",
  "3month": "3_month",
  "6month": "6_month",
  "12month": "12_month",
};

export const periodLabel = (g: Pick<ExpenseGenerator, "period_count" | "period_unit">) => {
  const preset = PRESETS[`${g.period_count}${g.period_unit}`];
  return preset
    ? t(`expenses:recurring.periods.${preset}` as "expenses:recurring.periods.1_month")
    : t(`expenses:recurring.every.${g.period_unit}` as "expenses:recurring.every.month", {
        count: g.period_count,
      });
};
