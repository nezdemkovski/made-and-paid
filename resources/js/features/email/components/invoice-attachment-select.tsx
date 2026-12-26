import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { FormRow } from "@/components/common/form-row";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { FieldError } from "@/components/ui/field";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { invoiceFormatLabel } from "@/lib/labels";
import { ExportFormat } from "@/types/exports";

import { ElectronicEmailFormats, type InvoiceAttachmentFormat } from "@/types/emails";

export function InvoiceAttachmentSelect({
  value,
  onChange,
  error,
  inherit = false,
  required = false,
}: {
  value: InvoiceAttachmentFormat | null;
  onChange: (value: InvoiceAttachmentFormat | "") => void;
  error?: ReactNode;
  inherit?: boolean;
  required?: boolean;
}) {
  const { t } = useTranslation("email");
  const { t: tc } = useTranslation();
  const { invoiceFormats } = useAccess();
  const formats = ElectronicEmailFormats.filter((format) => invoiceFormats.includes(format));
  if (!formats.length) return null;
  return (
    <FormRow
      label={t("send.invoiceAttachment")}
      htmlFor="invoice-attachment-format"
      hint={inherit && value ? t("send.attachmentPreferenceHint") : undefined}
    >
      <NativeSelect
        id="invoice-attachment-format"
        className="w-full max-w-sm"
        aria-invalid={!!error}
        aria-describedby={error ? "attachment-error" : undefined}
        value={value ?? ""}
        onChange={(e) =>
          onChange([ExportFormat.Pdf, ...formats].find((item) => item === e.target.value) ?? "")
        }
      >
        {!required && (
          <NativeSelectOption value="">
            {inherit ? tc("inheritFromSettings") : t("send.noAttachment")}
          </NativeSelectOption>
        )}
        <NativeSelectOption value={ExportFormat.Pdf}>PDF</NativeSelectOption>
        {formats.map((key) => (
          <NativeSelectOption key={key} value={key}>
            {invoiceFormatLabel(key)}
          </NativeSelectOption>
        ))}
      </NativeSelect>
      {error && (
        <FieldError id="attachment-error" className="w-full">
          {error}
        </FieldError>
      )}
    </FormRow>
  );
}
