import { SudoGate } from "@/features/settings/components/sudo-gate";
import { useProtectedSettings } from "@/features/settings/lib/sudo";
import { ServerIcon, MailIcon, KeyRoundIcon } from "@/components/icons";
import { SettingsSection, SettingsForm } from "@/features/settings/components/settings-form";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { PasswordInput } from "@/components/common/password-input";
import { PageHeader } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Spinner } from "@/components/ui/spinner";
import { Switch } from "@/components/ui/switch";
import { useReload } from "@/lib/lookups";
import { bindFields } from "@/lib/fields";
import type { SmtpSettings, SmtpPreset } from "@/types/emails";

interface Props {
  settings?: SmtpSettings;
  smtpPreset?: SmtpPreset;
}

interface SmtpValues {
  smtp_host: string;
  smtp_port: number;
  smtp_secure: boolean;
  smtp_domain: string | null;
  smtp_from: string;
  smtp_user: string | null;
  smtp_password: string;
  sender_name: string | null;
}

const startValues = (s: SmtpSettings): SmtpValues => ({
  smtp_host: s.smtp_host ?? "",
  smtp_port: s.smtp_port ?? 465,
  smtp_secure: s.smtp_host ? s.smtp_secure : true,
  smtp_domain: s.smtp_domain,
  smtp_from: s.smtp_from ?? s.account_email ?? "",
  smtp_user: s.smtp_user,
  smtp_password: "",
  sender_name: s.sender_name,
});

export default function Edit({ settings }: Props) {
  const { t: ts } = useTranslation("settings");
  const { t } = useTranslation("email");
  return (
    <>
      <PageHeader title={t("smtp.title")} />
      <SudoGate keepEditor description={ts("sudo.smtp")}>
        {settings && <SmtpForm key={JSON.stringify(settings)} initial={settings} />}
      </SudoGate>
    </>
  );
}

function SmtpForm({ initial }: { initial: SmtpSettings }) {
  const { t } = useTranslation("email");
  const { save } = useProtectedSettings();
  const form = useForm<SmtpValues>(startValues(initial));
  const { reloading: prefilling, reload } = useReload();
  const v = form.data;
  const set = (patch: Partial<SmtpValues>) => form.setData((p) => ({ ...p, ...patch }));
  const { errors, error, text } = bindFields(form);
  const prefill = () =>
    reload(
      "smtpPreset",
      { email: v.smtp_from },
      {
        onSuccess: (page) => {
          const preset = page.props.smtpPreset as SmtpPreset | undefined;
          if (!preset) return;
          form.setData((p) => ({
            ...p,
            smtp_host: preset.smtp_host ?? p.smtp_host,
            smtp_port: preset.smtp_port ?? p.smtp_port,
            smtp_secure: preset.smtp_secure,
            smtp_user: preset.smtp_user ?? p.smtp_user,
          }));
        },
      },
    );
  const name = v.sender_name || initial.account_name;

  return (
    <SettingsForm
      form={form}
      label={t("smtp.submit")}
      onSave={(done) => {
        form.transform((d) => ({ ...d, smtp_password: d.smtp_password || null }));
        save(t("smtp.submit"), () =>
          form.put("/settings/smtp", { preserveScroll: true, onSuccess: done }),
        );
      }}
    >
      <SettingsSection title={t("connection")} icon={ServerIcon}>
        <p className="text-sm text-muted-foreground">{t("smtp.intro")}</p>
        <FormRow label={t("smtp.from")} htmlFor="smtp_from" required>
          <Input
            id="smtp_from"
            type="email"
            required
            className="max-w-sm"
            aria-invalid={!!errors.smtp_from}
            value={v.smtp_from}
            onChange={(e) => set({ smtp_from: e.target.value })}
          />
          <Button type="button" variant="outline" disabled={prefilling} onClick={prefill}>
            {prefilling && <Spinner data-icon="inline-start" />}
            {t("smtp.prefill")}
          </Button>
          {error("smtp_from")}
        </FormRow>
        <FormRow label={t("smtp.host")} htmlFor="smtp_host" required>
          <Input
            {...text("smtp_host")}
            required
            className="max-w-sm"
            placeholder="smtp.example.com"
          />
          {error("smtp_host")}
        </FormRow>
        <FormRow label={t("smtp.port")} htmlFor="smtp_port" required>
          <Input
            id="smtp_port"
            type="number"
            required
            min={1}
            max={65535}
            className="w-28"
            aria-invalid={!!errors.smtp_port}
            value={v.smtp_port}
            onChange={(e) => set({ smtp_port: Number(e.target.value) || 0 })}
          />
          {error("smtp_port")}
        </FormRow>
        <FormRow label={t("smtp.secure")} htmlFor="smtp_secure" hint={t("smtp.secureHint")}>
          <Switch
            id="smtp_secure"
            checked={v.smtp_secure}
            onCheckedChange={(smtp_secure) => set({ smtp_secure })}
          />
        </FormRow>
        <FormRow label={t("smtp.domain")} htmlFor="smtp_domain" hint={t("smtp.domainHint")}>
          <Input {...text("smtp_domain")} className="max-w-sm" />
          {error("smtp_domain")}
        </FormRow>
      </SettingsSection>
      <SettingsSection title={t("smtp.login")} icon={KeyRoundIcon}>
        <FormRow label={t("smtp.user")} htmlFor="smtp_user" hint={t("smtp.userHint")}>
          <Input {...text("smtp_user")} autoComplete="off" className="max-w-sm" />
          {error("smtp_user")}
        </FormRow>
        <FormRow
          label={t("smtp.password")}
          htmlFor="smtp_password"
          hint={initial.smtp_password_set ? t("smtp.passwordSet") : t("smtp.passwordHint")}
        >
          <PasswordInput
            id="smtp_password"
            autoComplete="new-password"
            className="max-w-sm"
            aria-invalid={!!errors.smtp_password}
            value={v.smtp_password}
            onChange={(e) => set({ smtp_password: e.target.value })}
          />
          {error("smtp_password")}
        </FormRow>
      </SettingsSection>
      <SettingsSection title={t("smtp.senderTitle")} icon={MailIcon}>
        <FormRow
          label={t("smtp.senderName")}
          htmlFor="sender_name"
          hint={t("settings.senderPreview", {
            sender: name ? `${name} <${v.smtp_from}>` : v.smtp_from,
          })}
        >
          <Input
            {...text("sender_name")}
            className="max-w-sm"
            placeholder={t("settings.senderPlaceholder")}
          />
          {error("sender_name")}
        </FormRow>
      </SettingsSection>
    </SettingsForm>
  );
}
