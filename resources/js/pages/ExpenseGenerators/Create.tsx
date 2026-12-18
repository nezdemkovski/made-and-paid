import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { RecurringExpenseForm } from "@/features/expenses/components/recurring-expense-form";
import { toGeneratorInput } from "@/features/expenses/lib/recurring-input";
import type { ExpenseGeneratorFormProps, ExpenseGeneratorValues } from "@/types/expense-generators";

export default function Create({
  values,
  ...props
}: ExpenseGeneratorFormProps & { values: ExpenseGeneratorValues }) {
  const { t } = useTranslation("expenses");
  const form = useForm(values);

  return (
    <Panel>
      <PageHeader title={t("recurring.newTitle")} />
      <RecurringExpenseForm
        form={form}
        options={props}
        submitLabel={t("recurring.create")}
        onSubmit={(otherAccount, wantEnd) => {
          form.transform((data) => toGeneratorInput(data, otherAccount, wantEnd));
          form.post("/expense-generators");
        }}
      />
    </Panel>
  );
}
