import { CountryCode } from "@/types/countries";
import { SettingsGroup } from "@/types/settings";
import { CompanyRegion } from "@/features/auth/components/company-region";
import type { CountryDefaults } from "@/types/settings";
import { registrationNumberLabel, vatIdLabel } from "@/lib/labels";
import { NativeSelectOption } from "@/components/ui/native-select";
import { SettingsDetail } from "@/features/settings/components/settings-split";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { CountrySelect } from "@/components/common/country-select";

import { VatMode } from "@/types/documents";

const NON_PAYER: VatMode = VatMode.NonVatPayer;

interface Values {
  name: string;
  registration_no: string;
  street: string;
  city: string;
  zip: string;
  country: string;
  time_zone: string;
  local_currency: string;
  vat_mode: VatMode;
  vat_no: string;
}

const orNull = (v: string) => v.trim() || null;

export interface NewAccountOptions {
  countryVatModes: Record<string, VatMode[]>;
  vatModes: VatMode[];
  countries: string[];
  countryDefaults: Record<string, CountryDefaults>;
}

interface Props extends NewAccountOptions {
  onClose: () => void;
}

export function NewAccountForm({
  vatModes,
  countryVatModes,
  countries,
  countryDefaults,
  onClose,
}: Props) {
  const modesFor = (country: string) => countryVatModes[country] ?? vatModes;
  const { t } = useTranslation("auth");
  const { t: tc } = useTranslation();
  const form = useForm<Values>({
    name: "",
    registration_no: "",
    street: "",
    city: "",
    zip: "",
    country: "",
    time_zone: "",
    local_currency: "",
    vat_mode: NON_PAYER,
    vat_no: "",
  });
  const { data, errors } = form;
  const text = (key: "name" | "registration_no" | "street" | "city" | "zip" | "vat_no") => ({
    id: `account-${key}`,
    "aria-invalid": !!errors[key],
    value: data[key],
    onChange: (e: React.ChangeEvent<HTMLInputElement>) => form.setData(key, e.target.value),
  });
  const error = (key: keyof Values) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;
  return (
    <SettingsForm
      form={form}
      onDismiss={onClose}
      label={t("signup.addAccountSubmit")}
      className="min-w-0"
      onSave={() => {
        form.transform((v) => ({
          name: v.name.trim(),
          registration_no: orNull(v.registration_no.replace(/\s/g, "")),
          street: orNull(v.street),
          city: orNull(v.city),
          zip: orNull(v.zip),
          country: v.country,
          time_zone: v.time_zone,
          local_currency: v.local_currency,
          vat_mode: v.vat_mode,
          vat_no: v.vat_mode === NON_PAYER ? null : orNull(v.vat_no),
        }));
        form.post("/settings/accounts");
      }}
    >
      <SettingsDetail
        icon={<SettingsArt group={SettingsGroup.Business} />}
        title={t("accounts.addTitle")}
        hint={t("accounts.addText")}
      >
        <FieldGroup className="gap-4">
          <FormRow
            label={t("signup.name")}
            htmlFor="account-name"
            hint={t("signup.nameHint")}
            required
          >
            <Input required {...text("name")} />
            {error("name")}
          </FormRow>
          <FormRow
            label={t("signup.country")}
            htmlFor="account-country"
            hint={t("signup.countryHint")}
            required
          >
            <CountrySelect
              id="account-country"
              required
              aria-invalid={!!errors.country}
              countries={countries}
              value={data.country}
              onChange={(e) => {
                const country = e.target.value;
                const defaults = countryDefaults[country];
                form.setData({
                  ...data,
                  country,
                  time_zone: defaults.time_zone,
                  local_currency: defaults.confirm_currency ? "" : defaults.local_currency,
                  vat_mode: modesFor(country).includes(data.vat_mode) ? data.vat_mode : NON_PAYER,
                });
              }}
            >
              <NativeSelectOption value="" disabled>
                {t("signup.selectCountry")}
              </NativeSelectOption>
            </CountrySelect>
            {error("country")}
          </FormRow>
          {data.country && (
            <CompanyRegion
              defaults={countryDefaults[data.country]}
              errors={errors}
              values={data}
              onChange={(key, value) => form.setData(key, value)}
            />
          )}
          <FormRow label={registrationNumberLabel(data.country)} htmlFor="account-registration_no">
            <Input
              inputMode={data.country === CountryCode.Czechia ? "numeric" : "text"}
              className="w-40"
              {...text("registration_no")}
            />
            {error("registration_no")}
          </FormRow>
          <FormRow label={t("signup.street")} htmlFor="account-street">
            <Input {...text("street")} />
            {error("street")}
          </FormRow>
          <FormRow label={t("signup.city")} htmlFor="account-city">
            <Input {...text("city")} />
            {error("city")}
          </FormRow>
          <FormRow label={t("signup.zip")} htmlFor="account-zip">
            <Input className="w-28" {...text("zip")} />
            {error("zip")}
          </FormRow>
          <FormRow label={t("signup.vatModeLabel")}>
            <Segmented
              aria-label={t("signup.vatModeAria")}
              value={data.vat_mode}
              onChange={(v) => form.setData("vat_mode", v)}
              options={modesFor(data.country).map((m) => ({ value: m, label: tc(`vatMode.${m}`) }))}
            />
            {error("vat_mode")}
          </FormRow>
          {data.vat_mode !== NON_PAYER && (
            <FormRow label={vatIdLabel(data.country)} htmlFor="account-vat_no">
              <Input className="w-52" {...text("vat_no")} />
              {error("vat_no")}
            </FormRow>
          )}
        </FieldGroup>
      </SettingsDetail>
    </SettingsForm>
  );
}
