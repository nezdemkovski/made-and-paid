import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Switch } from "@/components/ui/switch";
import { money } from "@/lib/format";

export function ExpenseRounding({
  checked,
  onChange,
  amount,
  currency,
}: {
  checked: boolean;
  onChange: (value: boolean) => void;
  amount?: string;
  currency: string;
}) {
  const { t } = useTranslation("invoices");
  return (
    <FormRow
      toggle
      label={t("form.roundTotal")}
      htmlFor="round"
      hint={checked && amount ? t("form.rounding", { amount: money(amount, currency) }) : undefined}
    >
      <Switch id="round" checked={checked} onCheckedChange={onChange} />
    </FormRow>
  );
}
