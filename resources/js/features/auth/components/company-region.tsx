import { useTranslation } from "react-i18next";
import { Field, FieldLabel, FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import type { CountryDefaults } from "@/types/settings";

const zones = Intl.supportedValuesOf("timeZone");
const zoneOptions = zones.map((zone) => (
  <NativeSelectOption key={zone} value={zone}>
    {zone.replaceAll("_", " ")}
  </NativeSelectOption>
));

type Region = Pick<CountryDefaults, "local_currency" | "time_zone">;

interface Props {
  defaults: CountryDefaults;
  errors: Partial<Record<keyof Region, string>>;
  values?: Region;
  onChange?: (key: keyof Region, value: string) => void;
}

export function CompanyRegion({ defaults, values, errors, onChange }: Props) {
  const { t } = useTranslation("auth");
  const zone = defaults.time_zone;
  const currency = defaults.local_currency;
  return (
    <div className="grid min-w-0 gap-4 sm:grid-cols-[1fr_1.6fr]">
      <Field data-invalid={!!errors.local_currency}>
        <FieldLabel htmlFor="local_currency">{t("signup.currency")}</FieldLabel>
        {defaults.confirm_currency ? (
          <NativeSelect
            id="local_currency"
            name="local_currency"
            required
            className="w-full"
            aria-invalid={!!errors.local_currency}
            value={values?.local_currency}
            defaultValue={values ? undefined : ""}
            onChange={(e) => onChange?.("local_currency", e.target.value)}
          >
            <NativeSelectOption value="" disabled>
              {t("signup.confirmCurrency", { currency })}
            </NativeSelectOption>
            <NativeSelectOption value={currency}>{currency}</NativeSelectOption>
          </NativeSelect>
        ) : (
          <Input readOnly id="local_currency" name="local_currency" value={currency} />
        )}
        {errors.local_currency && <FieldError>{errors.local_currency}</FieldError>}
      </Field>
      <Field data-invalid={!!errors.time_zone}>
        <FieldLabel htmlFor="time_zone">{t("signup.timeZone")}</FieldLabel>
        <NativeSelect
          id="time_zone"
          name="time_zone"
          className="w-full min-w-0"
          required
          aria-invalid={!!errors.time_zone}
          value={values?.time_zone}
          defaultValue={values ? undefined : zone}
          onChange={(e) => onChange?.("time_zone", e.target.value)}
        >
          <NativeSelectOption value="UTC">UTC</NativeSelectOption>
          {zone !== "UTC" && !zones.includes(zone) && (
            <NativeSelectOption value={zone}>{zone.replaceAll("_", " ")}</NativeSelectOption>
          )}
          {zoneOptions}
        </NativeSelect>
        {errors.time_zone && <FieldError>{errors.time_zone}</FieldError>}
      </Field>
    </div>
  );
}
