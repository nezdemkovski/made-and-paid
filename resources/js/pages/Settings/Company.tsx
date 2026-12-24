import { SettingsGroup } from "@/types/settings";
import { CompanyRegion } from "@/features/auth/components/company-region";
import { vatIdLabel, vatModeLabel } from "@/lib/labels";
import {
  declaredIdentities,
  identityCode,
  identityError,
  identityHint,
  identityLabel,
  identityTypesOf,
  isRegistration,
  useIdentityTypes,
  type IdentityType,
} from "@/lib/identities";
import { useChangedSettings } from "@/features/settings/lib/changed-settings";
import { router, useForm } from "@inertiajs/react";
import { BuildingIcon, ContactRoundIcon, StampIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Segmented } from "@/components/common/segmented";
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { useAccess, useToday } from "@/features/navigation/lib/shell-props";
import { CountryFeature } from "@/types/shared";
import { BillingWorkspace } from "@/features/settings/components/billing-address";
import { BillingOverview } from "@/features/settings/components/billing-overview";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { VerificationForm } from "@/features/settings/components/sudo-gate";
import { usePasswordConfirmed, useProtectedSettings } from "@/features/settings/lib/sudo";
import { bindFields } from "@/lib/fields";
import { countryName } from "@/lib/format";
import { VatMode } from "@/types/documents";
import type { CompanyProfile } from "@/types/settings";

interface Props {
  company: CompanyProfile;
  vatModes: VatMode[];
  editing: boolean;
}

type CompanyForm = Omit<CompanyProfile, "vat_payer" | "local_currency">;

const pick = (c: CompanyProfile): CompanyForm => ({
  name: c.name,
  full_name: c.full_name,
  street: c.street,
  city: c.city,
  zip: c.zip,
  country: c.country,
  time_zone: c.time_zone,
  identities: c.identities,
  vat_no: c.vat_no,
  vat_mode: c.vat_mode,
  registration_note: c.registration_note,
  email: c.email,
  phone: c.phone,
  web: c.web,
});

export default function Company({ company, vatModes, editing }: Props) {
  const today = useToday();
  if (!editing) return <BillingOverview supplier={company} since={today} counts={null} />;
  return <Editor key={JSON.stringify(company)} company={company} vatModes={vatModes} />;
}

const cancel = () => router.visit("/settings/company", { replace: true });

