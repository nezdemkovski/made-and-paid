import { SaveIssue } from "@/components/common/save-issue";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { useDocumentSave } from "@/features/drafts/hooks/use-document-save";
import { worthSaving } from "@/features/drafts/lib/drafts";
import { EstimateForm } from "@/features/estimates/components/estimate-form";
import { toEstimateInput } from "@/features/estimates/lib/estimate-values";
import { InvoiceFormActions } from "@/features/invoices/components/invoice-form-actions";
import type { EstimateFormProps, EstimateValues } from "@/types/estimates";

export default function Create({
  values,
  ...props
}: EstimateFormProps & { values: EstimateValues }) {
  const { t } = useTranslation("estimates");
  const form = useForm(values);

  const { save, retry, conflict } = useDocumentSave({
    form,
    toInput: toEstimateInput,
    autosave: worthSaving(form.data),
    storeUrl: "/estimates",
  });

  return (
    <Panel>
      <SaveIssue errors={form.errors} retry={retry} conflict={conflict} />
      <EstimateForm
        form={form}
        options={props}
        vatPayer={props.documentDefaults.vat_payer}
        header={<PageHeader title={t("form.newTitle")} />}
      >
        <InvoiceFormActions
          submitLabel={t("form.submit")}
          pending={form.processing}
          onSubmit={() => void save(false)}
          onDraft={() => void save(true)}
        />
      </EstimateForm>
    </Panel>
  );
}
