import { SettingsGroup } from "@/types/settings";
import { useState, type ReactNode } from "react";
import { useForm } from "@inertiajs/react";
import { useWorkspacePage } from "@/lib/workspace";
import { LockKeyholeOpenIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { PasswordField } from "@/components/common/password-input";
import { SignedInUsername } from "@/components/common/signed-in-username";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { SecurityPanel } from "@/features/auth/components/security-panel";
import { SettingsArt } from "@/features/settings/components/settings-art";
import {
  SettingsControlsContext,
  useSettingsControls,
} from "@/features/settings/lib/pending-changes";
import { usePasswordConfirmed } from "@/features/settings/lib/sudo";

export function SudoGate({
  children,
  description,
  keepEditor = false,
}: {
  children: ReactNode;
  description: string;
  keepEditor?: boolean;
}) {
  const confirmed = usePasswordConfirmed();
  const [opened, setOpened] = useState(confirmed);
  if (confirmed && !opened) setOpened(true);
  const visible = confirmed || (keepEditor && opened);
  const controls = useSettingsControls();
  const { url } = useWorkspacePage();
  return (
    <>
      <SettingsControlsContext value={visible ? controls : null}>
        <div className={visible ? "contents" : "hidden"}>{children}</div>
      </SettingsControlsContext>
      {!visible && <PasswordCheck description={description} destination={url} />}
    </>
  );
}

export function PasswordCheck({
  description,
  destination,
  replace = false,
}: {
  description: string;
  destination?: string;
  replace?: boolean;
}) {
  const { t } = useTranslation("settings");
  return (
    <SecurityPanel title={t("sudo.title")} description={description}>
      <VerificationForm destination={destination} replace={replace} />
    </SecurityPanel>
  );
}

export function PasswordDecision({ action, onCancel }: { action: string; onCancel: () => void }) {
  const { t } = useTranslation("settings");
  const {
    url,
    props: { auth },
  } = useWorkspacePage();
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
          <p className="text-sm text-muted-foreground">
            <strong>{action}</strong> · {auth.user?.email}
          </p>
        </div>
      </div>
      <VerificationForm destination={url} onCancel={onCancel} />
      <p className="mt-2 text-sm text-muted-foreground">{t("sudo.action")}</p>
    </section>
  );
}

export function VerificationForm({
  destination,
  replace,
  onCancel,
}: {
  destination?: string;
  replace?: boolean;
  onCancel?: () => void;
}) {
  const { t } = useTranslation("settings");
  const { t: tc } = useTranslation();
  const form = useForm({ password: "", return: destination ?? "" });
  const cancel = onCancel && (
    <Button type="button" variant="ghost" disabled={form.processing} onClick={onCancel}>
      {tc("actions.cancel")}
    </Button>
  );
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
        form.post("/settings/user/confirm-password", {
          preserveScroll: true,
          preserveState: true,
          only: onCancel ? ["auth", "errors"] : undefined,
          replace,
          onError: () => {
            form.reset("password");
            field?.focus();
          },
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
        {cancel}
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
