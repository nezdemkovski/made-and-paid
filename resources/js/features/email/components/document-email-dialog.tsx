import type { FlashData } from "@/types/flash";
import type { ReactNode } from "react";
import { useEffect, useState } from "react";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { DocumentDialogShell } from "@/components/common/document-dialog-shell";
import { FormRow } from "@/components/common/form-row";
import { InvoiceAttachmentErrors } from "@/features/invoices/components/e-invoice-refusal";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { ButtonLink } from "@/components/common/button-link";
import { EmailFields } from "@/features/email/components/email-fields";
import { lookupError, lookupValue, problemMessage, reloadLookup } from "@/lib/lookups";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FieldGroup, FieldSeparator } from "@/components/ui/field";
import { Spinner } from "@/components/ui/spinner";
import { money } from "@/lib/format";
import type { DocumentType } from "@/types/invoices";
import type { EstimateDocumentType } from "@/types/estimates";
import type { EmailDraft } from "@/types/emails";
import { EmailKind } from "@/types/emails";
import type { Lookup } from "@/types/shared";

export interface EmailedDocument {
  document_type: DocumentType | EstimateDocumentType;
  number: string | null;
  client_name: string;
  total: string;
  currency: string;
}

interface DialogProps {
  path: string;
  document: EmailedDocument;
  canMarkAsSent: boolean;
  linkMissing?: string;
  note?: ReactNode;
  onClose: () => void;
}

const REMINDERS: EmailKind[] = [EmailKind.DueDateReminder, EmailKind.Reminder];
const MARKABLE: EmailKind[] = [EmailKind.Invoice, EmailKind.Proforma, EmailKind.Estimate];

interface LoadedDialogProps extends DialogProps {
  onNormalEmail: () => void;
  onPortalPending: (pending: boolean) => void;
}

export function DocumentEmailDialog({ kind, ...props }: DialogProps & { kind?: EmailKind }) {
  const [current, setCurrent] = useState(kind);
  const [portalPending, setPortalPending] = useState(false);
  return (
    <DocumentDialogShell onClose={props.onClose} dismissible={!portalPending}>
      <EmailLoader
        key={current ?? ""}
        onPortalPending={setPortalPending}
        kind={current}
        onNormalEmail={() => setCurrent(undefined)}
        {...props}
      />
    </DocumentDialogShell>
  );
}

function EmailLoader({ kind, ...props }: LoadedDialogProps & { kind?: EmailKind }) {
  const [loaded, setLoaded] = useState<Lookup<EmailDraft>>();
  useEffect(() => {
    reloadLookup("emailDraft", { email_kind: kind ?? "" }, ({ emailDraft }) => {
      setLoaded(emailDraft as Lookup<EmailDraft>);
    });
  }, [kind]);

  const problem = lookupError(loaded);
  if (problem) {
    return (
      <Alert variant="destructive">
        <AlertDescription>{problemMessage(problem)}</AlertDescription>
      </Alert>
    );
  }
  const draft = lookupValue(loaded);
  if (!draft) {
    return (
      <div className="flex justify-center py-16">
        <Spinner />
      </div>
    );
  }
  return <EmailForm key={draft.kind} draft={draft} {...props} />;
}

