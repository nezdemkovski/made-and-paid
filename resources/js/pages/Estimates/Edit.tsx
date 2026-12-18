import { SaveIssue } from "@/components/common/save-issue";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { useDocumentSave } from "@/features/drafts/hooks/use-document-save";
import { EstimateForm } from "@/features/estimates/components/estimate-form";
import { toEstimateInput } from "@/features/estimates/lib/estimate-values";
import { InvoiceFormActions } from "@/features/invoices/components/invoice-form-actions";
import type { EstimateDetail, EstimateFormProps, EstimateValues } from "@/types/estimates";

export default function Edit({
  editVersion,
  estimate,
  values,
  ...props
}: EstimateFormProps & { editVersion: string; estimate: EstimateDetail; values: EstimateValues }) {
  const { t } = useTranslation("estimates");
  const form = useForm(values);

  const { save, retry, conflict } = useDocumentSave({
    form,
    toInput: toEstimateInput,
    autosave: estimate.draft,
    storeUrl: "/estimates",
    id: estimate.id,
    editVersion,
  });

  return (
    <Panel>
      <SaveIssue errors={form.errors} retry={retry} conflict={conflict} />
      <EstimateForm
        form={form}
        options={props}
        vatPayer={estimate.draft ? props.documentDefaults.vat_payer : estimate.supplier.vat_payer}
        header={<PageHeader title={t("form.editTitle")} />}
      >
        <InvoiceFormActions
          submitLabel={estimate.draft ? t("form.submit") : t("form.save")}
          pending={form.processing}
          onSubmit={() => void save(false)}
          onDraft={estimate.draft ? () => void save(true) : undefined}
        />
      </EstimateForm>
    </Panel>
  );
}
