import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Switch } from "@/components/ui/switch";

export function EetSwitch({
  checked,
  onChange,
}: {
  checked: boolean;
  onChange: (value: boolean) => void;
}) {
  const { t } = useTranslation("eet");
  return (
    <FormRow toggle label={t("invoice.switch")} htmlFor="fiscalization">
      <Switch id="fiscalization" checked={checked} onCheckedChange={onChange} />
    </FormRow>
  );
}
