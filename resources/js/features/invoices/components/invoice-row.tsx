import { isZero } from "@/lib/amount";
import { Initials } from "@/components/common/initials";
import { DocumentStatus } from "@/features/documents/components/document-status";
import { EetStatusIcon } from "@/features/fiscalization/eet/components/eet-status";
import { LIST_COL, LIST_ROW_CELL, LIST_ROW_SELECTED } from "@/features/lists/lib/list-columns";
import { Fiscalization, Section } from "@/types/shared";
import { DisplayStatus } from "@/types/invoices";
import { memo } from "react";
import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import {
  CopyIcon,
  EllipsisIcon,
  ExternalLinkIcon,
  EyeIcon,
  LockIcon,
  LockOpenIcon,
  MailIcon,
  PencilIcon,
  WalletIcon,
} from "@/components/icons";

import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { DocumentDialog } from "@/types/documents";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, shortDate } from "@/lib/format";
import { statusLabel } from "@/lib/labels";
import { cn } from "cn";
import { invoicePdfUrl, webInvoicePath } from "@/features/invoices/lib/urls";
import { TagChips } from "@/features/tags/components/tag-chip";
import type { InvoiceListItem } from "@/types/invoices";
import { DocumentType } from "@/types/invoices";
import { EmailKind } from "@/types/emails";
import { TagList } from "@/features/tags/lib/tags";

export function PaymentProgress({ i }: { i: InvoiceListItem }) {
  const { t } = useTranslation("invoices");
  if (!i.partially_paid) return null;
  const paid = money(i.paid_amount, i.currency);
  const left = money(i.remaining, i.currency);
  return (
    <div className="flex-none">
      <Tooltip>
        <TooltipTrigger
          render={
            <span
              role="img"
              aria-label={t("row.paymentProgress", { paid, left })}
              className="block size-5 rounded-full border border-primary bg-(image:--progress)"
              style={
                {
                  "--progress": `conic-gradient(var(--color-primary) ${i.paid_percent}%, transparent 0)`,
                } as React.CSSProperties
              }
            />
          }
        />
        <TooltipContent>
          <dl className="grid w-64 grid-cols-2 gap-x-4 text-left">
            <dt className="text-xs uppercase opacity-70">{t("row.paid")}</dt>
            <dt className="text-xs uppercase opacity-70">{t("row.left")}</dt>
            <dd>{paid}</dd>
            <dd>{left}</dd>
          </dl>
        </TooltipContent>
      </Tooltip>
    </div>
  );
}

export function AmountCell({ i }: { i: InvoiceListItem }) {
  const { t } = useTranslation("invoices");
  const localCurrency = useLocalCurrency(i.currency);
  const foreign = i.currency !== localCurrency;
  const withVat = !foreign && !isZero(i.vat_total);
  const shown = withVat ? money(i.subtotal, i.currency) : money(i.total, i.currency);
  if (!foreign && !withVat) {
    return <div className="min-w-0 text-right tabular-nums wrap-anywhere md:w-29">{shown}</div>;
  }
  return (
    <div className="min-w-0 text-right tabular-nums wrap-anywhere md:w-29">
      <Tooltip>
        <TooltipTrigger render={<span />}>{shown}</TooltipTrigger>
        <TooltipContent>
          {foreign ? (
            money(i.total_local, localCurrency)
          ) : (
            <>
              {money(i.total, i.currency)}
              <span className="text-xs"> {t("row.withVat")}</span>
            </>
          )}
        </TooltipContent>
      </Tooltip>
    </div>
  );
}

function InvoiceMenuItems({ i }: { i: InvoiceListItem }) {
  const { t } = useTranslation("invoices");
  const { t: tc } = useTranslation();
  const can = i.actions;
  const kind = can.email_kind;
  const emailHref = `/invoices/${i.id}?dialog=${DocumentDialog.Email}${kind ? `&email_kind=${kind}` : ""}`;
  return (
    <DropdownMenuGroup>
      <div className="flex items-center">
        <DropdownMenuItem
          className="flex-1"
          render={<a href={webInvoicePath(i)} target="_blank" rel="noreferrer" />}
        >
          <ExternalLinkIcon />
          {t("row.webInvoice")}
        </DropdownMenuItem>
        <a
          href={invoicePdfUrl(i.id, true)}
          aria-label={t("row.downloadPdf")}
          className="mr-1 rounded-sm bg-muted px-2 py-1 text-xs text-muted-foreground hover:bg-accent"
        >
          PDF
        </a>
      </div>
      {can.email && (
        <DropdownMenuItem render={<Link href={emailHref} />}>
          <MailIcon />
          {kind === EmailKind.Reminder ? t("row.reminderEmail") : t("row.sendEmail")}
        </DropdownMenuItem>
      )}
      {can.record_payment && (
        <DropdownMenuItem
          render={<Link href={`/invoices/${i.id}?dialog=${DocumentDialog.Payment}`} />}
        >
          <WalletIcon />
          {t("row.recordPayment")}
        </DropdownMenuItem>
      )}
      {can.edit && (
        <DropdownMenuItem render={<Link href={`/invoices/${i.id}/edit`} />}>
          <PencilIcon />
          {tc("actions.edit")}
        </DropdownMenuItem>
      )}
      {i.document_type !== DocumentType.Correction && (
        <DropdownMenuItem onClick={() => router.post(`/invoices/${i.id}/duplicates`)}>
          <CopyIcon />
          {tc("actions.duplicate")}
        </DropdownMenuItem>
      )}
      {(can.lock || can.unlock) && (
        <DropdownMenuItem
          onClick={() =>
            can.unlock
              ? router.delete(`/invoices/${i.id}/lock`, { preserveScroll: true })
              : router.post(`/invoices/${i.id}/lock`, {}, { preserveScroll: true })
          }
        >
          {can.unlock ? <LockOpenIcon /> : <LockIcon />}
          {can.unlock ? t("row.unlock") : t("row.lock")}
        </DropdownMenuItem>
      )}
    </DropdownMenuGroup>
  );
}

