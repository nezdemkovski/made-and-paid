import { sameAmount, isPositive, isZero } from "@/lib/amount";
import { Fiscalization } from "@/types/shared";
import { advanceLabel, useFollowupIssuesDocument } from "@/features/invoices/lib/invoice-values";
import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { DocumentDesk } from "@/features/documents/components/document-desk";
import { ListKind } from "@/types/lists";
import { Initials } from "@/components/common/initials";
import { DocumentStatus } from "@/features/documents/components/document-status";
import { EetSaleStatus } from "@/types/eet";
import { DisplayStatus } from "@/types/invoices";
import { Input } from "@/components/ui/input";
import { useState } from "react";
import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { useCatchUp } from "@/lib/live";
import {
  BanIcon,
  ChevronDownIcon,
  CircleCheckIcon,
  CopyIcon,
  EyeIcon,
  FileDownIcon,
  FileTextIcon,
  LockIcon,
  LockOpenIcon,
  PencilIcon,
  PrinterIcon,
  RepeatIcon,
  SettingsIcon,
  SendIcon,
  Trash2Icon,
  Undo2Icon,
  WalletIcon,
  XIcon,
} from "@/components/icons";

import { useConfirm } from "@/components/common/confirm";
import { PrivateNoteView } from "@/components/common/private-note";
import { useDocumentDialog } from "@/components/common/document-dialog";
import { DocumentDialog } from "@/types/documents";
import { VatSummary } from "@/components/common/vat-summary";
import { supplyNoteText } from "@/features/vat-reporting/lib/supply-note";
import { inner } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import { InvoiceEetStatus } from "@/features/fiscalization/eet/components/eet-status";
import { Button } from "@/components/ui/button";
import {
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu";
import { Separator } from "@/components/ui/separator";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import {
  ActionMenu,
  ActionTile,
  ActionTileAnchor,
  ActionTileLink,
  ActionTiles,
} from "@/features/documents/components/action-tiles";
import {
  ClientAddress,
  DocumentEvents,
  LocalCurrencyTotal,
  MetaRow,
} from "@/features/documents/components/document-details";
import { TrashAlert } from "@/features/documents/components/document-header";
import { DocumentEmailDialog } from "@/features/email/components/document-email-dialog";
import { DocumentAttachments } from "@/features/files/components/document-attachments";
import { CorrectionSummaryTable } from "@/features/invoices/components/correction-summary";
import { foreignAccountOf } from "@/features/payments/lib/payment-values";
import { InvoicePaymentDialog } from "@/features/invoices/components/invoice-payment-dialog";
import type { PaymentEmailDefaults } from "@/features/invoices/components/invoice-payment-dialog";
import { invoicePdfUrl, webInvoicePath } from "@/features/invoices/lib/urls";
import { downloadExport, type Refusal } from "@/features/invoices/lib/download-export";
import { EInvoiceRefusal } from "@/features/invoices/components/e-invoice-refusal";
import { InvoicePrintoutLinks } from "@/features/printouts/components/printout-links";
import { DocumentTags } from "@/features/tags/components/document-tags";
import {
  useEInvoiceAfterIssue,
  useTaxNumberDueIssue,
} from "@/features/settings/lib/tax-number-due";
import { date, money, number } from "@/lib/format";
import { flag, invoiceFormatLabel, paymentMethodLabel, statusLabel } from "@/lib/labels";
import { cn } from "cn";
import { EmailKind } from "@/types/emails";
import type { CashVoucher } from "@/types/documents";
import type { EventView } from "@/types/events";
import type {
  EInvoiceBlock,
  InvoiceDetail,
  PaymentAccount,
  ProformaFollowup,
} from "@/types/invoices";
import type { TagRef } from "@/types/tags";
import { DocumentType } from "@/types/invoices";
import { TagList } from "@/features/tags/lib/tags";
import { PaymentMethod } from "@/types/documents";

interface Props {
  invoice: InvoiceDetail;
  dialog: DocumentDialog | null;
  emailKind: EmailKind | null;
  paymentAccounts: PaymentAccount[];
  proformaFollowups: ProformaFollowup[];
  tags: TagRef[];
  events: EventView[];
  cashReceipt?: CashVoucher;
  paymentEmailDefaults?: PaymentEmailDefaults;
  eInvoiceBlocked: EInvoiceBlock | null;
}

const post = (url: string) => router.post(url, {}, { preserveScroll: true });
const remove = (url: string) => router.delete(url, { preserveScroll: true });

function StatusBadge({ inv }: { inv: InvoiceDetail }) {
  const { t } = useTranslation("invoices");
  const { t: tc } = useTranslation();
  if (inv.display_status === DisplayStatus.Overdue) {
    return (
      <Badge variant="destructive">
        {t("detail.daysOverdue", { days: tc("count.days", { count: inv.overdue_days }) })}
      </Badge>
    );
  }
  if (inv.display_status === DisplayStatus.Paid) {
    return <Badge variant="success">{t("detail.paidOn", { date: date(inv.paid_on) })}</Badge>;
  }
  return (
    <DocumentStatus status={inv.display_status}>{statusLabel(inv.display_status)}</DocumentStatus>
  );
}

export default function Show({
  invoice: inv,
  paymentAccounts,
  proformaFollowups,
  paymentEmailDefaults,
  tags,
  events,
  cashReceipt,
  eInvoiceBlocked,
  ...props
}: Props) {
  const { t } = useTranslation("invoices");
  const { t: tc } = useTranslation();
  const { t: tt } = useTranslation("tags");
  const [emailKind, setEmailKind] = useState<EmailKind | undefined>(props.emailKind ?? undefined);
  const [addressOpen, setAddressOpen] = useState(false);
  const [confirm, confirmDialog] = useConfirm();
  const [refusal, setRefusal] = useState<Refusal | null>(null);
  const reference = usePaymentReference();
  const { supports, invoiceFormats } = useAccess();
  const eInvoiceNext = useEInvoiceAfterIssue();
  const issueWarning = useTaxNumberDueIssue();
  const issuesDocument = useFollowupIssuesDocument();
  useCatchUp(inv.eet_sale?.status === EetSaleStatus.Pending, ["invoice", "events"]);

  const path = `/invoices/${inv.id}`;
  const eInvoiceNote =
    eInvoiceBlocked &&
    `${t("detail.actions.eInvoiceIssuedWithout", { context: eInvoiceBlocked.context })} ${eInvoiceNext.next}`;
  const { dialog, open: setDialog, close: closeDialog } = useDocumentDialog(props.dialog, path);
  const locked = !!inv.locked_at;
  const deleted = !!inv.deleted_at;
  const can = inv.actions;
  const vatPayer = !!inv.supplier.vat_payer;
  const supplyNote = supplyNoteText[inv.supply_note];
  const detailed = vatPayer || inv.lines.some((l) => !sameAmount(l.quantity, "1") || l.unit_name);
  const title =
    inv.document_type === DocumentType.Proforma
      ? t("detail.proformaTitle")
      : inv.document_type === DocumentType.TaxDocument
        ? t("detail.taxDocumentTitle")
        : inv.document_type === DocumentType.Correction
          ? t("detail.correctionTitle")
          : t("detail.title");
  const sourceProforma = inv.proforma_id
    ? inv.related.find((r) => r.id === inv.proforma_id)
    : undefined;
  const payToday = () => {
    if (foreignAccountOf(paymentAccounts, inv.bank_account_id)) {
      setDialog(DocumentDialog.Payment);
      return;
    }
    const issued = issuesDocument(inv.proforma_followup, true);
    if (issueWarning && issued) {
      confirm({
        title: t("detail.confirmPayToday.title", { context: issued }),
        description: issueWarning,
        confirm: t("detail.confirmPayToday.confirm"),
        onConfirm: () => post(`${path}/paid`),
      });
      return;
    }
    post(`${path}/paid`);
  };
  const openEmail = () => {
    setEmailKind(can.email_kind ?? undefined);
    setDialog(DocumentDialog.Email);
  };
  const emailLabel =
    can.email_kind === EmailKind.Reminder
      ? t("detail.actions.reminderEmail")
      : can.email_kind === EmailKind.DueDateReminder
        ? t("detail.actions.remindEmail")
        : t("detail.actions.sendEmail");

  return (
    <DocumentDesk
      party={inv.client.name}
      kind={ListKind.Invoices}
      amount={inv.payable}
      currency={inv.currency}
      balance={!deleted && !inv.draft && can.record_payment ? inv.remaining : undefined}
      paid={inv.display_status === DisplayStatus.Paid}
      title={
        <>
          {inv.draft ? t("detail.draftTitle") : title}{" "}
          <span className="inline-block">{inv.number}</span>
        </>
      }
      summary={
        !inv.draft && (
          <dl className="grid grid-cols-2 gap-3 text-sm">
            <div>
              <dt>{t("detail.meta.issued")}</dt>
              <dd className="mt-1 font-semibold">{date(inv.issued_on)}</dd>
            </div>
            <div>
              <dt>{t("detail.meta.due")}</dt>
              <dd className="mt-1 font-semibold">
                {date(inv.due_on)}
                {inv.days_until_due !== null && inv.days_until_due >= 0 && (
                  <span className="block text-xs font-normal">
                    {inv.days_until_due === 0
                      ? t("detail.dueToday")
                      : t("detail.dueIn", {
                          days: tc("count.days", { count: inv.days_until_due }),
                        })}
                  </span>
                )}
              </dd>
            </div>
          </dl>
        )
      }
      actions={
        deleted ? (
          <TrashAlert
            message={t(can.restore ? "detail.inTrash" : "detail.reissueFromPayment")}
            restore={can.restore ? t("trash.restore") : undefined}
            href={`/trashed-invoices/${inv.id}`}
          />
        ) : (
          <ActionTiles>
            {can.email && (
              <ActionTile
                primary={
                  !can.record_payment || (!inv.sent_at && inv.display_status === DisplayStatus.Open)
                }
                icon={<SendIcon />}
                label={emailLabel}
                onClick={openEmail}
              />
            )}
            {can.record_payment && (
              <ActionTile
                primary={!can.email || !!inv.sent_at || inv.display_status !== DisplayStatus.Open}
                icon={<WalletIcon />}
                label={t("detail.actions.recordPayment")}
                onClick={() => setDialog(DocumentDialog.Payment)}
              />
            )}

            {!inv.draft && (
              <ActionTileAnchor
                icon={<FileTextIcon />}
                label={t("detail.actions.webInvoice")}
                href={webInvoicePath(inv)}
                target="_blank"
                rel="noreferrer"
              />
            )}
            <ActionTileAnchor
              icon={<FileDownIcon />}
              label={t("detail.actions.pdf")}
              href={invoicePdfUrl(inv.id, true)}
            />
            {can.edit && (
              <ActionTileLink
                icon={<PencilIcon />}
                label={tc("actions.edit")}
                href={`${path}/edit`}
              />
            )}
            <ActionMenu label={tc("actions.more")}>
              <DropdownMenuContent align="end" className="w-72">
                <DropdownMenuGroup>
                  {(can.lock || can.unlock) && (
                    <DropdownMenuItem
                      onClick={() => (locked ? remove(`${path}/lock`) : post(`${path}/lock`))}
                    >
                      {locked ? <LockOpenIcon /> : <LockIcon />}
                      {locked ? t("detail.actions.unlock") : t("detail.actions.lock")}
                    </DropdownMenuItem>
                  )}
                  <DropdownMenuItem onClick={() => router.post(`${path}/duplicates`)}>
                    <CopyIcon />
                    {tc("actions.duplicate")}
                  </DropdownMenuItem>
                  {can.unpay && (
                    <DropdownMenuItem onClick={() => remove(`${path}/paid`)}>
                      <Undo2Icon />
                      {t("detail.actions.unpay")}
                    </DropdownMenuItem>
                  )}
                  {can.pay && (
                    <DropdownMenuItem onClick={payToday}>
                      <CircleCheckIcon />
                      {t("detail.actions.payToday")}
                    </DropdownMenuItem>
                  )}
                  {can.correct && (
                    <DropdownMenuItem
                      render={<Link href={`/invoices/create?correction_of=${inv.id}`} />}
                    >
                      <FileTextIcon />
                      {t("detail.actions.correction")}
                    </DropdownMenuItem>
                  )}
                  {can.undo_cancel && (
                    <DropdownMenuItem onClick={() => remove(`${path}/cancellation`)}>
                      <Undo2Icon />
                      {t("detail.actions.undoCancel")}
                    </DropdownMenuItem>
                  )}
                  {can.cancel && (
                    <DropdownMenuItem
                      onClick={() => {
                        let refundedAt = "";
                        confirm({
                          title: t("detail.confirmCancel.title"),
                          description: (
                            <>
                              {t("detail.confirmCancel.description")}
                              {inv.eet_sale && inv.eet_sale.status !== EetSaleStatus.Rejected && (
                                <label className="mt-3 block text-left">
                                  {t("detail.confirmCancel.refundedAt")}
                                  <Input
                                    className="mt-1"
                                    placeholder="2027-01-15T10:00:00+01:00"
                                    onChange={(event) => {
                                      refundedAt = event.target.value.trim();
                                    }}
                                  />
                                </label>
                              )}
                            </>
                          ),
                          confirm: t("detail.confirmCancel.confirm"),
                          onConfirm: () =>
                            router.post(
                              `${path}/cancellation`,
                              refundedAt ? { refunded_at: refundedAt } : {},
                              { preserveScroll: true },
                            ),
                        });
                      }}
                    >
                      <BanIcon />
                      {t("detail.actions.cancel")}
                    </DropdownMenuItem>
                  )}
                  {!inv.draft &&
                    !eInvoiceBlocked &&
                    invoiceFormats.map((format) => (
                      <DropdownMenuItem
                        key={format}
                        onClick={() =>
                          void downloadExport(
                            `${path}/exports/${format}`,
                            invoiceFormatLabel(format),
                          ).then((found) => found && setRefusal(found))
                        }
                      >
                        <FileDownIcon />
                        {t("detail.actions.eInvoice", { format: invoiceFormatLabel(format) })}
                      </DropdownMenuItem>
                    ))}
                  <DropdownMenuItem render={<Link href={`/generators/create?from=${inv.id}`} />}>
                    <FileTextIcon />
                    {t("detail.actions.createTemplate")}
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    render={<Link href={`/generators/create?from=${inv.id}&recurring=true`} />}
                  >
                    <RepeatIcon />
                    {t("detail.actions.createRecurring")}
                  </DropdownMenuItem>
                  {can.undo_uncollectible && (
                    <DropdownMenuItem onClick={() => remove(`${path}/uncollectible`)}>
                      <Undo2Icon />
                      {t("detail.actions.undoUncollectible")}
                    </DropdownMenuItem>
                  )}
                  {can.uncollectible && (
                    <DropdownMenuItem onClick={() => post(`${path}/uncollectible`)}>
                      <XIcon />
                      {t("detail.actions.markUncollectible")}
                    </DropdownMenuItem>
                  )}
                </DropdownMenuGroup>
                {eInvoiceNote && (
                  <>
                    <DropdownMenuSeparator />
                    <DropdownMenuGroup>
                      <DropdownMenuLabel variant="note">{eInvoiceNote}</DropdownMenuLabel>
                      {invoiceFormats.map((format) => (
                        <DropdownMenuItem key={format} disabled>
                          <FileDownIcon />
                          {t("detail.actions.eInvoice", { format: invoiceFormatLabel(format) })}
                        </DropdownMenuItem>
                      ))}
                      {eInvoiceNext.action && (
                        <DropdownMenuItem render={<Link href="/settings/company" />}>
                          <SettingsIcon />
                          {eInvoiceNext.action}
                        </DropdownMenuItem>
                      )}
                    </DropdownMenuGroup>
                  </>
                )}
                {can.delete && (
                  <>
                    <DropdownMenuSeparator />
                    <DropdownMenuGroup>
                      <DropdownMenuItem variant="destructive" onClick={() => router.delete(path)}>
                        <Trash2Icon />
                        {t("detail.actions.delete")}
                      </DropdownMenuItem>
                    </DropdownMenuGroup>
                  </>
                )}
              </DropdownMenuContent>
            </ActionMenu>
          </ActionTiles>
        )
      }
      status={
        <>
          <div className="mt-2 flex flex-wrap items-center gap-2 text-sm">
            <span className="text-lg leading-none">{flag(inv.client.country)}</span>
            <StatusBadge inv={inv} />
            {inv.sent_at &&
              inv.display_status !== DisplayStatus.Paid &&
              inv.display_status !== DisplayStatus.Cancelled && (
                <Badge variant="outline">{t("detail.sent")}</Badge>
              )}
            {inv.viewed_at && (
              <Badge variant="outline">
                <EyeIcon data-icon="inline-start" />
                {t("detail.viewed")}
              </Badge>
            )}
            {locked && (
              <Badge variant="outline">
                <LockIcon data-icon="inline-start" />
                {t("detail.locked")}
              </Badge>
            )}
            {supports({ fiscalization: Fiscalization.Eet }) && inv.eet_sale && (
              <InvoiceEetStatus sale={inv.eet_sale} />
            )}
          </div>
        </>
      }
    >
      {confirmDialog}
      {refusal && (
        <EInvoiceRefusal refusal={refusal} invoice={inv} onClose={() => setRefusal(null)} />
      )}
      {dialog === DocumentDialog.Payment && can.record_payment && (
        <InvoicePaymentDialog
          invoice={inv}
          accounts={paymentAccounts}
          followups={proformaFollowups}
          emailDefaults={paymentEmailDefaults}
          onClose={closeDialog}
        />
      )}
      {dialog === DocumentDialog.Email && can.email && (
        <DocumentEmailDialog
          path={path}
          document={{ ...inv, client_name: inv.client.name }}
          kind={emailKind}
          canMarkAsSent
          onClose={closeDialog}
        />
      )}

      <div className={cn(inner, "pt-6 md:mb-8")}>
        <section>
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h3 className="flex min-w-0 items-center gap-2.5 text-xl">
              <Initials name={inv.client.name} />
              {inv.contact_id ? (
                <Link href={`/contacts/${inv.contact_id}`}>{inv.client.name}</Link>
              ) : (
                inv.client.name || "—"
              )}
            </h3>
            <Button
              variant="outline"
              size="icon-sm"
              className="md:hidden"
              aria-expanded={addressOpen}
              aria-label={t("detail.address")}
              onClick={() => setAddressOpen((o) => !o)}
            >
              <ChevronDownIcon
                className={cn("transition-transform", addressOpen && "rotate-180")}
              />
            </Button>
            <DocumentTags
              key={inv.tags.map((tag) => tag.id).join()}
              title={tt("onInvoice")}
              tags={inv.tags}
              all={tags}
              list={TagList.Invoices}
              url={`${path}/tags`}
            />
          </div>
          <div className="mt-4 mb-5 grid gap-x-7 text-sm md:grid-cols-2">
            <div
              className={cn(
                "min-w-0 wrap-anywhere md:block md:row-span-2",
                !addressOpen && "hidden",
              )}
            >
              <ClientAddress client={inv.client} />
            </div>
            <div className="min-w-0">
              {inv.draft && <MetaRow label={t("detail.meta.issued")} value={date(inv.issued_on)} />}
              {vatPayer && (
                <MetaRow
                  label={t("detail.meta.taxable")}
                  value={date(inv.taxable_fulfillment_due)}
                />
              )}
              {inv.draft && <MetaRow label={t("detail.meta.due")} value={date(inv.due_on)} />}
              {inv.paid_on && (
                <MetaRow
                  label={
                    inv.document_type === DocumentType.TaxDocument
                      ? t("detail.meta.paymentReceived")
                      : t("detail.meta.paid")
                  }
                  value={date(inv.paid_on)}
                />
              )}

              <MetaRow label={reference.label} value={inv.payment_reference ?? ""} />
              <MetaRow
                label={t("detail.meta.issuedBy")}
                value={inv.supplier.full_name || inv.supplier.name}
                hint={t("detail.meta.issuedByHint")}
              />
              {inv.proforma_followup && (
                <MetaRow
                  label={t("detail.meta.followup")}
                  value={t(`followup.${inv.proforma_followup}`)}
                />
              )}
              {inv.estimate_id && (
                <div className="mb-1">
                  <Link href={`/estimates/${inv.estimate_id}`}>{t("detail.fromEstimate")}</Link>
                </div>
              )}
              {sourceProforma && (
                <div className="mb-1">
                  <Link href={`/invoices/${sourceProforma.id}`}>
                    {t("detail.fromProforma", { number: sourceProforma.number })}
                  </Link>
                </div>
              )}
            </div>
            <div className="min-w-0">
              <MetaRow
                label={t("detail.meta.payment")}
                value={
                  inv.payment_method === PaymentMethod.Custom
                    ? (inv.custom_payment_method ?? "")
                    : paymentMethodLabel(inv.payment_method)
                }
              />
              {inv.bank_account_number && (
                <MetaRow label={t("detail.meta.account")} value={inv.bank_account_number} />
              )}
              {inv.order_number && (
                <MetaRow label={t("detail.meta.order")} value={inv.order_number} />
              )}
            </div>
          </div>
        </section>

        {inv.note && (
          <p className="mb-2 text-sm text-muted-foreground italic">
            {inv.document_type === DocumentType.Correction && (
              <strong className="not-italic">{t("correction.reason")}: </strong>
            )}
            {inv.note}
          </p>
        )}

        <Table variant="receipt" className="mb-4">
          <TableHeader>
            <TableRow>
              {detailed && (
                <TableHead variant="document" className="w-20">
                  {t("detail.table.quantity")}
                </TableHead>
              )}
              <TableHead />
              {detailed && (
                <TableHead variant="document" className="text-right">
                  {t("detail.table.unitPrice")}
                </TableHead>
              )}
              {vatPayer && (
                <TableHead variant="document" className="text-right">
                  {t("detail.table.vat")}
                </TableHead>
              )}
              <TableHead variant="document" className="w-36 text-right">
                {vatPayer ? t("detail.table.totalWithoutVat") : t("detail.table.price")}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {inv.lines.map((l, i) => {
              const summary = inv.line_summaries[i];
              return (
                <TableRow key={i}>
                  {detailed && (
                    <TableCell caption={t("detail.table.quantity")} className="align-top">
                      {number(l.quantity, 3)} {l.unit_name}
                    </TableCell>
                  )}
                  <TableCell entry="title" className="align-top whitespace-pre-wrap">
                    {l.name}
                  </TableCell>
                  {detailed && (
                    <TableCell
                      caption={t("detail.table.unitPrice")}
                      className="text-right align-top"
                    >
                      {summary &&
                        money(summary.net_unit_price, inv.currency, { maximumFractionDigits: 6 })}
                    </TableCell>
                  )}
                  {vatPayer && (
                    <TableCell caption={t("detail.table.vat")} className="text-right align-top">
                      {l.vat_rate} %
                    </TableCell>
                  )}
                  <TableCell
                    entry="amount"
                    caption={vatPayer ? t("detail.table.totalWithoutVat") : t("detail.table.price")}
                    className="text-right align-top"
                  >
                    {summary && money(summary.base, inv.currency)}
                  </TableCell>
                </TableRow>
              );
            })}
          </TableBody>
        </Table>

        <section className="ml-auto flex w-full max-w-md flex-col gap-2 text-sm">
          {vatPayer && <VatSummary rows={inv.vat_rows} currency={inv.currency} />}
          {supplyNote && (
            <p className="text-right font-medium">
              {tc(supplyNote.title)} · {tc(supplyNote.detail)}
            </p>
          )}
          {!isZero(inv.rounding) && (
            <div className="flex justify-between">
              <span className="text-xs text-muted-foreground uppercase">
                {t("detail.rounding")}
              </span>
              <span>{money(inv.rounding, inv.currency)}</span>
            </div>
          )}
          {inv.document_type === DocumentType.Proforma && vatPayer && (
            <p className="text-right text-xs text-muted-foreground">{t("detail.proformaNote")}</p>
          )}
          {inv.advances.length > 0 && (
            <>
              <div className="flex justify-between">
                <span className="text-muted-foreground">{t("detail.total")}</span>
                <span className="tabular-nums">{money(inv.total, inv.currency)}</span>
              </div>
              <div className="text-xs text-muted-foreground uppercase">{t("form.advances")}</div>
              {inv.advances.map((a) => (
                <div key={a.invoice_id} className="flex justify-between gap-4">
                  <Link href={`/invoices/${a.invoice_id}`}>
                    {advanceLabel(t, a, reference.short)}
                  </Link>
                  <span className="tabular-nums">−{money(a.total, inv.currency)}</span>
                </div>
              ))}
              {inv.vat_rows_after_advances && (
                <VatSummary rows={inv.vat_rows_after_advances} currency={inv.currency} />
              )}
              <div className="text-right text-xs text-muted-foreground uppercase">
                {t("form.payable")}
              </div>
            </>
          )}
          <div className="mt-1 flex justify-end border-t-2 border-foreground pt-3">
            <span className="font-heading text-3xl font-bold tracking-tight tabular-nums">
              {money(inv.payable, inv.currency)}
            </span>
          </div>
          <LocalCurrencyTotal document={inv} text={(values) => t("detail.exchange", values)} />
        </section>

        {inv.correction_summary && (
          <div className="mt-8 flex justify-end">
            <CorrectionSummaryTable summary={inv.correction_summary} currency={inv.currency} />
          </div>
        )}

        {inv.payments.length > 0 && (
          <section className="mt-8">
            <h2 className="mb-2 text-lg">{t("detail.payments.title")}</h2>
            <Table variant="receipt">
              <TableHeader>
                <TableRow>
                  {[
                    t("detail.payments.paidOn"),
                    t("detail.payments.taxDocumentColumn"),
                    reference.label,
                    t("detail.payments.bankAccount"),
                  ].map((h) => (
                    <TableHead key={h} variant="document">
                      {h}
                    </TableHead>
                  ))}
                  <TableHead variant="document" className="text-right">
                    {t("detail.payments.amount")}
                  </TableHead>
                  <TableHead className="w-10" />
                </TableRow>
              </TableHeader>
              <TableBody>
                {inv.payments.map((p) => (
                  <TableRow key={p.id} variant="payment">
                    <TableCell caption={t("detail.payments.paidOn")}>{date(p.paid_on)}</TableCell>
                    <TableCell>
                      {p.tax_document_id && (
                        <Link href={`/invoices/${p.tax_document_id}`}>
                          {t("detail.payments.taxDocument", {
                            number:
                              inv.related.find((r) => r.id === p.tax_document_id)?.number ?? "",
                          })}
                        </Link>
                      )}
                      {p.unspecified_advance && t("payment.unspecifiedAdvance")}
                      {p.can_issue_tax_document && (
                        <Button
                          variant="link"
                          size="inline"
                          onClick={() =>
                            confirm({
                              title: t("detail.payments.confirmIssue", {
                                amount: money(p.amount, inv.currency),
                                date: date(p.paid_on),
                              }),
                              description: issueWarning,
                              confirm: t("detail.payments.issue"),
                              onConfirm: () => router.post(`${path}/payments/${p.id}/tax-document`),
                            })
                          }
                        >
                          {t("detail.payments.issue")}
                        </Button>
                      )}
                    </TableCell>

                    <TableCell tone="muted">
                      {reference.automatic && p.payment_reference
                        ? t("detail.payments.vs", { vs: p.payment_reference })
                        : p.payment_reference}
                    </TableCell>
                    <TableCell caption={t("detail.payments.bankAccount")} tone="muted">
                      {p.bank_account_name}
                    </TableCell>
                    <TableCell
                      entry="amount"
                      caption={t("detail.payments.amount")}
                      className="text-right"
                    >
                      {money(p.amount, inv.currency)}
                    </TableCell>
                    <TableCell entry="action">
                      {p.can_remove && (
                        <Button
                          variant="ghost"
                          size="icon-sm"
                          aria-label={t("detail.payments.delete")}
                          onClick={() =>
                            confirm({
                              title: t("detail.payments.confirmDeleteTitle"),
                              confirm: tc("actions.delete"),
                              destructive: true,
                              onConfirm: () => remove(`${path}/payments/${p.id}`),
                            })
                          }
                        >
                          <Trash2Icon />
                        </Button>
                      )}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
            <dl className="mt-2 ml-auto flex max-w-xs flex-col gap-1 text-sm">
              <div className="flex justify-between gap-4">
                <dt className="text-muted-foreground">{t("detail.payments.paidTotal")}</dt>
                <dd className="tabular-nums">{money(inv.paid_amount, inv.currency)}</dd>
              </div>
              {isPositive(inv.remaining) && (
                <div className="flex justify-between gap-4">
                  <dt className="text-muted-foreground">{t("detail.payments.left")}</dt>
                  <dd className="font-bold tabular-nums">{money(inv.remaining, inv.currency)}</dd>
                </div>
              )}
              {isPositive(inv.overpayment) && (
                <div className="flex justify-between gap-4">
                  <dt className="text-muted-foreground">{t("detail.payments.overpayment")}</dt>
                  <dd className="font-bold tabular-nums">{money(inv.overpayment, inv.currency)}</dd>
                </div>
              )}
            </dl>
          </section>
        )}
      </div>

      {inv.related.length > 0 && (
        <>
          <Separator />
          <section id="related" className={cn(inner, "py-6")}>
            <h2 className="mb-2 text-lg">{t("detail.related")}</h2>
            <ul className="border-y">
              {inv.related.map((r) => (
                <li key={r.id} className="flex items-center gap-4 border-b py-2 last:border-b-0">
                  <span className="w-48 text-muted-foreground">
                    {t(`documentType.${r.document_type}`)}
                  </span>
                  <Link href={`/invoices/${r.id}`} className="flex-1">
                    {r.number ?? tc("status.draft")}
                  </Link>
                  <span className="text-muted-foreground">{date(r.issued_on)}</span>
                  <span className="w-24 text-right">{statusLabel(r.display_status)}</span>
                  <span className="w-32 text-right tabular-nums">{money(r.total, r.currency)}</span>
                </li>
              ))}
            </ul>
          </section>
        </>
      )}

      {(inv.attachments.length > 0 || !locked) && !deleted && (
        <>
          <Separator />
          <DocumentAttachments
            title={tc("attachments.forClient")}
            files={inv.attachments}
            locked={locked}
            url={`${path}/attachments`}
          />
        </>
      )}
      <Separator />
      <div className="flex flex-col flex-wrap md:flex-row">
        {inv.private_note && <PrivateNoteView note={inv.private_note} />}
        <section className="w-full px-2 py-6 md:px-8 lg:w-1/2 lg:py-8">
          <h2 className="flex items-center gap-2 text-lg">
            <PrinterIcon className="size-6 text-muted-foreground" strokeWidth={1.5} />
            {t("detail.printouts")}
          </h2>
          <ul className="mt-2 flex flex-wrap gap-x-4 gap-y-2">
            <li>
              <a href={invoicePdfUrl(inv.id)} target="_blank" rel="noreferrer">
                {t("detail.pdfInvoice")}
              </a>
            </li>
            {!inv.draft && (
              <li>
                <a href={webInvoicePath(inv)} target="_blank" rel="noreferrer">
                  {t("detail.webInvoiceForClient")}
                </a>
              </li>
            )}
            {!inv.draft && <InvoicePrintoutLinks invoice={inv} cashReceipt={cashReceipt} />}
          </ul>
        </section>
      </div>

      <DocumentEvents title={t("detail.events")} events={events} />
    </DocumentDesk>
  );
}
