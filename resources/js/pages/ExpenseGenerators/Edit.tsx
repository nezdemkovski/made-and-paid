import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { RecurringExpenseForm } from "@/features/expenses/components/recurring-expense-form";
import { toGeneratorInput } from "@/features/expenses/lib/recurring-input";
import type {
  ExpenseGeneratorFormProps,
  ExpenseGeneratorValues,
  ExpenseGeneratorView,
} from "@/types/expense-generators";

export default function Edit({
  generator: g,
  values,
  ...props
}: ExpenseGeneratorFormProps & {
  generator: ExpenseGeneratorView;
  values: ExpenseGeneratorValues;
}) {
  const { t } = useTranslation("expenses");
  const form = useForm(values);

  return (
    <>
      <div aria-hidden className="hidden h-4 md:block" />
      <Panel>
        <PageHeader title={t("recurring.editTitle", { name: g.name })} />
        <RecurringExpenseForm
          key={g.id}
          form={form}
          options={props}
          submitLabel={t("recurring.save")}
          onSubmit={(otherAccount, wantEnd) => {
            form.transform((data) => toGeneratorInput(data, otherAccount, wantEnd));
            form.put(`/expense-generators/${g.id}`);
          }}
        />
      </Panel>
    </>
  );
}
