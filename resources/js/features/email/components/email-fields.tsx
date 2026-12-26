import { InvoiceAttachmentErrors } from "@/features/invoices/components/e-invoice-refusal";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Checkbox } from "@/components/ui/checkbox";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { InvoiceAttachmentSelect } from "./invoice-attachment-select";
import { ExportFormat } from "@/types/exports";
import { EmailKind, ElectronicEmailFormats, type EmailDraft } from "@/types/emails";
import { useAccess } from "@/features/navigation/lib/shell-props";

export function EmailFields({
  v,
  set,
  errors = {},
  linkMissing,
}: {
  v: EmailDraft;
  set: (patch: Partial<EmailDraft>) => void;
  errors?: Partial<Record<keyof EmailDraft, string>>;
  linkMissing?: string;
}) {
  const { t } = useTranslation("email");
  const { invoiceFormats } = useAccess();
  const chooseFormat =
    ElectronicEmailFormats.some((format) => invoiceFormats.includes(format)) &&
    v.kind !== EmailKind.Estimate &&
    v.kind !== EmailKind.Proforma;
  const hasLink = v.body.includes("#link#");
  const pdfInstead = !v.links_work && `${v.subject}\n${v.body}`.includes("#link#");
  const fieldError = (key: keyof EmailDraft) =>
    errors[key] && <FieldError className="w-full">{errors[key]}</FieldError>;
  return (
    <>
      <FormRow label={t("send.subject")} htmlFor="subject" required>
        <Input
          id="subject"
          aria-invalid={!!errors.subject}
          value={v.subject}
          onChange={(e) => set({ subject: e.target.value })}
        />
        {fieldError("subject")}
      </FormRow>
      <FormRow label={t("send.to")} htmlFor="to" required>
        <Input
          id="to"
          aria-invalid={!!errors.to}
          value={v.to}
          onChange={(e) => set({ to: e.target.value })}
        />
        {fieldError("to")}
      </FormRow>
      <FormRow label={t("send.cc")} htmlFor="cc" hint={t("send.ccHint")}>
        <Input
          id="cc"
          aria-invalid={!!errors.cc}
          value={v.cc}
          onChange={(e) => set({ cc: e.target.value })}
        />
        {fieldError("cc")}
      </FormRow>
      <FormRow label={t("send.body")} htmlFor="body" required>
        <Textarea
          id="body"
          rows={10}
          aria-invalid={!!errors.body}
          value={v.body}
          onChange={(e) => set({ body: e.target.value })}
        />
        {fieldError("body")}
      </FormRow>
      {((pdfInstead && !chooseFormat) || (!hasLink && v.links_work && !v.attachment_format)) && (
        <FormRow label="">
          <Alert>
            <AlertDescription>
              {pdfInstead ? t("send.pdfInstead") : (linkMissing ?? t("send.linkMissing"))}
            </AlertDescription>
          </Alert>
        </FormRow>
      )}
      {chooseFormat ? (
        <InvoiceAttachmentSelect
          required={pdfInstead}
          value={v.attachment_format || (v.attach_pdf || pdfInstead ? ExportFormat.Pdf : null)}
          onChange={(format) =>
            set({ attachment_format: format || undefined, attach_pdf: !!format })
          }
          error={
            errors.attachment_format && <InvoiceAttachmentErrors codes={errors.attachment_format} />
          }
        />
      ) : (
        <FormRow label={t("send.attachPdf")} htmlFor="attachPdf">
          <Checkbox
            id="attachPdf"
            checked={pdfInstead || v.attach_pdf}
            disabled={pdfInstead}
            onCheckedChange={(c) => set({ attach_pdf: !!c, attachment_format: undefined })}
          />
        </FormRow>
      )}
    </>
  );
}
