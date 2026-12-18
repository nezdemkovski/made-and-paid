import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { useForm, usePage } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { SecurityPanel } from "@/features/auth/components/security-panel";
import { SignedInUsername } from "@/components/common/signed-in-username";
import { PasswordField } from "@/components/common/password-input";
import { PageHeader } from "@/components/layout/page";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { Field, FieldLabel, FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import type { PendingTransfer } from "@/types/ownership";

interface Props {
  transfer: PendingTransfer | null;
}

export default function Create({ transfer }: Props) {
  const { t } = useTranslation("auth");
  const links = usePage().flash.ownershipTransferLinks;
  const cancelling = useForm({});
  const form = useForm({ password: "", email: "" });
  const { dateTime } = useCompanyClock();
  const expires = transfer ? dateTime(transfer.expires_at) : null;
  return (
    <>
      <PageHeader title={t("ownershipTransfer.title")} />
      <SecurityPanel
        title={t("ownershipTransfer.toWhom")}
        description={t("ownershipTransfer.intro")}
      >
        {transfer && expires && (
          <Alert>
            <AlertTitle>{t("ownershipTransfer.pending", { email: transfer.email })}</AlertTitle>
            <AlertDescription>
              <p>
                {t("ownershipTransfer.expires", { at: `${expires.date} ${expires.time}` })}{" "}
                {t(
                  transfer.owner_confirmed
                    ? "ownershipTransfer.ownerYes"
                    : "ownershipTransfer.ownerNo",
                )}{" "}
                {t(
                  transfer.new_owner_confirmed
                    ? "ownershipTransfer.newOwnerYes"
                    : "ownershipTransfer.newOwnerNo",
                )}
              </p>
              {links && (
                <div className="mt-3 flex flex-col gap-2">
                  <p>{t("ownershipTransfer.linksText")}</p>
                  <Input
                    readOnly
                    aria-label={t("ownershipTransfer.ownerLink")}
                    value={links.owner_url}
                    onFocus={(e) => e.target.select()}
                  />
                  <Input
                    readOnly
                    aria-label={t("ownershipTransfer.newOwnerLink")}
                    value={links.new_owner_url}
                    onFocus={(e) => e.target.select()}
                  />
                </div>
              )}
              <Button
                variant="outline"
                size="sm"
                className="mt-3"
                disabled={cancelling.processing}
                onClick={() =>
                  cancelling.delete(`/settings/ownership-transfers/${transfer.id}`, {
                    preserveScroll: true,
                  })
                }
              >
                {t("ownershipTransfer.cancel")}
              </Button>
            </AlertDescription>
          </Alert>
        )}
        <form
          className="flex flex-col gap-4 sm:gap-5"
          onSubmit={(event) => {
            event.preventDefault();
            const fields = event.currentTarget;
            form.post("/settings/ownership-transfers", {
              onSuccess: () => form.reset(),
              onError: (errors) => {
                form.reset("password");
                fields
                  .querySelector<HTMLInputElement>(
                    errors.email ? "#transfer-email" : "#transfer-password",
                  )
                  ?.focus();
              },
            });
          }}
        >
          <Field data-invalid={!!form.errors.email}>
            <FieldLabel htmlFor="transfer-email">{t("ownershipTransfer.email")}</FieldLabel>
            <Input
              id="transfer-email"
              type="email"
              autoComplete="off"
              required
              size="lg"
              aria-invalid={!!form.errors.email}
              value={form.data.email}
              onChange={(e) => {
                form.setData("email", e.target.value);
                if (form.errors.email) form.clearErrors("email");
              }}
            />
            {form.errors.email && <FieldError>{form.errors.email}</FieldError>}
          </Field>
          <SignedInUsername />
          <PasswordField
            label={t("ownershipTransfer.password")}
            id="transfer-password"
            name="password"
            autoComplete="current-password"
            required
            error={form.errors.password}
            value={form.data.password}
            onChange={(e) => {
              form.setData("password", e.target.value);
              if (form.errors.password) form.clearErrors("password");
            }}
          />
          <Button type="submit" variant="secondary" size="auth" disabled={form.processing}>
            {form.processing && <Spinner />}
            {t("ownershipTransfer.submit")}
          </Button>
        </form>
      </SecurityPanel>
    </>
  );
}