function EmailForm({
  path,
  document,
  canMarkAsSent,
  linkMissing,
  note,
  draft,
  onNormalEmail,
  onPortalPending,
  onClose,
}: LoadedDialogProps & { draft: EmailDraft }) {
  const { t } = useTranslation("email");
  const { t: tc } = useTranslation();
  const form = useForm<EmailDraft>(draft);
  const marking = useForm({});
  const [submissionError, setSubmissionError] = useState<FlashData["error"]>();
  const { owner } = useAccess();
  const federal = draft.federal_recipient;
  const routed = federal && draft.kind === EmailKind.Invoice && draft.ozg_re_route;
  const portal = routed && draft.ozg_re_configured ? draft.ozg_re_invoice : undefined;
  const d = portal ?? document;
  const data = form.data;
  const linkRequired = !data.links_work && `${data.subject}\n${data.body}`.includes("#link#");
  const linkFormat = draft.link_attachment_format ?? draft.attachment_format;
  const v =
    linkRequired && !data.attachment_format && linkFormat
      ? { ...data, attachment_format: linkFormat }
      : data;
  const set = (patch: Partial<EmailDraft>) => form.setData((p) => ({ ...p, ...patch }));
  const closeUnlessRefused = (flash: FlashData) => {
    if (!flash.error) onClose();
    else if (
      ["OZG_RE_UNCONFIRMED", "OZG_RE_PENDING", "OZG_RE_DUPLICATE"].includes(flash.error.code)
    ) {
      setSubmissionError(flash.error);
    }
  };

  if (draft.ozg_re_pending || submissionError) {
    return (
      <>
        <DialogHeader>
          <DialogTitle className="mr-8">
            {t("send.title.invoice", { number: d.number })}
          </DialogTitle>
        </DialogHeader>
        <Alert>
          <AlertDescription>
            {submissionError ? problemMessage(submissionError) : tc("errors.OZG_RE_PENDING")}
          </AlertDescription>
        </Alert>
        <DialogFooter>
          <Button type="button" variant="ghost" onClick={onClose}>
            {tc("actions.cancel")}
          </Button>
          <ButtonLink href="/scheduled-emails">{t("scheduled.title")}</ButtonLink>
        </DialogFooter>
      </>
    );
  }

  return (
    <form
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        if (form.processing || marking.processing || (federal && !portal)) return;
        form.transform(() =>
          portal ? { ozg_re_confirmation: draft.ozg_re_confirmation } : { ...v, cc: v.cc || null },
        );
        form.post(portal ? `${path}/ozg-re` : `${path}/emails`, {
          onStart: () => portal && onPortalPending(true),
          onFinish: () => portal && onPortalPending(false),
          preserveScroll: true,
          onSuccess: (page) => closeUnlessRefused(page.flash),
        });
      }}
    >
      <DialogHeader>
        <DialogTitle className="mr-8">
          {t(`send.title.${v.kind}`, { number: d.number })}
        </DialogTitle>
      </DialogHeader>
      <FieldGroup className="gap-4">
        <FormRow label={t("send.client")}>
          <span>{d.client_name}</span>
        </FormRow>
        <FormRow label={t("send.price")}>
          <span>{money(d.total, d.currency)}</span>
        </FormRow>
        {REMINDERS.includes(v.kind) && (
          <FormRow label="">
            <Button type="button" variant="link" size="inline" onClick={onNormalEmail}>
              {t("send.normalEmail")}
            </Button>
          </FormRow>
        )}
        <FieldSeparator />
        {federal ? (
          <>
            {portal ? (
              <>
                <FormRow label="Leitweg-ID">
                  <span className="wrap-anywhere">{portal.reference}</span>
                </FormRow>
                <FormRow label={t("send.invoiceAttachment")}>
                  <span>XRechnung (XML)</span>
                </FormRow>
                <p className="text-sm">{t("send.ozgConfirm")}</p>
              </>
            ) : (
              <Alert>
                <AlertDescription>
                  {routed ? t("send.ozgSetup") : t("send.portal")}
                </AlertDescription>
              </Alert>
            )}
            {form.errors.attachment_format && (
              <Alert variant="destructive">
                <AlertDescription>
                  <InvoiceAttachmentErrors codes={form.errors.attachment_format} />
                </AlertDescription>
              </Alert>
            )}
          </>
        ) : (
          <>
            <EmailFields
              v={v}
              set={set}
              errors={form.errors}
              linkMissing={linkMissing}
              linkRequired={linkRequired}
              documentType={document.document_type}
            />
            {note}
          </>
        )}
      </FieldGroup>
      <DialogFooter className="mt-2">
        <Button
          type="button"
          variant="ghost"
          disabled={!!portal && form.processing}
          onClick={onClose}
        >
          {tc("actions.cancel")}
        </Button>
        {canMarkAsSent && MARKABLE.includes(v.kind) && (
          <Button
            type="button"
            variant="outline"
            disabled={marking.processing || form.processing}
            onClick={() =>
              marking.post(`${path}/sent`, {
                preserveScroll: true,
                onSuccess: (page) => closeUnlessRefused(page.flash),
              })
            }
          >
            {t("send.markOnly")}
          </Button>
        )}
        {routed && !portal && owner && draft.ozg_re_enabled && (
          <ButtonLink href="/settings/emails/edit">{t("settings.title")}</ButtonLink>
        )}
        {(!federal || portal) && (
          <Button
            type="submit"
            variant="secondary"
            disabled={form.processing || marking.processing}
          >
            {form.processing && <Spinner data-icon="inline-start" />}
            {portal ? t("send.ozgSend") : t(`send.submit.${v.kind}`)}
          </Button>
        )}
      </DialogFooter>
    </form>
  );
}
