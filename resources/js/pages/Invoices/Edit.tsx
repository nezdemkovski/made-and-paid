import { SaveIssue } from "@/components/common/save-issue";
import { TaxNumberDue } from "@/features/settings/components/tax-number-due";
import { DocumentType } from "@/types/invoices";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { inner, PageHeader, Panel } from "@/components/layout/page";
import { cn } from "cn";
import { useDocumentSave } from "@/features/drafts/hooks/use-document-save";
import { InvoiceForm } from "@/features/invoices/components/invoice-form";
import { toInvoiceInput } from "@/features/invoices/lib/invoice-values";
import { InvoiceFormActions } from "@/features/invoices/components/invoice-form-actions";
import type {
  InvoiceDetail,
  InvoiceFormProps,
  InvoiceNextStep,
  InvoiceValues,
} from "@/types/invoices";

export default function Edit({
  editVersion,
  invoice,
  values,
  ...props
}: InvoiceFormProps & { editVersion: string; invoice: InvoiceDetail; values: InvoiceValues }) {
  const { t } = useTranslation("invoices");
  const form = useForm(values);

  const { save, retry, conflict } = useDocumentSave({
    form,
    toInput: toInvoiceInput,
    autosave: invoice.draft,
    storeUrl: "/invoices",
    id: invoice.id,
    editVersion,
  });

  return (
    <Panel>
      <SaveIssue errors={form.errors} retry={retry} conflict={conflict} />
      {invoice.draft && <TaxNumberDue className={cn(inner, "pt-panel")} />}
      <InvoiceForm
        recorded={!!invoice.eet_sale}
        form={form}
        options={props}
        vatPayer={invoice.draft ? props.documentDefaults.vat_payer : invoice.supplier.vat_payer}
        header={
          <PageHeader
            title={
              invoice.draft
                ? t("form.draftTitle")
                : t("form.editTitle", { number: invoice.number ?? "" })
            }
          />
        }
      >
        <InvoiceFormActions
          submitLabel={invoice.draft ? t("form.submitInvoice") : t("form.submitSave")}
          pending={form.processing}
          onSubmit={() => void save(false)}
          onDraft={invoice.draft ? () => void save(true) : undefined}
          nextSteps={invoice.draft ? props.nextSteps : undefined}
          onSubmitAndContinue={(step: InvoiceNextStep) => void save(false, { next_step: step })}
          taxNumberWarning={invoice.draft && invoice.document_type !== DocumentType.Proforma}
        />
      </InvoiceForm>
    </Panel>
  );
}
