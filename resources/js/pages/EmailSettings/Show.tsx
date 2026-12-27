import { passwordProtected } from "@/features/settings/lib/password-confirmation";
import { PencilIcon } from "@/components/icons";
import { EmailDocument, Mailer } from "@/types/emails";
import type { ReactNode } from "react";
import { Link, router } from "@inertiajs/react";
import { Trans, useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { TemplateWorkspace } from "@/features/email/components/template-workspace";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { useAccess } from "@/features/navigation/lib/shell-props";
import type { EmailSettings, EmailTemplateSummary } from "@/types/emails";
import { PdfAttachmentMode } from "@/types/emails";

interface Props {
  settings: EmailSettings;
  templates: EmailTemplateSummary[];
}

const TRANSPORT_MODES = [Mailer.Log, Mailer.Memory, Mailer.Array] as const;
type TransportMode = (typeof TRANSPORT_MODES)[number];
const isTransportMode = (m: string): m is TransportMode =>
  (TRANSPORT_MODES as readonly string[]).includes(m);

const disableSmtp = () =>
  new Promise<void>((resolve) =>
    router.delete("/settings/smtp", {
      ...passwordProtected,
      preserveScroll: true,
      onFinish: () => resolve(),
    }),
  );

function Row({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-1 py-2 text-sm">
      <dt className="text-muted-foreground">{label}</dt>
      <dd className="min-w-0 wrap-anywhere md:flex-1">{children}</dd>
    </div>
  );
}

export default function Show({ settings: data, templates }: Props) {
  const { t } = useTranslation("email");
  const access = useAccess();
  const [confirm, dialog] = useConfirm();
  const pdf = (mode: PdfAttachmentMode, doc: EmailDocument) =>
    mode === PdfAttachmentMode.Disabled
      ? t(`overview.link.${doc}`)
      : t(`overview.attached.${doc}`, { mode: t(`settings.pdfMode.${mode}`) });

  return (
    <>
      <TemplateWorkspace templates={templates}>
        <section aria-labelledby="email-sending" className="wrap-anywhere">
          <div className="mb-3 flex items-center justify-between gap-3">
            <h2 id="email-sending" className="text-title">
              {t("settings.sending")}
            </h2>
            <ButtonLink variant="outline" href="/settings/emails/edit">
              <PencilIcon />
              {t("overview.edit")}
            </ButtonLink>
          </div>
          <dl className="grid gap-x-6 md:grid-cols-2">
            <Row label={t("overview.sender")}>{data.sender}</Row>
            <Row label={t("overview.replyTo")}>{data.reply_to_address ?? "—"}</Row>
            {access.owner && data.ozg_re_address && (
              <Row label={t("settings.ozg")}>{data.ozg_re_address}</Row>
            )}
            <Row label={t("overview.invoicePdf")}>
              {pdf(data.invoice_pdf_attachments, EmailDocument.Invoice)}
            </Row>
            <Row label={t("overview.estimatePdf")}>
              {pdf(data.estimate_pdf_attachments, EmailDocument.Estimate)}
            </Row>
            <Row label={t("overview.window")}>
              {data.scheduled_emails_enabled
                ? `${data.send_emails_since.replace(/^0/, "")} – ${data.send_emails_until.replace(/^0/, "")}`
                : t("overview.notSet")}
            </Row>
          </dl>
          {data.manual_kinds.length > 0 && (
            <p className="mt-3 text-sm text-muted-foreground">
              {t("overview.manual", {
                kinds: data.manual_kinds.map((k) => t(`kind.${k}`)).join(", "),
              })}
            </p>
          )}
          <div aria-labelledby="email-transport" className="mt-7 text-sm">
            <h2 id="email-transport" className="sr-only">
              {t("overview.transport")}
            </h2>
            {!data.own_smtp && data.mailer !== Mailer.Smtp && (
              <Alert className="mb-3">
                <AlertDescription>
                  {t("settings.transportNotice", {
                    mode: isTransportMode(data.mailer)
                      ? t(`settings.transportMode.${data.mailer}`)
                      : data.mailer,
                  })}
                </AlertDescription>
              </Alert>
            )}
            {data.own_smtp ? (
              <div className="flex flex-wrap items-center gap-3">
                <p className="flex-1">{t("overview.ownSmtp", { host: data.smtp_host })}</p>
                {access.owner && (
                  <>
                    <ButtonLink variant="outline" href="/settings/smtp/edit">
                      {t("overview.edit")}
                    </ButtonLink>
                    <Button
                      variant="outline"
                      onClick={() =>
                        confirm({
                          title: t("smtp.disableTitle"),
                          description: t("smtp.disableText"),
                          confirm: t("smtp.disable"),
                          destructive: true,
                          onConfirm: disableSmtp,
                        })
                      }
                    >
                      {t("smtp.disable")}
                    </Button>
                  </>
                )}
              </div>
            ) : (
              <>
                <p className="font-bold">{t("overview.instance")}</p>
                {access.owner && (
                  <p className="text-sm">
                    <Trans
                      t={t}
                      i18nKey="overview.instanceAlternative"
                      components={{ smtp: <Link href="/settings/smtp/edit" /> }}
                    />
                  </p>
                )}
              </>
            )}
          </div>
        </section>
      </TemplateWorkspace>
      {dialog}
    </>
  );
}
