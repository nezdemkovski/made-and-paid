import { FormMethod } from "@/types/shared";
import { useState } from "react";
import { CompanyRegion } from "@/features/auth/components/company-region";
import type { CountryDefaults } from "@/types/settings";
import { NativeSelectOption } from "@/components/ui/native-select";
import { Form, Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PasswordField } from "@/components/common/password-input";
import { Cat } from "@/components/layout/cats";
import { ArrowRightIcon } from "@/components/icons";
import { AuthCard } from "@/components/layout/auth-card";
import { Button } from "@/components/ui/button";
import { Field, FieldDescription, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { CountrySelect } from "@/components/common/country-select";
import { Spinner } from "@/components/ui/spinner";

interface Props {
  setup?: boolean;
  minPasswordLength?: number;
  countries: string[];
  countryDefaults: Record<string, CountryDefaults>;
}

export default function Register({ setup, minPasswordLength, countries, countryDefaults }: Props) {
  const [country, setCountry] = useState("");
  const { t } = useTranslation("auth");
  return (
    <AuthCard
      title={setup ? t("signup.workspace") : t("signup.submit")}
      artwork={
        setup ? (
          <div className="flex items-center justify-between gap-4 overflow-hidden border-b border-ink bg-mint px-5 py-3 text-ink md:flex-col md:items-start md:justify-center md:gap-10 md:border-r md:border-b-0 md:p-8 lg:p-10">
            <p className="font-heading text-2xl leading-none font-extrabold tracking-tight text-balance md:text-hero lg:text-hero-lg">
              {t("signup.welcome")}
            </p>
            <div className="relative aspect-3/2 w-28 shrink-0 md:w-full" aria-hidden="true">
              <img src={Cat.Writing} alt="" draggable={false} className="cat-eyes w-full" />
              <img
                src={Cat.Writing + "#closed"}
                alt=""
                draggable={false}
                className="cat-blink absolute inset-0 w-full"
              />
            </div>
          </div>
        ) : undefined
      }
    >
      {setup ? (
        <p className="text-muted-foreground">{t("signup.ownerHint")}</p>
      ) : (
        <p className="text-sm text-muted-foreground">
          {t("signup.haveAccount")}{" "}
          <Link href="/login" className="font-semibold">
            {t("signup.signIn")}
          </Link>
          .
        </p>
      )}
      <Form
        action="/register"
        method={FormMethod.Post}
        resetOnError={["password"]}
        className="mt-7"
      >
        {({ errors, processing }) => (
          <>
            <FieldGroup className="gap-4">
              {setup && <input type="hidden" name="first_owner" value="true" />}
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
                {setup ? t("signup.owner") : t("signup.submit")}
                {setup && !processing && <ArrowRightIcon />}
              </Button>
            </FieldGroup>
          </>
        )}
      </Form>
    </AuthCard>
  );
}
