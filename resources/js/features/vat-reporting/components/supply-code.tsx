import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";

export function SupplyCode({
  value,
  error,
  onChange,
}: {
  value?: string | null;
  error?: string;
  onChange: (code: string | null) => void;
}) {
  const { t } = useTranslation();
  return (
    <FormRow label={t("vat.supplyCode")} htmlFor="reverse-charge-code">
      <Input
        id="reverse-charge-code"
        className="w-28"
        inputMode="numeric"
        maxLength={3}
        value={value ?? ""}
        aria-invalid={!!error}
        onChange={(e) => onChange(e.target.value || null)}
      />
      {error && <FieldError className="w-full">{error}</FieldError>}
    </FormRow>
  );
}

export function MissingVatId() {
  const { t } = useTranslation();
  return (
    <FormRow label="">
      <Alert>
        <AlertDescription>{t("vat.missingVatNo")}</AlertDescription>
      </Alert>
    </FormRow>
  );
}
