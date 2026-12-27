import { FormMethod } from "@/types/shared";
import { useState } from "react";
import { Form } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { AuthCard } from "@/components/layout/auth-card";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";

export default function TwoFactorChallenge() {
  const { t } = useTranslation("auth");
  const [backup, setBackup] = useState(false);
  const field = backup ? "recovery_code" : "code";
  return (
    <AuthCard title={t("twoFactor.title")}>
      <p className="text-muted-foreground">
        {t(backup ? "twoFactor.recoveryHint" : "twoFactor.hint")}
      </p>
      <Form action="/two-factor-challenge" method={FormMethod.Post} className="mt-8">
        {({ errors, processing, clearErrors }) => (
          <FieldGroup className="gap-4">
            <Field data-invalid={!!errors.code}>
              <FieldLabel htmlFor={field}>
                {backup ? t("twoFactor.backupCode") : t("twoFactor.code")}
              </FieldLabel>
              <Input
                key={field}
                size={backup ? "xl" : "code"}
                id={field}
                name="code"
                className={backup ? "text-center" : undefined}
                autoFocus
                required
                inputMode={backup ? "text" : "numeric"}
                autoComplete="one-time-code"
                placeholder={backup ? "xxxxx-xxxxx" : "––– –––"}
                aria-invalid={!!errors.code}
              />
            </Field>
            {errors.code && <FieldError className="text-center">{errors.code}</FieldError>}
            <Button
              type="submit"
              variant="secondary"
              size="auth"
              className="w-full"
              disabled={processing}
            >
              {processing && <Spinner data-icon="inline-start" />}
              {t("twoFactor.verify")}
            </Button>
            <Button
              type="button"
              variant="link-muted"
              size="sm"
              onClick={() => {
                setBackup((b) => !b);
                clearErrors();
              }}
            >
              {backup ? t("twoFactor.useApp") : t("twoFactor.useBackup")}
            </Button>
          </FieldGroup>
        )}
      </Form>
    </AuthCard>
  );
}
