import { useState } from "react";
import { useForm, useHttp } from "@inertiajs/react";
import { LockKeyholeOpenIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { PasswordField } from "@/components/common/password-input";
import { SignedInUsername } from "@/components/common/signed-in-username";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { SettingsArt } from "@/features/settings/components/settings-art";
import { useWorkspacePage } from "@/lib/workspace";
import { SettingsGroup } from "@/types/settings";

const path = "/settings/user/confirm-password";

export function StandalonePasswordForm() {
  const form = useForm({ password: "" });
  return (
    <PasswordForm form={form} submit={(onError) => form.post(path, { replace: true, onError })} />
  );
}

export function PasswordDecision({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation("settings");
  const { t: tc } = useTranslation();
  const {
    props: { auth },
  } = useWorkspacePage();
  const form = useHttp({ password: "" });
  const [failed, setFailed] = useState(false);
  return (
    <section
      aria-labelledby="password-step"
      className="max-h-decision @container flex-none overflow-y-auto border-t border-control bg-card px-4 py-4 sm:px-7"
    >
      <div className="mb-4 flex items-center gap-3">
        <SettingsArt group={SettingsGroup.Security} />
        <div className="min-w-0 wrap-anywhere">
          <h2 id="password-step" className="text-xl font-bold">
            {t("sudo.title")}
          </h2>
          <p className="text-sm text-muted-foreground">{auth.user?.email}</p>
        </div>
      </div>
      <PasswordForm
        form={form}
        onCancel={onClose}
        submit={(onError) => {
          setFailed(false);
          void form.post(path, { onSuccess: onClose, onError }).catch(() => {
            form.reset("password");
            setFailed(true);
          });
        }}
      />
      {failed && (
        <p role="alert" className="mt-2 text-sm text-destructive">
          {tc("errors.generic")}
        </p>
      )}
      <p className="mt-2 text-sm text-muted-foreground">{t("sudo.action")}</p>
    </section>
  );
}

function PasswordForm({
  form,
  submit,
  onCancel,
}: {
  form: Pick<
    ReturnType<typeof useForm<{ password: string }>>,
    "data" | "errors" | "processing" | "reset" | "setData" | "clearErrors"
  >;
  submit: (onError: () => void) => void;
  onCancel?: () => void;
}) {
  const { t } = useTranslation("settings");
  const { t: tc } = useTranslation();
  return (
    <form
      className={
        onCancel
          ? "grid items-start gap-3 @lg:grid-cols-[minmax(0,1fr)_auto]"
          : "flex flex-col gap-6"
      }
      onSubmit={(event) => {
        event.preventDefault();
        if (form.processing) return;
        const field = event.currentTarget.querySelector<HTMLInputElement>("[data-password]");
        submit(() => {
          form.reset("password");
          field?.focus();
        });
      }}
    >
      <SignedInUsername />
      <PasswordField
        id="sudo-password"
        name="password"
        autoComplete="current-password"
        autoFocus
        required
        label={t("sudo.password")}
        error={form.errors.password}
        value={form.data.password}
        onChange={(e) => {
          form.setData("password", e.target.value);
          if (form.errors.password) form.clearErrors("password");
        }}
      />
      <div className={onCancel ? "flex items-center justify-end gap-3 @lg:mt-6.5" : undefined}>
        {onCancel && (
          <Button type="button" variant="ghost" disabled={form.processing} onClick={onCancel}>
            {tc("actions.cancel")}
          </Button>
        )}
        <Button
          type="submit"
          variant="secondary"
          size={onCancel ? "xl" : "auth"}
          disabled={form.processing}
        >
          {form.processing ? <Spinner /> : <LockKeyholeOpenIcon />}
          {t("sudo.submit")}
        </Button>
      </div>
    </form>
  );
}
