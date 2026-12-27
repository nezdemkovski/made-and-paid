import { EUPurchase } from "@/types/expenses";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { CountryFeature } from "@/types/shared";
import { useTranslation } from "react-i18next";

import { SupplyCode } from "@/features/vat-reporting/components/supply-code";
import { FormRow } from "@/components/common/form-row";
import { FieldError } from "@/components/ui/field";
import { Switch } from "@/components/ui/switch";
import { Input } from "@/components/ui/input";
import { useAccess } from "@/features/navigation/lib/shell-props";
import type { DocumentDefaults } from "@/types/documents";
import type { ExpenseValues } from "@/types/expenses";

type VatFields = Pick<
  ExpenseValues,
  | "transferred_tax_liability"
  | "reverse_charge_code"
  | "eu_purchase"
  | "vat_deduction_percent"
  | "vat_car_limit"
  | "vat_car_used_on"
  | "vat_coefficient"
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
      {v.vat_coefficient != null && (
        <p className="mt-2 text-right text-sm font-medium">
          {t("vat.coefficient")}: {v.vat_coefficient}%
        </p>
      )}
      {v.vat_car_limit && (
        <p className="mt-2 text-right text-sm font-medium">{t("vat.carLimit")}</p>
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
  defaults,
  carPeriod,
  recurring = false,
  errors,
  set,
}: {
  values: VatFields;
  defaults: Pick<DocumentDefaults, "charges_vat" | "vat_payer">;
  carPeriod?: DocumentDefaults["vat_car_period"];
  recurring?: boolean;
  errors: Record<string, string>;
  set: (patch: Partial<VatFields>) => void;
}) {
  const { t } = useTranslation();
  const { t: te } = useTranslation("expenses");
  const access = useAccess();
  const reporting = access.supports(CountryFeature.VatReportingFields);
  const showDeduction =
    defaults.charges_vat &&
    ((reporting &&
      (!recurring || !v.transferred_tax_liability || v.vat_deduction_percent != null)) ||
      (access.supports(CountryFeature.VatDeduction) && defaults.vat_payer));
  return (
    <>
      {access.supports(CountryFeature.EUPurchaseClassification) && v.transferred_tax_liability && (
        <FormRow label={te("euPurchase")} htmlFor="eu-purchase">
          <NativeSelect
            id="eu-purchase"
            value={v.eu_purchase ?? EUPurchase.Unclassified}
            onChange={(event) => set({ eu_purchase: event.target.value as EUPurchase })}
          >
            <NativeSelectOption value={EUPurchase.Unclassified}>
              {te("unclassified")}
            </NativeSelectOption>
            <NativeSelectOption value={EUPurchase.Goods}>{te("euGoods")}</NativeSelectOption>
            <NativeSelectOption value={EUPurchase.Service}>{te("euService")}</NativeSelectOption>
          </NativeSelect>
          {errors.eu_purchase && <FieldError className="w-full">{errors.eu_purchase}</FieldError>}
        </FormRow>
      )}
      {reporting && v.transferred_tax_liability && (
        <SupplyCode
          value={v.reverse_charge_code}
          error={errors.reverse_charge_code}
          onChange={(reverse_charge_code) => set({ reverse_charge_code })}
        />
      )}
      {carPeriod && (showDeduction || v.vat_car_limit) && (
        <FormRow label={t("vat.carLimit")} hint={t("vat.carLimitHint")} htmlFor="vat-car-limit">
          <Switch
            id="vat-car-limit"
            checked={!!v.vat_car_limit}
            onCheckedChange={(checked) => set({ vat_car_limit: checked, vat_car_used_on: null })}
          />
          {errors.vat_car_limit && (
            <FieldError className="w-full">{errors.vat_car_limit}</FieldError>
          )}
        </FormRow>
      )}
      {carPeriod && v.vat_car_limit && (
        <FormRow label={t("vat.carUsedOn")} hint={t("vat.carUsedOnHint")} htmlFor="vat-car-used-on">
          <Input
            id="vat-car-used-on"
            type="date"
            min={carPeriod.from}
            max={carPeriod.to}
            value={v.vat_car_used_on ?? ""}
            onChange={(event) => set({ vat_car_used_on: event.target.value || null })}
            aria-invalid={!!errors.vat_car_used_on}
          />
          {errors.vat_car_used_on && (
            <FieldError className="w-full">{errors.vat_car_used_on}</FieldError>
          )}
        </FormRow>
      )}
      {reporting && showDeduction && !recurring && (
        <FormRow
          label={t("vat.coefficient")}
          hint={t("vat.coefficientHint")}
          htmlFor="vat-coefficient"
        >
          <Input
            id="vat-coefficient"
            className="w-28"
            type="number"
            min={0}
            max={100}
            value={v.vat_coefficient ?? ""}
            onChange={(e) =>
              set({ vat_coefficient: e.target.value === "" ? null : e.target.valueAsNumber })
            }
          />
          {errors.vat_coefficient && (
            <FieldError className="w-full">{errors.vat_coefficient}</FieldError>
          )}
        </FormRow>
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
