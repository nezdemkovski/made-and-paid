import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import type { TaxpayerType, VatFilingProfile } from "@/types/vat";

type Values = {
  taxpayer_type: TaxpayerType | "";
  tax_office: string;
  tax_office_branch: string;
  activity_code: string;
  reverse_charge_code: string;
};

const DigitField = {
  TaxOffice: "tax_office",
  TaxOfficeBranch: "tax_office_branch",
  ActivityCode: "activity_code",
} as const;
type DigitField = (typeof DigitField)[keyof typeof DigitField];

export function FilingProfileForm({
  profile,
  taxpayerTypes,
  onSaved,
}: {
  profile: VatFilingProfile;
  taxpayerTypes: TaxpayerType[];
  onSaved?: () => void;
}) {
  const { t } = useTranslation("vat");
  const form = useForm<Values>({
    taxpayer_type: profile.taxpayer_type ?? "",
    tax_office: profile.tax_office ?? "",
    tax_office_branch: profile.tax_office_branch ?? "",
    activity_code: profile.activity_code ?? "",
    reverse_charge_code: profile.reverse_charge_code,
  });
  const digits = (key: DigitField, max: number) => ({
    id: key,
    inputMode: "numeric" as const,
    pattern: `\\d{0,${max}}`,
    maxLength: max,
    className: "w-32",
    "aria-invalid": !!form.errors[key],
    value: form.data[key],
    onChange: (e: React.ChangeEvent<HTMLInputElement>) =>
      form.setData(key, e.target.value.replace(/\D/g, "")),
  });
  const error = (key: keyof Values) =>
    form.errors[key] && <FieldError className="w-full">{form.errors[key]}</FieldError>;
  return (
    <SettingsForm
      form={form}
      allowUnchanged={!!onSaved}
      onSave={(done) => {
        form.transform((v) => ({ ...v, taxpayer_type: v.taxpayer_type || null }));
        form.put("/settings/vat-filing-profile", {
          preserveScroll: true,
          onSuccess: () => {
            done();
            onSaved?.();
          },
        });
      }}
    >
      <FieldGroup className="gap-4">
        <FormRow label={t("profile.type")} htmlFor="taxpayer_type">
          <NativeSelect
            id="taxpayer_type"
            value={form.data.taxpayer_type}
            onChange={(e) => form.setData("taxpayer_type", e.target.value as TaxpayerType | "")}
          >
            <NativeSelectOption value="">{t("profile.typeAuto")}</NativeSelectOption>
            {taxpayerTypes.map((type) => (
              <NativeSelectOption key={type} value={type}>
                {t(`profile.${type}`)}
              </NativeSelectOption>
            ))}
          </NativeSelect>
          {error("taxpayer_type")}
        </FormRow>
        <FormRow label={t("profile.office")} htmlFor="tax_office" hint={t("profile.officeHint")}>
          <Input {...digits(DigitField.TaxOffice, 3)} />
          {error("tax_office")}
        </FormRow>
        <FormRow
          label={t("profile.branch")}
          htmlFor="tax_office_branch"
          hint={t("profile.branchHint")}
        >
          <Input {...digits(DigitField.TaxOfficeBranch, 4)} />
          {error("tax_office_branch")}
        </FormRow>
        <FormRow label={t("profile.nace")} htmlFor="activity_code" hint={t("profile.naceHint")}>
          <Input {...digits(DigitField.ActivityCode, 6)} />
          {error("activity_code")}
        </FormRow>
        <FormRow
          label={t("profile.rcCode")}
          htmlFor="reverse_charge_code"
          hint={t("profile.rcCodeHint")}
        >
          <Input
            id="reverse_charge_code"
            required
            maxLength={3}
            className="w-20"
            aria-invalid={!!form.errors.reverse_charge_code}
            value={form.data.reverse_charge_code}
            onChange={(e) => form.setData("reverse_charge_code", e.target.value)}
          />
          {error("reverse_charge_code")}
        </FormRow>
      </FieldGroup>
    </SettingsForm>
  );
}
