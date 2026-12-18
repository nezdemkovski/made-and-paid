import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { AlarmClockIcon, FileTextIcon, HeartIcon, SendIcon } from "@/components/icons";
import { PageHeader } from "@/components/layout/page";
import { SettingsSplit } from "@/features/settings/components/settings-split";
import { EmailKind, type EmailTemplateSummary } from "@/types/emails";

const kinds = [
  EmailKind.Invoice,
  EmailKind.Proforma,
  EmailKind.Estimate,
  EmailKind.TaxDocument,
  EmailKind.DueDateReminder,
  EmailKind.Reminder,
  EmailKind.InvoiceFromProforma,
  EmailKind.ThankYou,
];

function templateIcon(kind: EmailKind) {
  if (kind === EmailKind.ThankYou) return HeartIcon;
  if (kind === EmailKind.Reminder || kind === EmailKind.DueDateReminder) return AlarmClockIcon;
  return FileTextIcon;
}

export function TemplateWorkspace({
  kind,
  templates,
  children,
}: {
  kind?: EmailKind;
  templates: EmailTemplateSummary[];
  children: ReactNode;
}) {
  const { t } = useTranslation("email");
  const { t: ts } = useTranslation("settings");
  const entries = kinds.map((id) => {
    const languages = templates.find((item) => item.kind === id)?.custom_languages;
    const Icon = templateIcon(id);
    return {
      id,
      title: t(`kind.${id}`),
      href: `/settings/email-templates/${id}/edit`,
      detail: languages?.length
        ? t("overview.versions") + " · " + languages.join(", ").toUpperCase()
        : undefined,
      icon: <Icon className="size-4.5 shrink-0" />,
    };
  });
  return (
    <>
      <PageHeader title={ts("menu.emails.title")} />
      <SettingsSplit
        label={t("overview.messages")}
        selected={kind ?? "overview"}
        items={[
          {
            id: "overview",
            title: t("settings.sending"),
            href: "/settings/emails",
            icon: <SendIcon className="size-4.5 shrink-0" />,
          },
          ...entries,
        ]}
      >
        {children}
      </SettingsSplit>
    </>
  );
}
