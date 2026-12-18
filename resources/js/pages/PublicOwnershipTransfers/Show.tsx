import { AuthCard } from "@/components/layout/auth-card";
import { Link, router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PasswordField } from "@/components/common/password-input";
import { Button } from "@/components/ui/button";
import { Field, FieldError, FieldGroup, FieldLabel } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import type { TransferView } from "@/types/ownership";
import { TransferSide } from "@/types/ownership";

interface Props {
  transfer: TransferView;
  token: string;
  minPasswordLength: number;
}

export default function Show({ transfer, token, minPasswordLength }: Props) {
  const { t } = useTranslation("auth");
  const form = useForm({ name: "", password: "" });
  const owner = transfer.side === TransferSide.Owner;
  const confirmed = owner ? transfer.owner_confirmed : transfer.new_owner_confirmed;
  const names = { account: transfer.account_name, email: transfer.email };
  return (
    <AuthCard title={t(owner ? "transfer.ownerTitle" : "transfer.newOwnerTitle", names)}>
      <div className="mt-6 flex flex-col gap-5">
        {transfer.completed ? (
          <>
            <p className="text-center">{t("transfer.completed", names)}</p>
            <Button
              variant="secondary"
              size="lg"
              render={<Link href="/login" />}
              nativeButton={false}
            >
              {t("transfer.signIn")}
            </Button>
          </>
        ) : confirmed ? (
          <p className="text-center">{t("transfer.waiting")}</p>
        ) : transfer.sign_out_first ? (
          <>
            <p className="text-center">{t("transfer.signOutFirst", names)}</p>
            <Button
              variant="secondary"
              size="lg"
              onClick={() => {
                const back = window.location.href;
                router.post("/logout", {}, { onSuccess: () => router.visit(back) });
              }}
            >
              {t("transfer.signOut")}
            </Button>
          </>
        ) : (
          <form
            className="flex flex-col gap-6"
            onSubmit={(e) => {
              e.preventDefault();
              form.transform((d) => (transfer.needs_login ? d : {}));
              form.post(`/public/ownership-transfers/${encodeURIComponent(token)}/confirmations`, {
                onError: () => form.reset("password"),
              });
            }}
          >
            <p className="text-center">
              {t(owner ? "transfer.ownerText" : "transfer.newOwnerText", names)}
            </p>
            {transfer.needs_login && (
              <FieldGroup className="gap-4">
                <Field>
                  <FieldLabel htmlFor="transfer-email">{t("invite.email")}</FieldLabel>
                  <Input
                    id="transfer-email"
                    size="lg"
                    type="email"
                    autoComplete="username"
                    value={transfer.email}
                    readOnly
                  />
                </Field>
                <Field data-invalid={!!form.errors.name}>
                  <FieldLabel htmlFor="transfer-name">{t("invite.name")}</FieldLabel>
                  <Input
                    id="transfer-name"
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
                  id="transfer-password"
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
            )}
            <Button type="submit" variant="secondary" size="auth" disabled={form.processing}>
              {form.processing && <Spinner data-icon="inline-start" />}
              {t("transfer.confirm")}
            </Button>
          </form>
        )}
      </div>
    </AuthCard>
  );
}
