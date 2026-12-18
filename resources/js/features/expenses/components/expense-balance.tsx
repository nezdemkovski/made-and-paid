import { useTranslation } from "react-i18next";

import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import type { Expense } from "@/types/expenses";

export function ExpenseBalance({ expense }: { expense: Expense }) {
  const { t } = useTranslation("expenses");
  const local = useLocalCurrency(expense.currency);
  return (
    <>
      {t("detail.remaining", { amount: money(expense.remaining, expense.currency) })}
      {expense.currency !== local && (
        <span className="whitespace-nowrap"> ({money(expense.remaining_local, local)})</span>
      )}
    </>
  );
}
