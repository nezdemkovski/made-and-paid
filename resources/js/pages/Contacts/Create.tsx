import { FormMethod } from "@/types/shared";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { SubjectForm } from "@/features/subjects/components/subject-form";
import { useContactValues } from "@/features/subjects/lib/contact-values";
import type { ContactFormProps, ContactType } from "@/types/contacts";

export default function Create({
  type,
  currencies,
  languages,
  webinvoiceHistories,
  emailPlaceholders,
}: ContactFormProps & { type: ContactType }) {
  const { t } = useTranslation("subjects");
  const form = useForm(FormMethod.Post, "/contacts", { ...useContactValues(), type });
  return (
    <Panel>
      <PageHeader title={t("new")} />
      <SubjectForm
        form={form}
        submitLabel={t("create")}
        currencies={currencies}
        languages={languages}
        webinvoiceHistories={webinvoiceHistories}
        emailPlaceholders={emailPlaceholders}
        lookup
        onSubmit={() => form.submit()}
      />
    </Panel>
  );
}
