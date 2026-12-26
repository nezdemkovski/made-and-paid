import type { FlashData } from "@/types/flash";
import type { ReactNode } from "react";
import { useEffect, useState } from "react";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { DocumentDialogShell } from "@/components/common/document-dialog-shell";
import { FormRow } from "@/components/common/form-row";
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

export function DocumentEmailDialog({ kind, ...props }: DialogProps & { kind?: EmailKind }) {
  const [current, setCurrent] = useState(kind);
  return (
    <DocumentDialogShell onClose={props.onClose}>
      <EmailLoader
        key={current ?? ""}
        kind={current}
        onNormalEmail={() => setCurrent(undefined)}
        {...props}
      />
    </DocumentDialogShell>
  );
}

function EmailLoader({
  kind,
  ...props
}: DialogProps & { kind?: EmailKind; onNormalEmail: () => void }) {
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
  document: d,
  canMarkAsSent,
  linkMissing,
  note,
  draft,
  onNormalEmail,
  onClose,
}: DialogProps & { draft: EmailDraft; onNormalEmail: () => void }) {
  const { t } = useTranslation("email");
  const { t: tc } = useTranslation();
  const form = useForm<EmailDraft>(draft);
  const marking = useForm({});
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
  };

  return (
    <form
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        form.transform(() => ({ ...v, cc: v.cc || null }));
        form.post(`${path}/emails`, {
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
        <EmailFields
          v={v}
          set={set}
          errors={form.errors}
          linkMissing={linkMissing}
          linkRequired={linkRequired}
          documentType={d.document_type}
        />
        {note}
      </FieldGroup>
      <DialogFooter className="mt-2">
        <Button type="button" variant="ghost" onClick={onClose}>
          {tc("actions.cancel")}
        </Button>
        {canMarkAsSent && MARKABLE.includes(v.kind) && (
          <Button
            type="button"
            variant="outline"
            disabled={marking.processing}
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
        <Button type="submit" variant="secondary" disabled={form.processing || v.federal_recipient}>
          {form.processing && <Spinner data-icon="inline-start" />}
          {t(`send.submit.${v.kind}`)}
        </Button>
      </DialogFooter>
    </form>
  );
}
