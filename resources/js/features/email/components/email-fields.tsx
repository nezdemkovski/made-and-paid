import { InvoiceAttachmentErrors } from "@/features/invoices/components/e-invoice-refusal";
import { useTranslation } from "react-i18next";

import { FormRow } from "@/components/common/form-row";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Checkbox } from "@/components/ui/checkbox";
import { FieldError } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
import { Textarea } from "@/components/ui/textarea";
import { InvoiceAttachmentSelect } from "./invoice-attachment-select";
import { DocumentType } from "@/types/invoices";
import type { EstimateDocumentType } from "@/types/estimates";
import { ExportFormat } from "@/types/exports";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { PDFBasis, EmailKind, ElectronicEmailFormats, type EmailDraft } from "@/types/emails";
import { useAccess } from "@/features/navigation/lib/shell-props";

export function EmailFields({
  v,
  set,
  errors = {},
  linkMissing,
  linkRequired,
  documentType,
}: {
  v: EmailDraft;
  set: (patch: Partial<EmailDraft>) => void;
  errors?: Partial<Record<keyof EmailDraft, string>>;
  linkMissing?: string;
  linkRequired: boolean;
  documentType: DocumentType | EstimateDocumentType;
}) {
  const { t } = useTranslation("email");
  const { invoiceFormats } = useAccess();
  const chooseFormat =
    ElectronicEmailFormats.some((format) => invoiceFormats.includes(format)) &&
    v.kind !== EmailKind.Estimate &&
    documentType !== DocumentType.Proforma &&
    v.kind !== EmailKind.Proforma;
  const hasLink = v.body.includes("#link#");
  const selected = v.attachment_format || (v.attach_pdf || linkRequired ? ExportFormat.Pdf : null);
  const savedConsent =
    v.consent_address &&
    !v.cc.trim() &&
    v.to.trim().toLowerCase() === v.consent_address.toLowerCase();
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
          onChange={(e) => set({ to: e.target.value, pdf_consent: false })}
        />
        {fieldError("to")}
      </FormRow>
      <FormRow label={t("send.cc")} htmlFor="cc" hint={t("send.ccHint")}>
        <Input
          id="cc"
          aria-invalid={!!errors.cc}
          value={v.cc}
          onChange={(e) => set({ cc: e.target.value, pdf_consent: false })}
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
      {((linkRequired && !chooseFormat) || (!hasLink && v.links_work && !v.attachment_format)) && (
        <FormRow label="">
          <Alert>
            <AlertDescription>
              {linkRequired ? t("send.pdfInstead") : (linkMissing ?? t("send.linkMissing"))}
            </AlertDescription>
          </Alert>
        </FormRow>
      )}
      {v.federal_recipient ? (
        <Alert>
          <AlertDescription>{t("send.portal")}</AlertDescription>
        </Alert>
      ) : chooseFormat ? (
        <InvoiceAttachmentSelect
          required={linkRequired}
          value={selected}
          onChange={(format) =>
            set({
              attachment_format: format || undefined,
              attach_pdf: !!format,
              pdf_consent: false,
              pdf_basis: PDFBasis.Standard,
            })
          }
          error={
            errors.attachment_format && <InvoiceAttachmentErrors codes={errors.attachment_format} />
          }
        />
      ) : (
        <FormRow label={t("send.attachPdf")} htmlFor="attachPdf">
          <Checkbox
            id="attachPdf"
            checked={linkRequired || v.attach_pdf}
            disabled={linkRequired}
            onCheckedChange={(c) => set({ attach_pdf: !!c, attachment_format: undefined })}
          />
        </FormRow>
      )}
      {chooseFormat && !v.federal_recipient && selected === ExportFormat.Pdf && (
        <>
          <FormRow label={t("send.pdfBasis")} htmlFor="pdf-basis">
            <NativeSelect
              id="pdf-basis"
              className="w-full max-w-sm"
              value={v.pdf_basis ?? PDFBasis.Standard}
              onChange={(e) =>
                set({ pdf_basis: Object.values(PDFBasis).find((x) => x === e.target.value) })
              }
            >
              <NativeSelectOption value={PDFBasis.Standard}>
                {t("send.standard")}
              </NativeSelectOption>
              <NativeSelectOption value={PDFBasis.Turnover}>
                {t("send.turnover")}
              </NativeSelectOption>
              <NativeSelectOption value={PDFBasis.Exception}>
                {t("send.exception")}
              </NativeSelectOption>
              <NativeSelectOption value={PDFBasis.Outside}>{t("send.outside")}</NativeSelectOption>
            </NativeSelect>
          </FormRow>
          {!savedConsent && (
            <FormRow label={t("send.confirmConsent")} htmlFor="pdf-send-consent">
              <Checkbox
                id="pdf-send-consent"
                checked={!!v.pdf_consent}
                onCheckedChange={(checked) => set({ pdf_consent: !!checked })}
              />
            </FormRow>
          )}
        </>
      )}
    </>
  );
}
