import { useAccess } from "@/features/navigation/lib/shell-props";
import { FormMethod } from "@/types/shared";
import { MailIcon, PaperclipIcon, CalendarClockIcon } from "@/components/icons";
import { SettingsSection, SettingsForm } from "@/features/settings/components/settings-form";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { PageHeader } from "@/components/layout/page";
import { Input } from "@/components/ui/input";
import {
  AttachmentFields,
  EmailAutomationFields,
  SendingWindowFields,
} from "@/features/email/components/email-automation-fields";
import type { EmailSettingsValues } from "@/features/email/components/email-automation-fields";
import { bindFields } from "@/lib/fields";
import type {
  AutomationMode,
  EmailSettings,
  EmailTrigger,
  PdfAttachmentMode,
} from "@/types/emails";

interface Props {
  settings: EmailSettings;
  pdfAttachmentModes: PdfAttachmentMode[];
  automationModes: AutomationMode[];
  emailTriggers: EmailTrigger[];
  sendingTimes: string[];
  linksWork: boolean;
}

const valuesOf = (s: EmailSettings): EmailSettingsValues => ({
  sender_name: s.sender_name,
  reply_to: s.reply_to,
  invoice_pdf_attachments: s.invoice_pdf_attachments,
  estimate_pdf_attachments: s.estimate_pdf_attachments,
  scheduled_emails_enabled: s.scheduled_emails_enabled,
  send_emails_since: s.send_emails_since,
  send_emails_until: s.send_emails_until,
  due_date_reminders: s.due_date_reminders,
  due_date_reminder_days: s.due_date_reminder_days,
  overdue_reminders: s.overdue_reminders,
  overdue_reminder_days: s.overdue_reminder_days,
  repeated_reminders: s.repeated_reminders,
  invoice_from_proforma_email: s.invoice_from_proforma_email,
  thank_you_email: s.thank_you_email,
});

export default function Edit(props: Props) {
  const { t } = useTranslation("email");
  return (
    <>
      <PageHeader title={t("settings.title")} />
      <Editor key={JSON.stringify(props.settings)} {...props} />
    </>
  );
}

function Editor({
  settings,
  pdfAttachmentModes,
  linksWork,
  automationModes,
  emailTriggers,
  sendingTimes,
}: Props) {
  const { t } = useTranslation("email");
  const access = useAccess();
  const canConfigurePortal = access.owner && settings.ozg_re_enabled;
  const form = useForm<EmailSettingsValues>(FormMethod.Put, "/settings/emails", {
    ...valuesOf(settings),
    ...(canConfigurePortal ? { ozg_re_address: settings.ozg_re_address ?? null } : {}),
  });
  const v = form.data;
  const set = (patch: Partial<EmailSettingsValues>) => form.setData((p) => ({ ...p, ...patch }));
  const { errors, error, optional } = bindFields(form);
  const name = v.sender_name || settings.account_name;

  return (
    <SettingsForm
      form={form}
      onSave={(done) => {
        form.transform(({ ozg_re_address, ...fields }) =>
          canConfigurePortal && ozg_re_address !== (settings.ozg_re_address ?? null)
            ? { ...fields, ozg_re_address }
            : fields,
        );
        form.submit({ preserveScroll: true, onSuccess: done });
      }}
    >
      <SettingsSection title={t("settings.sending")} icon={MailIcon}>
        <FormRow
          label={t("settings.senderName")}
          htmlFor="senderName"
          hint={t("settings.senderPreview", {
            sender: name ? `${name} <${settings.sender_address}>` : settings.sender_address,
          })}
        >
          <Input
            {...optional("sender_name")}
            id="senderName"
            className="max-w-sm"
            placeholder={t("settings.senderPlaceholder")}
          />
          {error("sender_name")}
        </FormRow>
        <FormRow label={t("settings.replyTo")} htmlFor="replyTo" hint={t("settings.replyToHint")}>
          <Input
            {...optional("reply_to")}
            id="replyTo"
            onBlur={() => form.validate("reply_to")}
            type="email"
            className="max-w-sm"
            placeholder={settings.account_email ?? ""}
          />
          {error("reply_to")}
        </FormRow>
        {canConfigurePortal && (
          <FormRow label={t("settings.ozg")} htmlFor="ozgRe" hint={t("settings.ozgHint")}>
            <Input
              {...optional("ozg_re_address")}
              id="ozgRe"
              type="email"
              autoComplete="off"
              className="max-w-sm"
            />
            {error("ozg_re_address")}
          </FormRow>
        )}
        <SendingWindowFields v={v} set={set} errors={errors} sendingTimes={sendingTimes} />
      </SettingsSection>
      <SettingsSection title={t("settings.attachments")} icon={PaperclipIcon}>
        <AttachmentFields
          v={v}
          set={set}
          errors={errors}
          modes={pdfAttachmentModes}
          linksWork={linksWork}
        />
      </SettingsSection>
      <SettingsSection title={t("automation.title")} icon={CalendarClockIcon}>
        <EmailAutomationFields
          v={v}
          set={set}
          errors={errors}
          modes={automationModes}
          triggers={emailTriggers}
        />
      </SettingsSection>
    </SettingsForm>
  );
}
