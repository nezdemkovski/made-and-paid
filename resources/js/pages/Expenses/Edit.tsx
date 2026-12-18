import { useState } from "react";
import { SaveIssue } from "@/components/common/save-issue";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { ExpenseForm } from "@/features/expenses/components/expense-form";
import { toExpenseInput } from "@/features/expenses/lib/expense-values";
import type { ExpenseDetail, ExpenseFormProps, ExpenseValues } from "@/types/expenses";

export default function Edit({
  editVersion,
  expense,
  values,
  ...props
}: ExpenseFormProps & { editVersion: string; expense: ExpenseDetail; values: ExpenseValues }) {
  const { t } = useTranslation("expenses");
  const [version] = useState(editVersion);
  const form = useForm(values);

  return (
    <Panel>
      <SaveIssue errors={form.errors} />
      <ExpenseForm
        form={form}
        options={props}
        vatPayer={props.documentDefaults.vat_payer}
        chargesVat={props.documentDefaults.charges_vat}
        header={
          <PageHeader
            title={expense.draft ? t("draft.title") : t("edit", { number: expense.number })}
          />
        }
        submitLabel={expense.draft ? t("draft.saveAsExpense") : t("save")}
        onSubmit={(_, otherAccount) => {
          form.transform((data) => ({
            ...toExpenseInput(data, otherAccount, expense.draft ? false : undefined),
            edit_version: version,
          }));
          form.put(`/expenses/${expense.id}`);
        }}
      />
    </Panel>
  );
}
