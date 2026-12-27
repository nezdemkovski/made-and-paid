import { FormMethod } from "@/types/shared";
import { Form, Link } from "@inertiajs/react";
import { useRef } from "react";
import { ArrowRightIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { PasswordField } from "@/components/common/password-input";
import { AuthCard } from "@/components/layout/auth-card";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";

const INVALID_CREDENTIALS = "These credentials do not match our records.";

const LoginStatus = {
  PasswordReset: "Your password has been reset.",
  SetupComplete: "Setup complete",
  Expired: "Your login has expired. Please log in again.",
} as const;

type LoginStatus = (typeof LoginStatus)[keyof typeof LoginStatus];

interface Props {
  status: LoginStatus | null;
  canSignUp?: boolean;
}

export default function Login({ status, canSignUp }: Props) {
  const { t } = useTranslation("auth");
  const fields = useRef<HTMLDivElement>(null);
  return (
    <AuthCard title={t("login.title")}>
      {canSignUp !== false && (
        <p className="text-sm text-muted-foreground">
          {t("login.noAccount")} <Link href="/register">{t("login.signUp")}</Link>
        </p>
      )}
      {status && (
        <Alert className="mt-4">
          <AlertDescription>
            {status === LoginStatus.PasswordReset
              ? t("reset.done")
              : status === LoginStatus.SetupComplete
                ? t("signup.claimed")
                : status === LoginStatus.Expired
                  ? t("login.expired")
                  : status}
          </AlertDescription>
        </Alert>
      )}
      <Form
        action="/login"
        method={FormMethod.Post}
        className="mt-7"
        resetOnError={["password"]}
        onError={(errors) => {
          const field =
            errors.email && errors.email !== INVALID_CREDENTIALS ? "#email" : "#password";
          requestAnimationFrame(() =>
            fields.current?.querySelector<HTMLInputElement>(field)?.focus(),
          );
        }}
        transform={(data) => ({ ...data, remember: data.remember === "on" })}
      >
        {({ errors, processing, clearErrors }) => (
          <FieldGroup ref={fields} className="gap-5">
            <Field data-invalid={!!errors.email}>
              <FieldLabel htmlFor="email">{t("login.email")}</FieldLabel>
              <Input
                id="email"
                name="email"
                type="email"
                size="lg"
                autoCapitalize="off"
                autoComplete="username"
                autoFocus
                required
                aria-invalid={!!errors.email}
                onChange={() => {
                  if (errors.email) clearErrors();
                }}
              />
              {errors.email && errors.email !== INVALID_CREDENTIALS && (
                <FieldError>{errors.email}</FieldError>
              )}
            </Field>
            <PasswordField
              id="password"
              name="password"
              label={t("login.password")}
              required
              autoComplete="current-password"
              error={errors.email === INVALID_CREDENTIALS ? errors.email : errors.password}
              onChange={() => {
                if (errors.email || errors.password) clearErrors();
              }}
              extra={
                <Link href="/forgot-password" className="text-sm">
                  {t("login.forgot")}
                </Link>
              }
            />
            <Field orientation="horizontal">
              <Checkbox id="remember" name="remember" />
              <FieldLabel htmlFor="remember">{t("login.remember")}</FieldLabel>
            </Field>
            <Button type="submit" variant="secondary" size="auth" disabled={processing}>
              {t("login.submit")}
              {processing ? <Spinner /> : <ArrowRightIcon />}
            </Button>
          </FieldGroup>
        )}
      </Form>
    </AuthCard>
  );
}
