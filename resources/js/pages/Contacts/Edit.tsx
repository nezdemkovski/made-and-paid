import { FormMethod } from "@/types/shared";
import { useState } from "react";
import { SaveIssue } from "@/components/common/save-issue";
import { useForm } from "@inertiajs/react";
import { Trans, useTranslation } from "react-i18next";

import { PageHeader, Panel } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { SubjectForm } from "@/features/subjects/components/subject-form";
import { useContactValues } from "@/features/subjects/lib/contact-values";
import type { Contact, ContactFormProps } from "@/types/contacts";

export default function Edit({
  editVersion,
  contact,
  currencies,
  languages,
  webinvoiceHistories,
  emailPlaceholders,
}: ContactFormProps & { editVersion: string; contact: Contact }) {
  const { t } = useTranslation("subjects");
  const [version] = useState(editVersion);
  const form = useForm(FormMethod.Put, `/contacts/${contact.id}`, useContactValues(contact));
  return (
    <Panel>
      <SaveIssue errors={form.errors} />
      <PageHeader title={t("edit")} />
      <div className="mx-auto mt-8 max-w-xl px-2">
        <Alert>
          <AlertDescription className="text-center">
            <Trans t={t} i18nKey="editNotice" components={{ b: <strong /> }} />
          </AlertDescription>
        </Alert>
      </div>
      <SubjectForm
        form={form}
        submitLabel={t("save")}
        currencies={currencies}
        languages={languages}
        webinvoiceHistories={webinvoiceHistories}
        emailPlaceholders={emailPlaceholders}
        onSubmit={() => {
          form.transform((data) => ({ ...data, edit_version: version }));
          form.submit();
        }}
      />
    </Panel>
  );
}
