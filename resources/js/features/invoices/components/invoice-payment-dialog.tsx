import { InvoiceStatus } from "@/types/invoices";
import { sameAmount } from "@/lib/amount";
import { router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { DocumentDialogShell } from "@/components/common/document-dialog-shell";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FieldGroup } from "@/components/ui/field";
import { Switch } from "@/components/ui/switch";
import {
  PaymentFields,
  PaymentFooter,
  PaymentSummary,
} from "@/features/payments/components/payment-fields";
import type { PaymentValues } from "@/features/payments/lib/payment-values";
import { paymentPayload, paymentValues } from "@/features/payments/lib/payment-values";
import { money, storedDecimalInput } from "@/lib/format";
import type { InvoiceDetail, PaymentAccount } from "@/types/invoices";
import { ProformaFollowup } from "@/types/invoices";
import { useToday } from "@/features/navigation/lib/shell-props";
import { DocumentType } from "@/types/invoices";

export interface PaymentEmailDefaults {
  thank_you: boolean;
  invoice_from_proforma: boolean;
  tax_document: boolean;
}

interface PaymentProps {
  invoice: InvoiceDetail;
  accounts: PaymentAccount[];
  followups: ProformaFollowup[];
  emailDefaults?: PaymentEmailDefaults;
  onClose: () => void;
}

export function InvoicePaymentDialog(props: PaymentProps) {
  return (
    <DocumentDialogShell onClose={props.onClose}>
      <PaymentForm {...props} />
    </DocumentDialogShell>
  );
}

interface InvoicePaymentValues extends PaymentValues {
  proforma_followup: ProformaFollowup;
  send_thank_you: boolean | null;
  send_invoice_from_proforma_email: boolean | null;
  send_tax_document_email: boolean | null;
}

function PaymentForm({ invoice: inv, accounts, followups, emailDefaults, onClose }: PaymentProps) {
  const today = useToday();
  const { t } = useTranslation("invoices");
  const proforma = inv.document_type === DocumentType.Proforma;
  const choosesFollowup = proforma && followups.length > 0;
  const form = useForm<InvoicePaymentValues>({
    ...paymentValues(
      today,
      storedDecimalInput(inv.remaining),
      inv.payment_reference,
      inv.bank_account_id,
    ),
    proforma_followup: inv.proforma_followup ?? ProformaFollowup.FinalInvoicePaid,
    send_thank_you: null,
    send_invoice_from_proforma_email: null,
    send_tax_document_email: null,
  });
  const { data, errors, processing } = form;
  const markAsPaid = data.mark_as_paid ?? sameAmount(data.amount, inv.remaining);
  const canThank = inv.document_type === DocumentType.Invoice && markAsPaid;
  const thanksWithInvoice =
    proforma && data.proforma_followup === ProformaFollowup.FinalInvoicePaid;
  const thanksWithTaxDocument = proforma && data.proforma_followup === ProformaFollowup.TaxDocument;

  const submit = (paidOn: string) => {
    form.transform((values) => ({
      ...paymentPayload(values, paidOn, accounts),
      ...(choosesFollowup ? { proforma_followup: values.proforma_followup } : {}),
      ...((canThank || values.send_thank_you === false) && values.send_thank_you !== null
        ? { send_thank_you: values.send_thank_you }
        : {}),
      ...(thanksWithInvoice && values.send_invoice_from_proforma_email !== null
        ? { send_invoice_from_proforma_email: values.send_invoice_from_proforma_email }
        : {}),
      ...(thanksWithTaxDocument && values.send_tax_document_email !== null
        ? { send_tax_document_email: values.send_tax_document_email }
        : {}),
    }));
    form.post(`/invoices/${inv.id}/payments`, {
      preserveScroll: true,
      onSuccess: (page) => {
        const after = (page.props as { invoice?: { id: number; status: InvoiceStatus } }).invoice;
        if (
          choosesFollowup &&
          data.proforma_followup === ProformaFollowup.FinalInvoice &&
          after?.id === inv.id &&
          after.status === InvoiceStatus.Paid
        ) {
          router.visit(`/invoices/create?proforma_id=${inv.id}`);
          return;
        }
        onClose();
      },
    });
  };

  return (
    <form
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault();
        submit(data.paid_on);
      }}
    >
      <DialogHeader>
        <DialogTitle className="mr-8">{t("payment.title", { number: inv.number })}</DialogTitle>
      </DialogHeader>
      <PaymentSummary
        party={t("payment.client")}
        name={inv.client.name}
        label={t("payment.invoiceAmount")}
        total={money(inv.total, inv.currency)}
        remaining={
          Number(inv.paid_amount) > 0
            ? { label: t("detail.payments.left"), value: money(inv.remaining, inv.currency) }
            : undefined
        }
      />
      <FieldGroup className="gap-4">
        <PaymentFields
          ns="invoices"
          v={data}
          set={(patch) => form.setData((p) => ({ ...p, ...patch }))}
          errors={errors}
          currency={inv.currency}
          accounts={accounts}
          allowNoAccount={inv.bank_account_id === null}
          markAsPaid={markAsPaid}
        >
          {choosesFollowup && (
            <FormRow label={t("payment.followup")} hint={t("payment.followupHint")}>
              <Segmented
                aria-label={t("payment.followup")}
                value={data.proforma_followup}
                onChange={(value) => form.setData("proforma_followup", value)}
                options={followups.map((value) => ({
                  value,
                  label: t(`followup.${value}`),
                }))}
              />
            </FormRow>
          )}
          {thanksWithInvoice && (
            <FormRow toggle label={t("payment.invoiceFromProformaEmail")} htmlFor="proformaEmail">
              <Switch
                id="proformaEmail"
                checked={
                  data.send_invoice_from_proforma_email ??
                  emailDefaults?.invoice_from_proforma ??
                  false
                }
                onCheckedChange={(checked) =>
                  form.setData("send_invoice_from_proforma_email", checked)
                }
              />
            </FormRow>
          )}
          {thanksWithTaxDocument && (
            <FormRow toggle label={t("payment.taxDocumentEmail")} htmlFor="taxDocEmail">
              <Switch
                id="taxDocEmail"
                checked={data.send_tax_document_email ?? emailDefaults?.tax_document ?? false}
                onCheckedChange={(checked) => form.setData("send_tax_document_email", checked)}
              />
            </FormRow>
          )}
          {canThank && (
            <FormRow toggle label={t("payment.thankYou")} htmlFor="thankYou">
              <Switch
                id="thankYou"
                checked={data.send_thank_you ?? emailDefaults?.thank_you ?? false}
                onCheckedChange={(checked) => form.setData("send_thank_you", checked)}
              />
            </FormRow>
          )}
        </PaymentFields>
      </FieldGroup>
      <PaymentFooter
        ns="invoices"
        processing={processing}
        paidToday={data.paid_on === today}
        onDueDate={() => submit(inv.due_on)}
        onClose={onClose}
      />
    </form>
  );
}
