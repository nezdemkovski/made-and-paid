import { AuthCard } from "@/components/layout/auth-card";
import { Link, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PasswordField } from "@/components/common/password-input";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import type { Invitation } from "@/types/members";

interface Props {
  invitation: Invitation;
  token: string;
  minPasswordLength: number;
}

export default function Show({ invitation, token, minPasswordLength }: Props) {
  const { t } = useTranslation("auth");
  const form = useForm({ invitation: token, email: invitation.email, name: "", password: "" });
  return (
    <AuthCard title={t("invite.title", { account: invitation.account_name })}>
      <div className="mt-6 flex flex-col gap-5">
        {invitation.has_login ? (
          <Button
            variant="secondary"
            size="lg"
            render={
              <Link href={`/accepted-invitations/create?token=${encodeURIComponent(token)}`} />
            }
            nativeButton={false}
          >
            {t("invite.submit")}
          </Button>
        ) : (
          <form
            className="flex flex-col gap-6"
            onSubmit={(e) => {
              e.preventDefault();
              form.post("/register", { onError: () => form.reset("password") });
            }}
          >
            <FieldGroup className="gap-4">
              <Field data-invalid={!!form.errors.email}>
                <FieldLabel htmlFor="invite-email">{t("invite.email")}</FieldLabel>
                <Input
                  id="invite-email"
                  size="lg"
                  type="email"
                  autoComplete="username"
                  value={invitation.email}
                  readOnly
                />
                {form.errors.email && <FieldError>{form.errors.email}</FieldError>}
              </Field>
              <Field data-invalid={!!form.errors.name}>
                <FieldLabel htmlFor="invite-name">{t("invite.name")}</FieldLabel>
                <Input
                  id="invite-name"
                  size="lg"
                  required
                  autoComplete="name"
                  aria-invalid={!!form.errors.name}
                  value={form.data.name}
                  onChange={(e) => form.setData("name", e.target.value)}
                />
                {form.errors.name && <FieldError>{form.errors.name}</FieldError>}
              </Field>
              <PasswordField
                id="invite-password"
                name="password"
                label={t("invite.password")}
                required
                minLength={minPasswordLength}
                autoComplete="new-password"
                error={form.errors.password}
                value={form.data.password}
                onChange={(e) => form.setData("password", e.target.value)}
              />
            </FieldGroup>
            <Button type="submit" variant="secondary" size="auth" disabled={form.processing}>
              {form.processing && <Spinner data-icon="inline-start" />}
              {t("invite.submit")}
            </Button>
          </form>
        )}
      </div>
    </AuthCard>
  );
}
