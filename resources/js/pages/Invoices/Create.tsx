import { SaveIssue } from "@/components/common/save-issue";
import { TaxNumberDue } from "@/features/settings/components/tax-number-due";
import { DocumentType } from "@/types/invoices";
import { VatMode } from "@/types/documents";
import { router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { Segmented } from "@/components/common/segmented";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { cn } from "cn";
import { useDocumentSave } from "@/features/drafts/hooks/use-document-save";
import { worthSaving } from "@/features/drafts/lib/drafts";
import { InvoiceForm } from "@/features/invoices/components/invoice-form";
import { toInvoiceInput } from "@/features/invoices/lib/invoice-values";
import { InvoiceFormActions } from "@/features/invoices/components/invoice-form-actions";
import type { InvoiceFormProps, InvoicePrefill } from "@/types/invoices";
import { InvoiceNextStep } from "@/types/invoices";

const NewInvoiceKind = {
  Invoice: "invoice",
  Proforma: "proforma",
  Settlement: "settlement",
} as const;
type NewInvoiceKind = (typeof NewInvoiceKind)[keyof typeof NewInvoiceKind];

export default function Create({
  values: { proforma_number: proformaNumber, corrected_number: correctedNumber, ...values },
  ...props
}: InvoiceFormProps & { values: InvoicePrefill; kindLinks: Record<NewInvoiceKind, string> }) {
  const { t } = useTranslation("invoices");
  const form = useForm(values);
  const proforma = values.document_type === DocumentType.Proforma;
  const kind = proforma
    ? NewInvoiceKind.Proforma
    : values.settlement
      ? NewInvoiceKind.Settlement
      : NewInvoiceKind.Invoice;
  const canSettle = props.documentDefaults.vat_mode !== VatMode.NonVatPayer;

  const { save, retry, conflict } = useDocumentSave({
    form,
    toInput: toInvoiceInput,
    autosave: worthSaving(form.data),
    storeUrl: "/invoices",
  });
  const saveAndContinue = (step: InvoiceNextStep) =>
    void save(
      false,
      { next_step: step },
      { preserveState: step === InvoiceNextStep.NewInvoice ? "errors" : undefined },
    );

  return (
    <Panel>
      <SaveIssue errors={form.errors} retry={retry} conflict={conflict} />
      <TaxNumberDue className={cn(inner, "pt-panel")} />
      <InvoiceForm
        form={form}
        options={props}
        vatPayer={props.documentDefaults.vat_payer}
        header={
          <PageHeader
            title={
              correctedNumber
                ? t("form.correctionTitle")
                : proformaNumber
                  ? t("form.newFinalTitle", { number: proformaNumber })
                  : proforma
                    ? t("form.newProformaTitle")
                    : values.settlement
                      ? t("form.newSettlementTitle")
                      : t("form.newTitle")
            }
            subtitle={
              correctedNumber
                ? t("form.correctionOf", { number: correctedNumber })
                : proformaNumber
                  ? t("form.finalFromProforma", { number: proformaNumber })
                  : values.settlement
                    ? t("form.settlementIntro")
                    : undefined
            }
            center={
              !correctedNumber && (
                <div className="flex flex-wrap items-center gap-3">
                  <Segmented
                    value={kind}
                    onChange={(next) => router.get(props.kindLinks[next])}
                    options={[
                      { value: NewInvoiceKind.Invoice, label: t("form.invoice") },
                      { value: NewInvoiceKind.Proforma, label: t("form.proforma") },
                      ...(canSettle
                        ? [{ value: NewInvoiceKind.Settlement, label: t("form.settlement") }]
                        : []),
                    ]}
                  />
                  <ButtonLink variant="outline" href="/generators?recurring=false">
                    {t("form.fromTemplate")}
                  </ButtonLink>
                </div>
              )
            }
          />
        }
      >
        <InvoiceFormActions
          submitLabel={
            correctedNumber
              ? t("form.submitCorrection")
              : proforma
                ? t("form.submitProforma")
                : t("form.submitInvoice")
          }
          pending={form.processing}
          onSubmit={() => void save(false)}
          onDraft={() => void save(true)}
          nextSteps={correctedNumber ? undefined : props.nextSteps}
          onSubmitAndContinue={saveAndContinue}
          taxNumberWarning={!proforma}
        />
      </InvoiceForm>
    </Panel>
  );
}
