import { registrationNumberLabel, vatIdLabel } from "@/lib/labels";
import { useWorkspacePage } from "@/lib/workspace";
import { ViesResult } from "@/types/contacts";
import { Link, type InertiaPrecognitiveFormProps } from "@inertiajs/react";
import { AresButton } from "@/features/countries/cz/registry/ares-lookup";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Button } from "@/components/ui/button";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { CountrySelect } from "@/components/common/country-select";
import { useContactRegistry, type ContactValues } from "@/features/subjects/lib/contact-values";
import { reloadLookup, useLookup } from "@/lib/lookups";
import { cn } from "cn";
import type { ContactFormProps } from "@/types/contacts";

const id = (key: keyof ContactValues) => `s-${key}`;
const useFormProps = () => useWorkspacePage<ContactFormProps>().props;

function ViesStatus({ vatNo, country }: { vatNo: string; country: string }) {
  const { t } = useTranslation("subjects");
  const { vies } = useFormProps();
  const term = vatNo.replace(/\s/g, "").toUpperCase();
  const valid = /^[A-Z]{2}[0-9A-Z]{2,12}$/.test(term);
  useLookup("vies", valid ? { vat_no: term } : null, 600);
  if (!valid || vies?.vat_no !== term) return null;
  if (vies.result === ViesResult.Unavailable) {
    return (
      <p className="text-sm text-muted-foreground">
        {t("vies.unavailable")}{" "}
        <Button
          type="button"
          variant="link"
          size="inline"
          onClick={() => reloadLookup("vies", { vat_no: term })}
        >
          {t("vies.retry")}
        </Button>
      </p>
    );
  }
  return (
    <p
      className={cn(
        "text-sm",
        vies.result === ViesResult.Valid ? "text-primary" : "text-muted-foreground",
      )}
    >
      {vies.result === ViesResult.Valid
        ? t("vies.valid", { context: country })
        : t("vies.invalid", { context: country })}
    </p>
  );
}

function DuplicateWarning({
  registrationNo,
  country,
}: {
  registrationNo: string;
  country: string;
}) {
  const { t } = useTranslation("subjects");
  const { duplicate } = useFormProps();
  const term = registrationNo.replace(/\s/g, "");
  useLookup("duplicate", term.length >= 6 ? { registration_no: term, country } : null, 400);
  if (
    term.length < 6 ||
    duplicate?.country !== country ||
    duplicate.registration_no !== term ||
    !duplicate.contact
  )
    return null;
  return (
    <p className="text-sm text-destructive">
      <Link href={`/contacts/${duplicate.contact.id}`}>{t("duplicate", { context: country })}</Link>
    </p>
  );
}

export function SubjectFields({
  form,
  onChange,
}: {
  form: InertiaPrecognitiveFormProps<ContactValues>;
  onChange: (patch: Partial<ContactValues>) => void;
}) {
  const { data: value, errors } = form;
  const { t } = useTranslation("subjects");
  const registry = useContactRegistry(value.country);
  const { countries } = useFormProps();
  const text = (k: keyof ContactValues) => ({
    id: id(k),
    value: (value[k] as string | null | undefined) ?? "",
    "aria-invalid": !!errors[k],
    onChange: (e: React.ChangeEvent<HTMLInputElement>) => onChange({ [k]: e.target.value }),
  });
  const error = (k: keyof ContactValues) =>
    errors[k] && <FieldError className="w-full">{errors[k]}</FieldError>;

  return (
    <>
      <FormRow label={t("fields.name")} htmlFor={id("name")} required>
        <Input {...text("name")} required className="max-w-sm" />
        {error("name")}
      </FormRow>
      <FormRow label={t("fields.email")} htmlFor={id("email")}>
        <Input
          {...text("email")}
          type="email"
          onBlur={() => form.validate("email")}
          className="max-w-sm"
        />
        {error("email")}
      </FormRow>
      <FormRow label={t("fields.street")} htmlFor={id("street")}>
        <Input {...text("street")} className="max-w-sm" />
      </FormRow>
      <FormRow label={t("fields.city")} htmlFor={id("city")}>
        <Input {...text("city")} className="max-w-sm" />
      </FormRow>
      <FormRow label={t("fields.zip")} htmlFor={id("zip")}>
        <Input {...text("zip")} className="max-w-32" />
      </FormRow>
      <FormRow label={t("fields.country")} htmlFor={id("country")} required>
        <CountrySelect
          countries={countries}
          id={id("country")}
          className="w-full max-w-sm"
          value={value.country}
          onChange={(e) =>
            onChange({ country: e.target.value, ...(registry && { update_from_ares: null }) })
          }
        />
        {error("country")}
      </FormRow>
      <FormRow label={registrationNumberLabel(value.country)} htmlFor={id("registration_no")}>
        <div className="flex flex-col gap-1">
          <div className="flex flex-wrap items-center gap-2">
            <Input {...text("registration_no")} className="max-w-40" />
            {registry && <AresButton registrationNo={value.registration_no} onPick={onChange} />}
          </div>
          {value.registration_no && (
            <DuplicateWarning registrationNo={value.registration_no} country={value.country} />
          )}
          {error("registration_no")}
        </div>
      </FormRow>
      <FormRow label={vatIdLabel(value.country)} htmlFor={id("vat_no")}>
        <div className="flex flex-col gap-1">
          <Input {...text("vat_no")} className="max-w-40" />
          {value.vat_no && <ViesStatus vatNo={value.vat_no} country={value.country} />}
          {error("vat_no")}
        </div>
      </FormRow>
      <FormRow
        label={t("fields.localTaxId", { context: value.country })}
        htmlFor={id("local_tax_id")}
        hint={t("hints.localTaxId", { context: value.country })}
      >
        <Input {...text("local_tax_id")} className="max-w-40" />
        {error("local_tax_id")}
      </FormRow>
    </>
  );
}
