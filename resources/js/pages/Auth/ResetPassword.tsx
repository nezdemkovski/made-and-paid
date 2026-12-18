import { FormMethod } from "@/types/shared";
import { Form, Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PasswordField } from "@/components/common/password-input";
import { AuthCard } from "@/components/layout/auth-card";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";

interface Props {
  token: string;
  email: string;
  minPasswordLength?: number;
}

export default function ResetPassword({ token, email, minPasswordLength }: Props) {
  const { t } = useTranslation("auth");
  return (
    <AuthCard title={t("reset.title")}>
      <Form
        action="/reset-password"
        method={FormMethod.Post}
        resetOnError={["password"]}
        className="mt-7"
      >
        {({ errors, processing }) => (
          <FieldGroup className="gap-4">
            <input type="hidden" name="token" value={token} />
            <Field data-invalid={!!errors.email}>
              <FieldLabel htmlFor="email">{t("login.email")}</FieldLabel>
              <Input
                id="email"
                name="email"
                type="email"
                size="lg"
                defaultValue={email}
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
              label={t("reset.password")}
              required
              autoFocus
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
              {t("reset.submit")}
            </Button>
            {errors.email && (
              <Link href="/forgot-password" className="self-center text-sm font-semibold">
                {t("reset.requestNew")}
              </Link>
            )}
          </FieldGroup>
        )}
      </Form>
    </AuthCard>
  );
}