function Editor({ company, vatModes }: Omit<Props, "editing">) {
  const { t } = useTranslation("settings");
  const { t: tc } = useTranslation();
  const { supports } = useAccess();
  const smallBusiness = supports(CountryFeature.SmallBusinessExemption);
  const confirmed = usePasswordConfirmed();
  const { save } = useProtectedSettings();
  const form = useForm<CompanyForm>(pick(company));
  form.transform(useChangedSettings(pick(company)));
  const { data } = form;
  const { error, errors, text, optional } = bindFields(form);
  const types = identityTypesOf(useIdentityTypes(), company.country);
  const identityField = (type: IdentityType) => {
    const message = identityError(errors, data.identities, type.key);
    const hint = identityHint(type.key);
    return (
      <Field key={type.key} data-invalid={!!message}>
        <FieldLabel htmlFor={`identities-${type.key}`}>{identityLabel(type.key)}</FieldLabel>
        <Input
          id={`identities-${type.key}`}
          aria-invalid={!!message}
          value={identityCode(data.identities, type.key)}
          onChange={(e) =>
            form.setData((d) => ({
              ...d,
              identities: declaredIdentities(d.identities, types, {
                type: type.key,
                code: e.target.value,
              }),
            }))
          }
        />
        {hint && <FieldDescription>{hint}</FieldDescription>}
        {message && <FieldError className="w-full">{message}</FieldError>}
      </Field>
    );
  };
  if (!confirmed && !form.isDirty) {
    return (
      <BillingWorkspace company={company} editing>
        <section className="@container my-auto flex flex-col gap-5">
          <SettingsArt group={SettingsGroup.Security} />
          <h2 className="text-3xl font-extrabold tracking-tight">{t("sudo.title")}</h2>
          <p className="wrap-anywhere text-muted-foreground">
            {t("sudo.billing", { company: company.name })}
          </p>
          <VerificationForm destination="/settings/company?edit=1" onCancel={cancel} />
        </section>
      </BillingWorkspace>
    );
  }
  return (
    <BillingWorkspace company={data} editing>
      <SettingsForm
        form={form}
        className="flex flex-col gap-6"
        onDismiss={cancel}
        onSave={(done) => {
          save(tc("actions.save"), () =>
            form.put("/settings/company", { replace: true, onSuccess: done }),
          );
        }}
      >
        <section>
          <h2 className="mb-4 flex items-center gap-2 text-xl font-bold">
            <BuildingIcon className="size-5" />
            {t("companyAddress")}
          </h2>
          <FieldGroup className="gap-4">
            <Field data-invalid={!!errors.name}>
              <FieldLabel htmlFor="name">
                {t("billing.name")} <span className="text-destructive">*</span>
              </FieldLabel>
              <Input {...text("name")} required maxLength={255} autoComplete="organization" />
              {error("name")}
            </Field>
            <div className="grid gap-4 @sm/billing:grid-cols-[1.4fr_1fr]">
              <Field data-invalid={!!errors.street}>
                <FieldLabel htmlFor="street">{t("billing.street")}</FieldLabel>
                <Input {...optional("street")} autoComplete="address-line1" />
                {error("street")}
              </Field>
              <Field data-invalid={!!errors.country}>
                <FieldLabel htmlFor="country">{t("billing.country")}</FieldLabel>
                <Input id="country" readOnly value={countryName(data.country)} />
                <FieldDescription>{t("billing.countryFixed")}</FieldDescription>
                {error("country")}
              </Field>
            </div>
            <CompanyRegion
              defaults={company}
              values={{ local_currency: company.local_currency, time_zone: data.time_zone }}
              errors={errors}
              onChange={(_, value) => form.setData("time_zone", value)}
            />
            <div className="grid grid-cols-[1.4fr_1fr] gap-4">
              <Field data-invalid={!!errors.city}>
                <FieldLabel htmlFor="city">{t("billing.city")}</FieldLabel>
                <Input {...optional("city")} autoComplete="address-level2" />
                {error("city")}
              </Field>
              <Field data-invalid={!!errors.zip}>
                <FieldLabel htmlFor="zip">{t("billing.zip")}</FieldLabel>
                <Input {...optional("zip")} autoComplete="postal-code" />
                {error("zip")}
              </Field>
            </div>
          </FieldGroup>
        </section>
        <section className="pt-3">
          <h2 className="mb-4 flex items-center gap-2 text-xl font-bold">
            <StampIcon className="size-5" />
            {t("registration")}
          </h2>
          <FieldGroup className="gap-4">
            <Field data-invalid={!!errors.vat_mode}>
              <span className="text-sm font-semibold">{t("billing.vatMode")}</span>
              <Segmented
                aria-label={t("billing.vatMode")}
                equalWidth
                value={data.vat_mode}
                onChange={(vat_mode: VatMode) => form.setData("vat_mode", vat_mode)}
                options={vatModes.map((value) => ({
                  value,
                  label: vatModeLabel(value, company.country, smallBusiness),
                }))}
              />
              {!smallBusiness && data.vat_mode === VatMode.NonVatPayer && company.vat_no && (
                <FieldDescription>
                  {t("billing.removeVat", { context: company.country })}
                </FieldDescription>
              )}
              {error("vat_mode")}
            </Field>
            <div className="grid grid-cols-2 gap-4">
              {types.filter(isRegistration).map(identityField)}
              {(smallBusiness || data.vat_mode !== VatMode.NonVatPayer) && (
                <Field data-invalid={!!errors.vat_no}>
                  <FieldLabel htmlFor="vat_no">{vatIdLabel(company.country)}</FieldLabel>
                  <Input {...optional("vat_no")} />
                  {error("vat_no")}
                </Field>
              )}
              {types.filter((type) => !isRegistration(type)).map(identityField)}
            </div>
            <Field data-invalid={!!errors.registration_note}>
              <FieldLabel htmlFor="registration_note">{t("billing.registrationNote")}</FieldLabel>
              <Input {...optional("registration_note")} />
              <FieldDescription>{t("billing.registrationNoteHint")}</FieldDescription>
              {error("registration_note")}
            </Field>
          </FieldGroup>
        </section>
        <section className="pt-3">
          <h2 className="mb-4 flex items-center gap-2 text-xl font-bold">
            <ContactRoundIcon className="size-5" />
            {t("billing.contact")}
          </h2>
          <FieldGroup className="grid gap-4 @sm/billing:grid-cols-2">
            {(
              [
                ["full_name", "fullName", "text", "name"],
                ["email", "email", "email", "email"],
                ["phone", "phone", "tel", "tel"],
                ["web", "web", "text", "url"],
              ] as const
            ).map(([field, label, type, autoComplete]) => (
              <Field key={field} data-invalid={!!errors[field]}>
                <FieldLabel htmlFor={field}>{t(`billing.${label}`)}</FieldLabel>
                <Input {...optional(field)} type={type} autoComplete={autoComplete} />
                {error(field)}
              </Field>
            ))}
          </FieldGroup>
        </section>
      </SettingsForm>
    </BillingWorkspace>
  );
}
