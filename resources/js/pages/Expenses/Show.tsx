import { sameAmount, isPositive, isZero } from "@/lib/amount";
import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { DocumentDesk } from "@/features/documents/components/document-desk";
import { ExpenseBalance } from "@/features/expenses/components/expense-balance";
import { ExpenseVatNotes } from "@/features/vat-reporting/components/expense-vat-fields";
import { ListKind } from "@/types/lists";
import { Link, router } from "@inertiajs/react";
import {
  CircleCheckIcon,
  CopyIcon,
  EllipsisIcon,
  FilePenIcon,
  LockIcon,
  LockOpenIcon,
  PencilIcon,
  PrinterIcon,
  RepeatIcon,
  Trash2Icon,
  Undo2Icon,
  XIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { useDocumentDialog } from "@/components/common/document-dialog";
import { DocumentDialog } from "@/types/documents";
import { PrivateNoteView } from "@/components/common/private-note";
import { VatSummary } from "@/components/common/vat-summary";
import { inner } from "@/components/layout/page";
import { Alert, AlertAction, AlertDescription } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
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
import { DocumentEvents } from "@/features/documents/components/document-details";
import { TrashAlert } from "@/features/documents/components/document-header";
import { ExpensePaymentDialog } from "@/features/expenses/components/expense-payment-dialog";
import { expenseEInvoiceUrl } from "@/features/expenses/lib/urls";
import { DocumentAttachments } from "@/features/files/components/document-attachments";
import { DocumentTags } from "@/features/tags/components/document-tags";
import { date, money, number } from "@/lib/format";
import { paymentMethodLabel } from "@/lib/labels";
import { cn } from "cn";
import type { CashVoucher } from "@/types/documents";
import { ExpensePrintoutLinks } from "@/features/printouts/components/printout-links";
import type { EventView } from "@/types/events";
import type { ExpenseDetail } from "@/types/expenses";
import type { TagRef } from "@/types/tags";
import { ExpenseDisplayStatus } from "@/types/expenses";
import { ExpenseStatus } from "@/types/expenses";
import { TagList } from "@/features/tags/lib/tags";
import { PaymentMethod } from "@/types/documents";

interface Props {
  expense: ExpenseDetail;
  dialog: DocumentDialog | null;
  tags: TagRef[];
  events: EventView[];
  cashVoucher?: CashVoucher;
}

export default function Show({ expense: e, tags, events, cashVoucher, ...props }: Props) {
  const { t } = useTranslation("expenses");
  const localCurrency = useLocalCurrency();
  const { t: tc } = useTranslation();
  const reference = usePaymentReference();
  const { expenseFormat } = useAccess();
  const { t: tt } = useTranslation("tags");
  const [confirm, confirmDialog] = useConfirm();
  const path = `/expenses/${e.id}`;
  const { dialog, open: setDialog, close: closeDialog } = useDocumentDialog(props.dialog, path);
  const can = e.actions;
  const locked = !!e.locked_at;
  const deleted = !!e.deleted_at;
  const withVat = e.vat_rows.some((r) => !isZero(r.rate));

  return (
    <DocumentDesk
      party={e.supplier_name}
      kind={ListKind.Expenses}
      amount={e.total}
      currency={e.currency}
      balance={!deleted && !e.draft && can.record_payment ? e.remaining : undefined}
      paid={e.display_status === ExpenseDisplayStatus.Paid}
      title={e.draft ? t("draft.title") : t("detail.title", { number: e.number })}
      actions={
        deleted ? (
          <TrashAlert
            message={t("detail.inTrash")}
            restore={t("trash.restore")}
            href={`/trashed-expenses/${e.id}`}
          />
        ) : (
          <div className="grid gap-2">
            {e.status === ExpenseStatus.Paid
              ? can.unpay && (
                  <Button
                    variant="outline"
                    onClick={() =>
                      confirm({
                        title: t("detail.confirmUnpay"),
                        confirm: t("detail.yes"),
                        destructive: true,
                        onConfirm: () => router.delete(`${path}/paid`, { preserveScroll: true }),
                      })
                    }
                  >
                    <Undo2Icon data-icon="inline-start" />
                    {t("detail.markUnpaid")}
                  </Button>
                )
              : can.record_payment && (
                  <Button variant="secondary" onClick={() => setDialog(DocumentDialog.Payment)}>
                    <CircleCheckIcon data-icon="inline-start" />
                    {t("detail.recordPayment")}
                  </Button>
                )}
            {(can.lock || can.unlock) && (
              <Button
                variant="outline"
                onClick={() =>
                  locked
                    ? router.delete(`${path}/lock`, { preserveScroll: true })
                    : router.post(`${path}/lock`, {}, { preserveScroll: true })
                }
              >
                {locked ? (
                  <LockOpenIcon data-icon="inline-start" />
                ) : (
                  <LockIcon data-icon="inline-start" />
                )}
                {locked ? t("detail.unlock") : t("detail.lock")}
              </Button>
            )}
            {can.edit && (
              <ButtonLink variant="outline" href={`${path}/edit`}>
                <PencilIcon data-icon="inline-start" />
                {tc("actions.edit")}
              </ButtonLink>
            )}
            <DropdownMenu>
              <DropdownMenuTrigger render={<Button variant="outline" />}>
                <EllipsisIcon data-icon="inline-start" />
                {t("detail.more")}
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuGroup>
                  <DropdownMenuItem
                    render={<Link href={`/expenses/create?duplicate_of=${e.id}`} />}
                  >
                    <CopyIcon />
                    {t("detail.duplicate")}
                  </DropdownMenuItem>
                  <DropdownMenuItem
                    render={<Link href={`/expense-generators/create?from_expense=${e.id}`} />}
                  >
                    <RepeatIcon />
                    {t("detail.createRecurring")}
                  </DropdownMenuItem>
                </DropdownMenuGroup>
                {can.delete && (
                  <>
                    <DropdownMenuSeparator />
                    <DropdownMenuGroup>
                      <DropdownMenuItem variant="destructive" onClick={() => router.delete(path)}>
                        <Trash2Icon />
                        {t("detail.delete")}
                      </DropdownMenuItem>
                    </DropdownMenuGroup>
                  </>
                )}
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        )
      }
      status={
        <>
          <div className="mt-2">
            {e.display_status === ExpenseDisplayStatus.Paid ? (
              <Badge variant="success">{t("detail.paidOn", { date: date(e.paid_on) })}</Badge>
            ) : e.display_status === ExpenseDisplayStatus.Overdue ? (
              <Badge variant="destructive">{t("status.overdue")}</Badge>
            ) : (
              <Badge variant="muted">{t("status.unpaid")}</Badge>
            )}
            {locked && (
              <Badge variant="outline" className="ml-2">
                <LockIcon data-icon="inline-start" />
                {t("detail.locked")}
              </Badge>
            )}
            {e.tax_deductible && (
              <Badge variant="outline" className="ml-2">
                {t("fields.taxDeductible")}
              </Badge>
            )}
          </div>
          {(e.income_tax_cost != null || e.vat_car_limit) && (
            <p className="mt-2 text-sm text-muted-foreground">
              {t("fields.incomeTaxCost")} ·{" "}
              {money(e.vat_car_limit ? "0" : (e.income_tax_cost ?? "0"), localCurrency)}
            </p>
          )}
          {e.original_number && (
            <p className="mt-2 text-sm text-muted-foreground">
              {t("detail.originalNumber", { number: e.original_number })}
            </p>
          )}
        </>
      }
    >
      {confirmDialog}
      {dialog === DocumentDialog.Payment && can.record_payment && (
        <ExpensePaymentDialog expense={e} accounts={e.payment_accounts} onClose={closeDialog} />
      )}

      {e.draft && !deleted && (
        <div className={cn(inner, "pt-6")}>
          <Alert>
            <AlertDescription>
              {t("draft.banner")}
              {e.generator_id && (
                <>
                  {" "}
                  <Link href={`/expense-generators/${e.generator_id}`}>
                    {t("draft.fromRecurring")}
                  </Link>
                </>
              )}
            </AlertDescription>
            {can.edit && (
              <AlertAction>
                <ButtonLink variant="secondary" size="sm" href={`${path}/edit`}>
                  <FilePenIcon data-icon="inline-start" />
                  {t("draft.edit")}
                </ButtonLink>
              </AlertAction>
            )}
          </Alert>
        </div>
      )}
      <div className={cn(inner, "pt-6")}>
        <DocumentTags
          key={e.tags.map((tag) => tag.id).join()}
          title={tt("onExpense")}
          tags={e.tags}
          all={tags}
          list={TagList.Expenses}
          url={`${path}/tags`}
        />
      </div>
      <div className={cn(inner, "grid gap-6 py-6 md:grid-cols-2")}>
        <div>
          <h3 className="text-lg">
            {e.contact_id ? (
              <Link href={`/contacts/${e.contact_id}`}>{e.supplier_name}</Link>
            ) : (
              e.supplier_name || "—"
            )}
          </h3>
          {e.description && <p className="mt-1 text-muted-foreground">{e.description}</p>}
        </div>
        <div className="flex flex-col gap-1">
          {[
            [t("fields.issuedOn"), date(e.issued_on)],
            [t("fields.received"), date(e.received_on)],
            [t("fields.due"), date(e.due_on)],
            [t("fields.taxable"), date(e.taxable_fulfillment_due)],
            [t("fields.documentType"), t(`documentType.${e.document_type}`)],
            [t("detail.createdBy"), e.created_by_name],
            [reference.label, e.payment_reference],
            [
              t("fields.paymentMethod"),
              e.payment_method === PaymentMethod.Custom && e.custom_payment_method
                ? e.custom_payment_method
                : paymentMethodLabel(e.payment_method),
            ],
            [t("fields.bankAccountNumber"), e.bank_account_number ?? e.iban],
          ]
            .filter(([, v]) => v)
            .map(([k, v]) => (
              <div key={k} className="flex">
                <span className="w-44 text-muted-foreground">{k}</span>
                <span>{v}</span>
              </div>
            ))}
        </div>
      </div>
      <div className={cn(inner, "pb-8")}>
        <Table variant="receipt">
          <TableHeader>
            <TableRow>
              <TableHead variant="document">{t("detail.item")}</TableHead>
              {withVat && (
                <TableHead variant="document" className="text-right">
                  {tc("vat.rate")}
                </TableHead>
              )}
              <TableHead variant="document" className="text-right">
                {t("detail.price")}
              </TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {e.lines.map((l, i) => (
              <TableRow key={i}>
                <TableCell entry="title" className="whitespace-pre-wrap">
                  {(!sameAmount(l.quantity, "1") || l.unit_name) && (
                    <span className="mr-2 text-muted-foreground">
                      {number(l.quantity, 3)} {l.unit_name}
                    </span>
                  )}
                  {l.name}
                </TableCell>
                {withVat && (
                  <TableCell caption={tc("vat.rate")} className="text-right">
                    {l.vat_rate} %
                  </TableCell>
                )}
                <TableCell entry="amount" caption={t("detail.price")} className="text-right">
                  {money(e.line_summaries[i]?.base ?? "0", e.currency)}
                </TableCell>
              </TableRow>
            ))}
          </TableBody>
        </Table>
        {withVat && (
          <VatSummary rows={e.vat_rows} currency={e.currency} className="mt-4 ml-auto max-w-md" />
        )}
        <ExpenseVatNotes values={e} />
        <div className="mt-4 ml-auto max-w-48 border-t-2 border-primary pt-2 text-right text-2xl tabular-nums">
          {money(e.total, e.currency)}
        </div>
      </div>
      {e.payments.length > 0 && (
        <div className={cn(inner, "pb-8")}>
          <h2 className="mb-2 text-sm tracking-wide uppercase">{t("detail.payments")}</h2>
          <Table variant="receipt">
            <TableHeader>
              <TableRow>
                <TableHead>{t("detail.paymentDate")}</TableHead>
                <TableHead>{reference.label}</TableHead>
                <TableHead>{t("detail.paymentAccount")}</TableHead>
                <TableHead className="text-right">{t("detail.paymentAmount")}</TableHead>
                <TableHead className="w-10" />
              </TableRow>
            </TableHeader>
            <TableBody>
              {e.payments.map((p) => (
                <TableRow key={p.id} variant="payment">
                  <TableCell caption={t("detail.paymentDate")}>{date(p.paid_on)}</TableCell>

                  <TableCell caption={reference.label}>{p.payment_reference}</TableCell>
                  <TableCell caption={t("detail.paymentAccount")}>
                    {p.bank_account_name ?? "—"}
                  </TableCell>
                  <TableCell
                    entry="amount"
                    caption={t("detail.paymentAmount")}
                    className="text-right"
                  >
                    {money(p.amount, e.currency)}
                  </TableCell>
                  <TableCell entry="action">
                    {!deleted && (
                      <Button
                        variant="ghost"
                        size="icon-sm"
                        aria-label={t("detail.deletePayment")}
                        onClick={() =>
                          router.delete(`${path}/payments/${p.id}`, { preserveScroll: true })
                        }
                      >
                        <XIcon />
                      </Button>
                    )}
                  </TableCell>
                </TableRow>
              ))}
              <TableRow>
                <TableCell colSpan={3} tone="muted" className="text-right">
                  {t("detail.actuallyPaid")}
                </TableCell>
                <TableCell entry="amount" className="text-right">
                  <strong className="font-medium">{money(e.paid_amount, e.currency)}</strong>
                </TableCell>
                <TableCell />
              </TableRow>
            </TableBody>
          </Table>
          {isPositive(e.remaining) && e.status !== ExpenseStatus.Paid && (
            <p className="mt-2 text-right text-sm text-muted-foreground">
              <ExpenseBalance expense={e} />
            </p>
          )}
        </div>
      )}
      {!deleted && (
        <>
          <Separator />
          <DocumentAttachments
            title={tc("attachments.label")}
            files={e.attachments}
            locked={locked}
            url={`${path}/attachments`}
          />
        </>
      )}
      <Separator />
      <div className="flex flex-col flex-wrap md:flex-row">
        {e.private_note && <PrivateNoteView note={e.private_note} />}
        <section className={cn(inner, "w-full py-5 lg:w-1/2")}>
          <h2 className="flex items-center gap-2 text-lg">
            <PrinterIcon className="size-6 text-muted-foreground" strokeWidth={1.5} />
            {t("detail.printouts")}
          </h2>
          <ul className="mt-2 flex flex-wrap gap-x-4 gap-y-2">
            <ExpensePrintoutLinks expense={e} cashVoucher={cashVoucher} />
            {expenseFormat && (
              <li>
                <a
                  href={expenseEInvoiceUrl(e.id)}
                  title={t("detail.isdocHint", { format: expenseFormat })}
                >
                  {expenseFormat}
                </a>
              </li>
            )}
          </ul>
        </section>
      </div>
      <DocumentEvents title={t("detail.events")} events={events} />
    </DocumentDesk>
  );
}
