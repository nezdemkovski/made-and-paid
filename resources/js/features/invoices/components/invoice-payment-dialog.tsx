import { InvoiceStatus } from "@/types/invoices";
import { coversAmount, sameAmount, isPositive } from "@/lib/amount";
import { router, useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { DocumentDialogShell } from "@/components/common/document-dialog-shell";
import { FormRow } from "@/components/common/form-row";
import { Segmented } from "@/components/common/segmented";
import { DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { FieldError, FieldGroup } from "@/components/ui/field";
import { Input } from "@/components/ui/input";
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
import { DateInput } from "@/components/common/date-input";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import { CountryFeature } from "@/types/shared";
import { useAccess, useShellProps, useToday } from "@/features/navigation/lib/shell-props";
import { followupIssuesDocument } from "@/features/invoices/lib/invoice-values";
import { TaxNumberDueIssue } from "@/features/settings/components/tax-number-due";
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
  eet_transaction_at: string;
  unspecified_advance: boolean;
  advance_vat_rate: string;
  supply_date: string;
  proforma_followup: ProformaFollowup;
  send_thank_you: boolean | null;
  send_invoice_from_proforma_email: boolean | null;
  send_tax_document_email: boolean | null;
}

function PaymentForm({ invoice: inv, accounts, followups, emailDefaults, onClose }: PaymentProps) {
  const today = useToday();
  const { supports } = useAccess();
  const vatFields = supports(CountryFeature.VatReportingFields);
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
    eet_transaction_at: "",
    unspecified_advance: false,
    advance_vat_rate: "",
    supply_date: "",
    proforma_followup: inv.proforma_followup ?? ProformaFollowup.FinalInvoicePaid,
    send_thank_you: null,
    send_invoice_from_proforma_email: null,
    send_tax_document_email: null,
  });
  const { data, errors, processing } = form;
  const markAsPaid = data.mark_as_paid ?? coversAmount(data.amount, inv.remaining);
  const vatPayer = !!useShellProps().account?.vat_payer;
  const canThank = inv.document_type === DocumentType.Invoice && markAsPaid;
  const thanksWithInvoice =
    proforma && data.proforma_followup === ProformaFollowup.FinalInvoicePaid;
  const thanksWithTaxDocument = proforma && data.proforma_followup === ProformaFollowup.TaxDocument;

  const canReport =
    inv.eet_payment_available &&
    (thanksWithTaxDocument ||
      (inv.document_type === DocumentType.Invoice && sameAmount(data.amount, inv.payable)));
  const canDefer =
    vatFields &&
    proforma &&
    inv.supplier.vat_payer &&
    data.proforma_followup === ProformaFollowup.None;
  const submit = (paidOn: string) => {
    form.transform((values) => ({
      ...paymentPayload(values, paidOn, accounts),
      ...(canReport && values.eet_transaction_at.trim()
        ? { eet_transaction_at: values.eet_transaction_at.trim() }
        : {}),
      ...(canDefer && values.unspecified_advance ? { unspecified_advance: true } : {}),
      ...(thanksWithTaxDocument && values.advance_vat_rate
        ? { advance_vat_rate: values.advance_vat_rate }
        : {}),
      ...(thanksWithInvoice && markAsPaid && values.supply_date
        ? { supply_date: values.supply_date }
        : {}),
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
          isPositive(inv.paid_amount)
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
              {followupIssuesDocument(data.proforma_followup, vatPayer, markAsPaid) && (
                <TaxNumberDueIssue />
              )}
            </FormRow>
          )}
          {canReport && (
            <FormRow label={t("payment.eetTime")} htmlFor="eet_transaction_at">
              <Input
                id="eet_transaction_at"
                placeholder="2027-01-15T10:30:00+01:00"
                value={data.eet_transaction_at}
                onChange={(e) => form.setData("eet_transaction_at", e.target.value)}
                aria-invalid={!!errors.eet_transaction_at}
              />
              {errors.eet_transaction_at && <FieldError>{errors.eet_transaction_at}</FieldError>}
            </FormRow>
          )}
          {canDefer && (
            <FormRow
              toggle
              label={t("payment.unspecifiedAdvance")}
              htmlFor="unspecifiedAdvance"
              hint={t("payment.unspecifiedHint")}
            >
              <Switch
                id="unspecifiedAdvance"
                checked={data.unspecified_advance}
                onCheckedChange={(checked) => form.setData("unspecified_advance", checked)}
              />
              {errors.unspecified_advance && <FieldError>{errors.unspecified_advance}</FieldError>}
            </FormRow>
          )}
          {vatFields && thanksWithTaxDocument && inv.vat_rows.length > 1 && (
            <FormRow label={t("payment.advanceRate")} htmlFor="advanceRate">
              <NativeSelect
                id="advanceRate"
                value={data.advance_vat_rate}
                onChange={(e) => form.setData("advance_vat_rate", e.target.value)}
              >
                <NativeSelectOption value="">{t("payment.proportional")}</NativeSelectOption>
                {inv.vat_rows.map(({ rate }) => (
                  <NativeSelectOption key={rate} value={rate}>
                    {storedDecimalInput(rate)} %
                  </NativeSelectOption>
                ))}
              </NativeSelect>
              {errors.advance_vat_rate && <FieldError>{errors.advance_vat_rate}</FieldError>}
            </FormRow>
          )}
          {vatFields && thanksWithInvoice && markAsPaid && (
            <FormRow
              label={t("form.taxableFulfillment")}
              htmlFor="supplyDate"
              hint={t("payment.supplyHint")}
            >
              <DateInput
                validate
                id="supplyDate"
                value={data.supply_date}
                onChange={(e) => form.setData("supply_date", e.target.value)}
              />
              {errors.supply_date && <FieldError>{errors.supply_date}</FieldError>}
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
