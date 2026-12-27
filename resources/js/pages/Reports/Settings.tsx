import { CountryFeature, Section } from "@/types/shared";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { PageHeader } from "@/components/layout/page";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import type { GoalBasis, ReportSettings } from "@/types/reports";

interface Props {
  settings: ReportSettings;
  bases: GoalBasis[];
}

export default function Settings({ settings, bases }: Props) {
  const { t } = useTranslation("reports");
  const access = useAccess();
  const canEdit = access.writes(Section.Reports);
  const showLimits = access.supports(CountryFeature.VatThreshold);
  const form = useForm({ ...settings });
  const { data, errors } = form;
  return (
    <>
      <PageHeader title={t("settings.title")} />
      <SettingsForm
        form={form}
        disabled={!canEdit}
        onSave={(done) => form.put("/settings/reports", { preserveScroll: true, onSuccess: done })}
      >
        <FieldGroup className="gap-4">
          <FormRow label={t("goals.basis")} htmlFor="goal_basis" hint={t("goals.basisHint")}>
            <NativeSelect
              disabled={!canEdit}
              id="goal_basis"
              name="goal_basis"
              value={data.goal_basis}
              onChange={(e) => form.setData("goal_basis", e.target.value as GoalBasis)}
            >
              {bases.map((b) => (
                <NativeSelectOption key={b} value={b}>
                  {t(`basis.${b}`)}
                </NativeSelectOption>
              ))}
            </NativeSelect>
            {errors.goal_basis && <FieldError className="w-full">{errors.goal_basis}</FieldError>}
          </FormRow>
          {data.business_start_year !== undefined && (
            <FormRow label={t("accounting.startYear")} htmlFor="business_start_year">
              <Input
                disabled={!canEdit}
                id="business_start_year"
                type="number"
                min={1800}
                max={2100}
                value={data.business_start_year ?? ""}
                onChange={(e) =>
                  form.setData(
                    "business_start_year",
                    e.target.value ? e.target.valueAsNumber : null,
                  )
                }
              />
              {errors.business_start_year && <FieldError>{errors.business_start_year}</FieldError>}
            </FormRow>
          )}
          {showLimits && (
            <>
              <FormRow
                label={t("vat.limitLabel")}
                htmlFor="vat_turnover_limit"
                hint={t("vat.limitsHint")}
              >
                <Input
                  disabled={!canEdit}
                  id="vat_turnover_limit"
                  name="vat_turnover_limit"
                  type="number"
                  min={0}
                  step={1000}
                  required
                  className="w-40"
                  aria-invalid={!!errors.vat_turnover_limit}
                  value={data.vat_turnover_limit}
                  onChange={(e) => form.setData("vat_turnover_limit", e.target.value)}
                />
                {errors.vat_turnover_limit && (
                  <FieldError className="w-full">{errors.vat_turnover_limit}</FieldError>
                )}
              </FormRow>
              <FormRow label={t("vat.hardLimitLabel")} htmlFor="vat_turnover_hard_limit">
                <Input
                  disabled={!canEdit}
                  id="vat_turnover_hard_limit"
                  name="vat_turnover_hard_limit"
                  type="number"
                  min={0}
                  step={1}
                  required
                  className="w-40"
                  aria-invalid={!!errors.vat_turnover_hard_limit}
                  value={data.vat_turnover_hard_limit}
                  onChange={(e) => form.setData("vat_turnover_hard_limit", e.target.value)}
                />
                {errors.vat_turnover_hard_limit && (
                  <FieldError className="w-full">{errors.vat_turnover_hard_limit}</FieldError>
                )}
              </FormRow>
            </>
          )}
        </FieldGroup>
      </SettingsForm>
    </>
  );
}
