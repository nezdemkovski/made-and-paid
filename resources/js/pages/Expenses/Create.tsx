import { useState } from "react";
import { router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { useAccess } from "@/features/navigation/lib/shell-props";
import { LocalInvoiceFormat, Section } from "@/types/shared";
import { useReload } from "@/lib/lookups";
import { notifyWarning } from "@/lib/notify";
import { DocumentDialog } from "@/types/documents";
import { PageHeader, Panel } from "@/components/layout/page";
import { ExpenseForm } from "@/features/expenses/components/expense-form";
import { toExpenseInput } from "@/features/expenses/lib/expense-values";
import { ExpenseSubmitNext } from "@/features/expenses/lib/submit-next";
import type { ExpenseFormProps, ExpensePrefill } from "@/types/expenses";

export default function Create({
  values: initialValues,
  ...props
}: ExpenseFormProps & { values: ExpensePrefill }) {
  const { t } = useTranslation("expenses");
  const [
    {
      duplicate_number: duplicateNumber,
      inbox_file: inboxFile,
      isdoc: prefilledIsdoc,
      suggested_supplier: initialSupplier,
      ...values
    },
  ] = useState(initialValues);
  const form = useForm(values);
  const contact = useForm<Partial<NonNullable<ExpensePrefill["suggested_supplier"]>>>({});
  const access = useAccess();
  const canCreate = access.writes(Section.Contacts);
  const isdocSupported = access.supports({ localInvoiceFormat: LocalInvoiceFormat.Isdoc });
  const { reloading, reload } = useReload("/expenses/create");
  const [source, setSource] = useState({
    fileId: inboxFile?.id,
    totals: prefilledIsdoc,
    supplier: initialSupplier,
  });
  const isdoc =
    source.fileId === form.data.inbox_file_id ||
    form.data.attachments.some((f) => f.id === source.fileId)
      ? source.totals
      : null;

  const prefillFromIsdoc = (fileId: number) =>
    reload(
      "values",
      { file_id: fileId },
      {
        only: ["values", "contacts"],
        onSuccess: (page) => {
          const {
            duplicate_number: _duplicate,
            inbox_file: _inbox,
            isdoc: read,
            suggested_supplier: supplier,
            ...prefill
          } = page.props.values as ExpensePrefill;
          if (!read) return notifyWarning(t("inbox.unreadable"));
          form.setData((prev) => ({
            ...prefill,
            tags: prev.tags,
            attachments: prev.attachments,
            inbox_file_id: prev.inbox_file_id,
            private_note: prev.private_note,
          }));
          contact.clearErrors();
          setSource({ fileId, totals: read, supplier });
        },
      },
    );

  const addSupplier = () => {
    const supplier = source.supplier;
    if (!supplier || contact.processing) return;
    contact.transform(() => supplier);
    contact.post("/contacts?inline=true", {
      preserveScroll: true,
      only: ["contacts", "contactsLimited"],
      onSuccess: ({ flash }) => {
        if (!flash.createdContactId) return;
        form.setData("contact_id", flash.createdContactId);
        setSource((prev) => ({ ...prev, supplier: null }));
      },
    });
  };

  const save = (next: ExpenseSubmitNext, otherAccount: boolean) => {
    form.transform((data) => toExpenseInput(data, otherAccount));
    form.post("/expenses", {
      onSuccess: (page) => {
        const created = (page.props as { expense?: { id: number } }).expense;
        if (next === ExpenseSubmitNext.Another) router.visit("/expenses/create");
        else if (next === ExpenseSubmitNext.Payment && created)
          router.visit(`/expenses/${created.id}?dialog=${DocumentDialog.Payment}`, {
            replace: true,
          });
      },
    });
  };

  return (
    <Panel>
      <ExpenseForm
        form={form}
        options={props}
        vatPayer={props.documentDefaults.vat_payer}
        chargesVat={props.documentDefaults.charges_vat}
        inboxFile={inboxFile}
        header={
          <PageHeader
            title={duplicateNumber ? t("duplicateTitle", { number: duplicateNumber }) : t("new")}
          />
        }
        submitLabel={t("saveNew")}
        withNextActions
        onSubmit={save}
        isdoc={isdoc}
        prefilling={reloading || contact.processing}
        suggestedSupplier={isdoc && canCreate ? source.supplier : null}
        onAddSupplier={addSupplier}
        supplierError={Object.values(contact.errors)[0]}
        onIsdoc={isdocSupported ? prefillFromIsdoc : undefined}
      />
    </Panel>
  );
}
