import { useShellProps } from "@/features/navigation/lib/shell-props";
import { SettingsForm } from "@/features/settings/components/settings-form";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { whenPasswordConfirmed } from "@/features/settings/lib/sudo";
import { PasswordInput } from "@/components/common/password-input";
import { PageHeader } from "@/components/layout/page";
import { FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { SudoGate } from "@/features/settings/components/sudo-gate";
import { bindFields } from "@/lib/fields";
import { date } from "@/lib/format";
import type { EetSettings } from "@/types/eet";

interface Props {
  settings: EetSettings;
}

interface EetValues {
  certificate_file: File | null;
  certificate_password: string;
  eic: string;
  unit_number: string;
  cash_register: string;
  invoice_default: boolean;
  playground: boolean;
}

const CERTIFICATE_TYPES = ".p12,.pfx";
const REGISTER_MAX_LENGTH = 20;

export default function Edit({ settings }: Props) {
  const { t } = useTranslation("eet");
  const { t: ts } = useTranslation("settings");
  const { account } = useShellProps();
  return (
    <>
      <PageHeader title={t("form.title")} />
      <SudoGate description={ts("sudo.eet", { company: account?.name })}>
        <EetForm key={JSON.stringify(settings)} settings={settings} />
      </SudoGate>
    </>
  );
}

function EetForm({ settings }: { settings: EetSettings }) {
  const { t } = useTranslation("eet");
  const form = useForm<EetValues>({
    certificate_file: null,
    certificate_password: "",
    eic: settings.eic,
    unit_number: settings.unit_number,
    cash_register: settings.cash_register,
    invoice_default: settings.invoice_default,
    playground: settings.playground,
  });
  const v = form.data;
  const { errors, error, text } = bindFields(form);

  return (
    <SettingsForm
      form={form}
      label={t("form.submit")}
      onSave={(done) => {
        form.transform((d) => {
          const { certificate_file, certificate_password, ...rest } = d;
          return certificate_file ? { ...rest, certificate_file, certificate_password } : rest;
        });
        whenPasswordConfirmed(() =>
          form.put("/settings/eet", { forceFormData: true, preserveScroll: true, onSuccess: done }),
        );
      }}
    >
      <FieldGroup className="mx-auto max-w-3xl gap-4">
        <p className="text-sm text-muted-foreground">{t("form.intro")}</p>
        <FormRow
          label={t("form.certificate")}
          htmlFor="certificate_file"
          required={!settings.configured}
          hint={
            settings.configured
              ? t("form.certificateKept", {
                  subject: `${settings.certificate_subject}, ${date(settings.certificate_expires_at)}`,
                })
              : t("form.certificateHint")
          }
        >
          <Input
            id="certificate_file"
            type="file"
            accept={CERTIFICATE_TYPES}
            required={!settings.configured}
            className="max-w-sm"
            aria-invalid={!!errors.certificate_file}
            onChange={(e) => form.setData("certificate_file", e.target.files?.[0] ?? null)}
          />
          {error("certificate_file")}
        </FormRow>
        <FormRow
          label={t("form.password")}
          htmlFor="certificate_password"
          required={!settings.configured || !!v.certificate_file}
          hint={t("form.passwordHint")}
        >
          <PasswordInput
            id="certificate_password"
            autoComplete="off"
            className="max-w-sm"
            aria-invalid={!!errors.certificate_password}
            value={v.certificate_password}
            onChange={(e) => form.setData("certificate_password", e.target.value)}
          />
          {error("certificate_password")}
        </FormRow>
        <FormRow label={t("form.eic")} htmlFor="eic" required hint={t("form.eicHint")}>
          <Input {...text("eic")} required className="max-w-48" />
          {error("eic")}
        </FormRow>
        <FormRow label={t("form.unit")} htmlFor="unit_number" required hint={t("form.unitHint")}>
          <Input {...text("unit_number")} required inputMode="numeric" className="max-w-48" />
          {error("unit_number")}
        </FormRow>
        <FormRow
          label={t("form.register")}
          htmlFor="cash_register"
          required
          hint={t("form.registerHint")}
        >
          <Input
            {...text("cash_register")}
            required
            maxLength={REGISTER_MAX_LENGTH}
            placeholder={t("form.registerPlaceholder")}
            className="max-w-48"
          />
          {error("cash_register")}
        </FormRow>
        <FormRow
          label={t("form.invoiceDefault")}
          htmlFor="invoice_default"
          hint={t("form.invoiceDefaultHint")}
        >
          <Switch
            id="invoice_default"
            checked={v.invoice_default}
            onCheckedChange={(c) => form.setData("invoice_default", c)}
          />
        </FormRow>
        {settings.playground_available && (
          <FormRow
            label={t("form.playground")}
            htmlFor="playground"
            hint={t("form.playgroundHint")}
          >
            <Switch
              id="playground"
              checked={v.playground}
              onCheckedChange={(c) => form.setData("playground", c)}
            />
          </FormRow>
        )}
      </FieldGroup>
    </SettingsForm>
  );
}
