import { SettingsGroup } from "@/types/settings";
import { CompanyRegion } from "@/features/auth/components/company-region";
import type { CountryDefaults } from "@/types/settings";
import { vatIdLabel, vatModeLabel } from "@/lib/labels";
import {
  declaredIdentities,
  retypedIdentities,
  identityCode,
  identityError,
  identityHint,
  identityLabel,
  identityTypesOf,
  isRegistration,
  useIdentityTypes,
  withoutSpaces,
  type Identity,
  type IdentityType,
} from "@/lib/identities";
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
  identities: Identity[];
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

const identitiesFor = (identities: Identity[], types: IdentityType[]) =>
  types.flatMap((type) => {
    const raw = identityCode(identities, type.key);
    const code = isRegistration(type) ? withoutSpaces(raw) : raw.trim();
    return code ? [{ type: type.key, code }] : [];
  });

export interface NewAccountOptions {
  countryVatModes: Record<string, VatMode[]>;
  smallBusinessCountries: string[];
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
  smallBusinessCountries,
  countries,
  countryDefaults,
  onClose,
}: Props) {
  const modesFor = (country: string) => countryVatModes[country] ?? vatModes;
  const { t } = useTranslation("auth");
  const form = useForm<Values>({
    name: "",
    identities: [],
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
  const acceptsVATID = data.vat_mode !== NON_PAYER || smallBusinessCountries.includes(data.country);
  const text = (key: "name" | "street" | "city" | "zip" | "vat_no") => ({
    id: `account-${key}`,
    "aria-invalid": !!errors[key],
    value: data[key],
    onChange: (e: React.ChangeEvent<HTMLInputElement>) => form.setData(key, e.target.value),
  });
  const error = (key: keyof Values) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;
  const identityTypes = useIdentityTypes();
  const types = identityTypesOf(identityTypes, data.country);
  const identityRow = (type: IdentityType) => {
    const message = identityError(errors, data.identities, type.key);
    return (
      <FormRow
        key={type.key}
        label={identityLabel(type.key)}
        htmlFor={`account-identities-${type.key}`}
        hint={identityHint(type.key)}
      >
        <Input
          id={`account-identities-${type.key}`}
          aria-invalid={!!message}
          inputMode={type.numeric ? "numeric" : "text"}
          className="w-40"
          value={identityCode(data.identities, type.key)}
          onChange={(e) =>
            form.setData(
              "identities",
              declaredIdentities(data.identities, types, { type: type.key, code: e.target.value }),
            )
          }
        />
        {message && <FieldError className="w-full">{message}</FieldError>}
      </FormRow>
    );
  };
  return (
    <SettingsForm
      form={form}
      onDismiss={onClose}
      label={t("signup.addAccountSubmit")}
      className="min-w-0"
      onSave={() => {
        form.transform((v) => ({
          name: v.name.trim(),
          identities: identitiesFor(v.identities, identityTypesOf(identityTypes, v.country)),
          street: orNull(v.street),
          city: orNull(v.city),
          zip: orNull(v.zip),
          country: v.country,
          time_zone: v.time_zone,
          local_currency: v.local_currency,
          vat_mode: v.vat_mode,
          vat_no: acceptsVATID ? orNull(v.vat_no) : null,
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
                  identities: retypedIdentities(
                    identityTypes,
                    data.identities,
                    data.country,
                    country,
                  ),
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
          {data.country && types.filter(isRegistration).map(identityRow)}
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
              options={modesFor(data.country).map((m) => ({
                value: m,
                label: vatModeLabel(m, data.country, smallBusinessCountries.includes(data.country)),
              }))}
            />
            {error("vat_mode")}
          </FormRow>
          {acceptsVATID && (
            <FormRow label={vatIdLabel(data.country)} htmlFor="account-vat_no">
              <Input className="w-52" {...text("vat_no")} />
              {error("vat_no")}
            </FormRow>
          )}
          {data.country && types.filter((type) => !isRegistration(type)).map(identityRow)}
        </FieldGroup>
      </SettingsDetail>
    </SettingsForm>
  );
}
