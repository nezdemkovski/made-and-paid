import { CountryFeature } from "@/types/shared";
import { useTranslation } from "react-i18next";

import { SupplyCode } from "@/features/countries/cz/vat/components/supply-code";
import { FormRow } from "@/components/common/form-row";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { useAccess } from "@/features/navigation/lib/shell-props";
import type { ExpenseValues } from "@/types/expenses";

type VatFields = Pick<
  ExpenseValues,
  "transferred_tax_liability" | "reverse_charge_code" | "vat_deduction_percent"
>;

export function ExpenseVatNotes({ values: v }: { values: VatFields }) {
  const { t } = useTranslation();
  return (
    <>
      {v.transferred_tax_liability && (
        <p className="mt-2 text-right text-sm font-medium">
          {t("vat.reverseChargeLong")} · {t("vat.reverseChargeReceived")}
          {v.reverse_charge_code && ` · ${t("vat.supplyCode")} ${v.reverse_charge_code}`}
        </p>
      )}
      {v.vat_deduction_percent != null && v.vat_deduction_percent < 100 && (
        <p className="mt-2 text-right text-sm font-medium">
          {t("vat.deductibleShare", { percent: v.vat_deduction_percent })}
        </p>
      )}
    </>
  );
}

export function ExpenseVatFields({
  values: v,
  showDeduction,
  errors,
  set,
}: {
  values: VatFields;
  showDeduction: boolean;
  errors: Record<string, string>;
  set: (patch: Partial<VatFields>) => void;
}) {
  const { t } = useTranslation();
  if (!useAccess().supports(CountryFeature.VatReportingFields)) return null;
  return (
    <>
      {v.transferred_tax_liability && (
        <SupplyCode
          value={v.reverse_charge_code}
          error={errors.reverse_charge_code}
          onChange={(reverse_charge_code) => set({ reverse_charge_code })}
        />
      )}
      {showDeduction && (
        <FormRow label={t("vat.deductionPercent")} htmlFor="vat-deduction-percent">
          <Input
            id="vat-deduction-percent"
            className="w-28"
            type="number"
            min={0}
            max={100}
            placeholder="100"
            value={v.vat_deduction_percent ?? ""}
            onChange={(e) =>
              set({
                vat_deduction_percent: e.target.value === "" ? null : Number(e.target.value),
              })
            }
          />
          {errors.vat_deduction_percent && (
            <FieldError className="w-full">{errors.vat_deduction_percent}</FieldError>
          )}
        </FormRow>
      )}
    </>
  );
}
