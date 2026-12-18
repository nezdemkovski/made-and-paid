import { FormMethod } from "@/types/shared";
import { useState } from "react";
import { CompanyRegion } from "@/features/auth/components/company-region";
import type { CountryDefaults } from "@/types/settings";
import { NativeSelectOption } from "@/components/ui/native-select";
import { Form, Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PasswordField } from "@/components/common/password-input";
import { AuthCard } from "@/components/layout/auth-card";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { CountrySelect } from "@/components/common/country-select";
import { Spinner } from "@/components/ui/spinner";

interface Props {
  minPasswordLength?: number;
  countries: string[];
  countryDefaults: Record<string, CountryDefaults>;
}

export default function Register({ minPasswordLength, countries, countryDefaults }: Props) {
  const [country, setCountry] = useState("");
  const { t } = useTranslation("auth");
  return (
    <AuthCard title={t("signup.submit")}>
      <p className="text-sm text-muted-foreground">
        {t("signup.haveAccount")}{" "}
        <Link href="/login" className="font-semibold">
          {t("signup.signIn")}
        </Link>
        .
      </p>
      <Form
        action="/register"
        method={FormMethod.Post}
        resetOnError={["password"]}
        className="mt-7"
      >
        {({ errors, processing }) => (
          <>
            <FieldGroup className="gap-4">
              <Field data-invalid={!!errors.name}>
                <FieldLabel htmlFor="name">{t("signup.name")}</FieldLabel>
                <Input
                  id="name"
                  name="name"
                  autoFocus
                  required
                  autoComplete="organization"
                  size="lg"
                  placeholder={t("signup.nameHint")}
                  aria-invalid={!!errors.name}
                />
                {errors.name && <FieldError>{errors.name}</FieldError>}
              </Field>
              <Field data-invalid={!!errors.country}>
                <FieldLabel htmlFor="country">{t("signup.country")}</FieldLabel>
                <CountrySelect
                  id="country"
                  name="country"
                  countries={countries}
                  value={country}
                  onChange={(e) => setCountry(e.target.value)}
                  required
                  aria-describedby="country-hint"
                  aria-invalid={!!errors.country}
                >
                  <NativeSelectOption value="" disabled>
                    {t("signup.selectCountry")}
                  </NativeSelectOption>
                </CountrySelect>
                <FieldDescription id="country-hint">{t("signup.countryHint")}</FieldDescription>
                {errors.country && <FieldError>{errors.country}</FieldError>}
              </Field>
              {country && (
                <CompanyRegion key={country} defaults={countryDefaults[country]} errors={errors} />
              )}
              <Field data-invalid={!!errors.email}>
                <FieldLabel htmlFor="email">{t("signup.email")}</FieldLabel>
                <Input
                  id="email"
                  name="email"
                  type="email"
                  size="lg"
                  autoCapitalize="off"
                  required
                  autoComplete="username"
                  aria-invalid={!!errors.email}
                />
                {errors.email && <FieldError>{errors.email}</FieldError>}
              </Field>
              <PasswordField
                id="password"
                name="password"
                label={t("signup.password")}
                required
                minLength={minPasswordLength}
                autoComplete="new-password"
                error={errors.password}
              />
              <Button
                type="submit"
                variant="secondary"
                size="auth"
                className="w-full"
                disabled={processing}
              >
                {processing && <Spinner data-icon="inline-start" />}
                {t("signup.submit")}
              </Button>
            </FieldGroup>
          </>
        )}
      </Form>
    </AuthCard>
  );
}
