import { passwordProtected } from "@/features/settings/lib/password-confirmation";
import { useLayoutEffect, useRef, useState } from "react";
import { useCanLeave } from "@/features/settings/lib/pending-changes";
import { SettingsForm, SettingsSection } from "@/features/settings/components/settings-form";
import { Link, router, useForm } from "@inertiajs/react";
import {
  ShieldCheckIcon,
  TriangleAlertIcon,
  ContactRoundIcon,
  KeyRoundIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { FormRow } from "@/components/common/form-row";
import { SignedInUsername } from "@/components/common/signed-in-username";
import { PasswordField } from "@/components/common/password-input";
import { PageHeader } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Cat } from "@/components/layout/cats";

import { usePreferences } from "@/features/navigation/lib/shell-props";

interface User {
  id: number;
  name: string;
  email: string;
  email_verified_at: string | null;
  created_at: string;
}

export default function Show({
  user,
  minPasswordLength,
  twoFactorEnabled: twoFactor,
}: {
  user: User;
  minPasswordLength: number;
  twoFactorEnabled: boolean;
}) {
  const { t } = useTranslation("auth");
  const { t: ts } = useTranslation("settings");
  const { monthly_summary } = usePreferences();
  const profile = useForm({
    name: user.name,
    monthly_summary,
    current_password: "",
    email: user.email,
    password: "",
  });
  const [editingEmail, setEditingEmail] = useState(false);
  const [editingPassword, setEditingPassword] = useState(false);
  const credentials = useRef<HTMLDivElement>(null);
  useLayoutEffect(() => {
    if (editingPassword || editingEmail) credentials.current?.scrollIntoView({ block: "nearest" });
  }, [editingPassword, editingEmail]);
  const changingLogin = profile.data.email !== user.email || profile.data.password !== "";
  const closeLogin = () => {
    setEditingEmail(false);
    setEditingPassword(false);
  };
  const cancelEmail = () => {
    setEditingEmail(false);
    profile.reset("email");
    profile.clearErrors("email");
    if (!editingPassword) profile.resetAndClearErrors("current_password");
  };
  const cancelPassword = () => {
    setEditingPassword(false);
    profile.reset("password");
    profile.clearErrors("password");
    if (!editingEmail) profile.resetAndClearErrors("current_password");
  };
  const { t: tc } = useTranslation();
  const canLeave = useCanLeave();
  const form = {
    ...profile,
    isDirty:
      changingLogin ||
      profile.data.name !== user.name ||
      profile.data.monthly_summary !== monthly_summary,
    reset: () => {
      profile.reset();
      closeLogin();
    },
  };
  const save = (done: () => void) => {
    profile.transform((data) =>
      changingLogin ? data : { name: data.name, monthly_summary: data.monthly_summary },
    );
    profile.put(changingLogin ? "/settings/user/credentials" : "/settings/user/profile", {
      preserveScroll: true,
      onSuccess: (page) => {
        closeLogin();
        const saved = page.props.user as User;
        const clean = {
          ...profile.data,
          name: saved.name,
          email: saved.email,
          current_password: "",
          password: "",
        };
        profile.setData(clean);
        profile.setDefaults(clean);
        done();
      },
      onError: () => profile.reset("current_password"),
    });
  };
  return (
    <>
      <PageHeader title={t("user.title")} />
      <div className="settings-stack">
        <SettingsForm form={form} onSave={save}>
          <div className="flex items-center justify-between gap-3">
            <div className="flex min-w-0 flex-col items-start gap-2 wrap-anywhere">
              <h2 className="relative isolate max-w-full text-title font-extrabold tracking-tight">
                {user.name}
                <svg
                  aria-hidden="true"
                  viewBox="0 0 160 14"
                  preserveAspectRatio="none"
                  className="absolute -bottom-0.5 -left-1 -z-10 h-3 w-full max-w-52 text-marker-mint"
                >
                  <path fill="currentColor" d="M2 5Q45 -1 152 2L159 7Q114 6 6 14Z" />
                </svg>
              </h2>
              <Link
                href="/settings/user/two-factor"
                onBefore={() => canLeave(() => router.visit("/settings/user/two-factor"))}

                aria-label={twoFactor ? t("twoFactorSetup.chipOn") : t("twoFactorSetup.chipOff")}
              >
                <Badge variant={twoFactor ? "soft" : "destructive"}>
                  {twoFactor ? (
                    <ShieldCheckIcon data-icon="inline-start" />
                  ) : (
                    <TriangleAlertIcon data-icon="inline-start" />
                  )}
                  {twoFactor ? t("twoFactorSetup.chipOn") : t("twoFactorSetup.chipOff")}
                </Badge>
              </Link>
            </div>
            <img
              src={Cat.Writing}
              alt=""
              width="540"
              height="360"
              className="-my-3 w-24 shrink-0 sm:mr-5 sm:w-40"
            />
          </div>
          <SettingsSection
            id="user-personal"
            icon={ContactRoundIcon}
            title={t("user.personal.title")}
          >
            <FormRow label={t("user.personal.name")} htmlFor="fullName" required>
              <Input
                id="fullName"
                required
                autoComplete="name"
                className="max-w-sm"
                aria-invalid={!!profile.errors.name}
                value={profile.data.name}
                onChange={(e) => profile.setData("name", e.target.value)}
              />
              {profile.errors.name && (
                <FieldError className="w-full">{profile.errors.name}</FieldError>
              )}
            </FormRow>
            <FormRow
              label={ts("user.personal.monthly")}
              htmlFor="monthlySummary"
              hint={ts("user.personal.monthlyHint")}
            >
              <Switch
                id="monthlySummary"
                checked={profile.data.monthly_summary}
                onCheckedChange={(on) => profile.setData("monthly_summary", on)}
              />
            </FormRow>
          </SettingsSection>
          <SettingsSection id="user-security" icon={KeyRoundIcon} title={t("user.security.title")}>
            <FormRow label={t("user.email")} htmlFor={editingEmail ? "loginEmail" : undefined}>
              {editingEmail ? (
                <>
                  <Input
                    id="loginEmail"
                    type="email"
                    name="email"
                    required
                    autoFocus
                    autoComplete="username"
                    className="max-w-sm"
                    aria-invalid={!!profile.errors.email}
                    value={profile.data.email}
                    onChange={(e) => profile.setData("email", e.target.value)}
                  />
                  <Button variant="link-muted" size="sm" type="button" onClick={cancelEmail}>
                    {tc("actions.cancel")}
                  </Button>
                  {profile.errors.email && (
                    <FieldError className="w-full">{profile.errors.email}</FieldError>
                  )}
                </>
              ) : (
                <>
                  <span className="min-w-0 flex-1 text-sm wrap-anywhere sm:text-base">
                    {user.email}
                  </span>
                  <Button
                    variant="link-muted"
                    size="sm"
                    type="button"
                    onClick={() => setEditingEmail(true)}
                  >
                    {t("user.security.editEmail")}
                  </Button>
                </>
              )}
            </FormRow>
            {!editingPassword && (
              <FormRow label={t("login.password")}>
                <span className="flex-1 tracking-widest" aria-hidden="true">
                  ••••••••
                </span>
                <Button
                  variant="link-muted"
                  size="sm"
                  type="button"
                  onClick={() => setEditingPassword(true)}
                >
                  {t("user.security.editPassword")}
                </Button>
              </FormRow>
            )}
            {(editingEmail || editingPassword) && (
              <div ref={credentials} className="flex scroll-m-4 flex-col gap-3 pt-2">
                {!editingEmail && <SignedInUsername />}
                <div className="grid items-start gap-4 @lg/field-group:grid-cols-2">
                  <PasswordField
                    label={t("user.currentPassword")}
                    name="current_password"
                    id="currentPassword"
                    required={changingLogin}
                    autoFocus={!editingEmail}
                    autoComplete="current-password"
                    error={profile.errors.current_password}
                    value={profile.data.current_password}
                    onChange={(e) => {
                      profile.setData("current_password", e.target.value);
                      if (profile.errors.current_password) profile.clearErrors("current_password");
                    }}
                  />
                  {editingPassword ? (
                    <PasswordField
                      label={t("user.newPassword")}
                      id="newPassword"
                      name="password"
                      autoComplete="new-password"
                      autoFocus={editingEmail}
                      required={changingLogin}
                      minLength={minPasswordLength}
                      error={profile.errors.password}
                      value={profile.data.password}
                      onChange={(e) => {
                        profile.setData("password", e.target.value);
                        if (profile.errors.password) profile.clearErrors("password");
                      }}
                      extra={
                        <Button
                          variant="link-muted"
                          size="inline"
                          type="button"
                          onClick={cancelPassword}
                        >
                          {tc("actions.cancel")}
                        </Button>
                      }
                    />
                  ) : (
                    <p className="self-center text-sm text-muted-foreground">
                      {t("user.security.verify")}
                    </p>
                  )}
                </div>
                {editingPassword && (
                  <p className="text-sm text-muted-foreground">{t("user.security.sessions")}</p>
                )}
              </div>
            )}
          </SettingsSection>
        </SettingsForm>
        <DeleteLogin email={user.email} />
      </div>
    </>
  );
}

function DeleteLogin({ email }: { email: string }) {
  const { t } = useTranslation("auth");
  const [confirm, dialog] = useConfirm();
  return (
    <section
      className="flex flex-wrap items-center justify-between gap-4"
      aria-labelledby="user-delete"
    >
      {dialog}
      <div className="min-w-52 flex-1">
        <h2 id="user-delete" className="mb-1 text-lg">
          {t("user.delete.title")}
        </h2>
        <p className="max-w-xl text-sm text-muted-foreground">{t("user.delete.text")}</p>
      </div>
      <Button
        variant="destructive"
        onClick={() =>
          confirm({
            title: t("user.delete.confirmTitle", { email }),
            description: t("user.delete.confirmText"),
            confirm: t("user.delete.submit"),
            destructive: true,
            onConfirm: () =>
              router.delete("/settings/user", { ...passwordProtected, preserveScroll: true }),
          })
        }
      >
        {t("user.delete.submit")}
      </Button>
    </section>
  );
}