export function InvoiceRowMenu({ i, className }: { i: InvoiceListItem; className?: string }) {
  const { t } = useTranslation("invoices");
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="ghost-muted"
            size="icon-sm"
            aria-label={t("row.actions", { number: i.number ?? "" })}
            className={cn("ml-3", className)}
          />
        }
      >
        <EllipsisIcon />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-64">
        <InvoiceMenuItems i={i} />
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export const InvoiceRow = memo(function InvoiceRow({
  i,
  inTable,
  selected,
  onSelect,
}: {
  i: InvoiceListItem;
  inTable?: boolean;
  selected?: boolean;
  onSelect?: (id: number, checked: boolean) => void;
}) {
  const { t } = useTranslation("invoices");
  const { t: tc } = useTranslation();
  const { t: tb } = useTranslation("bulk");
  const access = useAccess();
  const overdue = i.display_status === DisplayStatus.Overdue;
  const date =
    i.display_status === DisplayStatus.Paid
      ? shortDate(i.paid_on)
      : overdue
        ? tc("count.days", { count: i.overdue_days })
        : shortDate(i.issued_on);
  const hint =
    !overdue && i.days_until_due !== null
      ? i.days_until_due === 0
        ? t("detail.dueToday")
        : t("detail.dueIn", { days: tc("count.days", { count: i.days_until_due }) })
      : t("row.issuedOn", { date: shortDate(i.issued_on) });
  const cell = inTable ? "cell" : undefined;
  return (
    <div
      role={inTable ? "row" : undefined}
      className={cn(LIST_ROW_CELL, selected && LIST_ROW_SELECTED)}
    >
      <span role={cell} className={LIST_COL.check}>
        {onSelect && (
          <Checkbox
            checked={!!selected}
            onCheckedChange={(c) => onSelect(i.id, !!c)}
            aria-label={tb("select", { number: i.number ?? "" })}
          />
        )}
      </span>
      <span
        role={inTable ? "rowheader" : undefined}
        className={cn(LIST_COL.number, "flex items-center gap-1.5")}
      >
        <Link href={`/invoices/${i.id}`} className="record-link truncate">
          {i.number ?? tc("status.draft")}
        </Link>
        {i.viewed ? (
          <EyeIcon className="size-3.5 text-muted-foreground" aria-label={t("row.viewed")} />
        ) : (
          <span className="sr-only">{t("row.notViewed")}</span>
        )}
        {i.locked ? (
          <LockIcon className="size-3.5 text-muted-foreground" aria-label={t("row.locked")} />
        ) : (
          <span className="sr-only">{t("row.unlocked")}</span>
        )}
        {access.supports({ fiscalization: Fiscalization.Eet }) && i.eet_sale && (
          <EetStatusIcon status={i.eet_sale.status} />
        )}
      </span>
      <span
        role={cell}
        className={cn(
          LIST_COL.party,
          "flex items-center gap-2 text-muted-foreground md:text-foreground",
        )}
      >
        <span className="hidden lg:block">
          <Initials name={i.client_name} />
        </span>
        {i.contact_id && access.sees(Section.Contacts) ? (
          <Link
            href={`/contacts/${i.contact_id}`}
            title={i.client_name}
            className="truncate text-inherit hover:link-mark"
          >
            {i.client_name}
          </Link>
        ) : (
          <span className="truncate">{i.client_name}</span>
        )}
        {i.tags?.length ? <TagChips tags={i.tags} list={TagList.Invoices} /> : null}
      </span>
      <span role={cell} className={LIST_COL.status}>
        <PaymentProgress i={i} />
        {i.corrected_invoice_id ? (
          <Link
            href={`/invoices/${i.corrected_invoice_id}`}
            title={t("row.correctsHint")}
            className="text-muted-foreground hover:link-mark hover:text-foreground"
          >
            {t("row.corrects")}
          </Link>
        ) : i.proforma_id && i.document_type === DocumentType.Invoice ? (
          <Link href={`/invoices/${i.proforma_id}`} className="hover:link-mark">
            {t("row.fromProforma")}
          </Link>
        ) : (
          <DocumentStatus status={i.display_status}>{statusLabel(i.display_status)}</DocumentStatus>
        )}
      </span>
      <span role={cell} className={cn(LIST_COL.date, "text-muted-foreground")}>
        <Tooltip>
          <TooltipTrigger render={<span className="whitespace-nowrap" />}>{date}</TooltipTrigger>
          <TooltipContent>{hint}</TooltipContent>
        </Tooltip>
      </span>
      <span role={cell} className={LIST_COL.amount}>
        <AmountCell i={i} />
      </span>
      <span role={cell} className={LIST_COL.more}>
        <InvoiceRowMenu i={i} className="ml-0" />
      </span>
    </div>
  );
});
