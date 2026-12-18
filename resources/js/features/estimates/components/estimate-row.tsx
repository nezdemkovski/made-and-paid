import { Initials } from "@/components/common/initials";
import { DocumentStatus } from "@/features/documents/components/document-status";
import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import {
  CheckIcon,
  CopyIcon,
  EllipsisIcon,
  EyeIcon,
  ExternalLinkIcon,
  FileDownIcon,
  PencilIcon,
  ReceiptIcon,
  SendIcon,
  XIcon,
} from "@/components/icons";

import { DocumentDialog } from "@/types/documents";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { estimatePdfUrl, webEstimatePath } from "@/features/estimates/lib/urls";
import { LIST_COL, LIST_ROW_CELL } from "@/features/lists/lib/list-columns";
import { TagChips } from "@/features/tags/components/tag-chip";
import { date, money, shortDate } from "@/lib/format";
import { cn } from "cn";
import type { EstimateListItem } from "@/types/estimates";
import { EstimateDisplayStatus } from "@/types/estimates";
import { TagList } from "@/features/tags/lib/tags";

const post = (url: string) => router.post(url, {}, { preserveScroll: true });

function EstimateMenuItems({ e }: { e: EstimateListItem }) {
  const { t } = useTranslation("estimates");
  const { t: tc } = useTranslation();
  return (
    <DropdownMenuGroup>
      <DropdownMenuItem render={<a href={webEstimatePath(e)} target="_blank" rel="noreferrer" />}>
        <ExternalLinkIcon />
        {t("detail.webEstimate")}
      </DropdownMenuItem>
      <DropdownMenuItem render={<a href={estimatePdfUrl(e.id, true)} />}>
        <FileDownIcon />
        {t("detail.pdf")}
      </DropdownMenuItem>
      {e.actions.email && (
        <DropdownMenuItem
          render={<Link href={`/estimates/${e.id}?dialog=${DocumentDialog.Email}`} />}
        >
          <SendIcon />
          {t("list.sendEllipsis")}
        </DropdownMenuItem>
      )}
      {e.actions.order && (
        <DropdownMenuItem onClick={() => post(`/estimates/${e.id}/order`)}>
          <CheckIcon />
          {t("detail.actions.order")}
        </DropdownMenuItem>
      )}
      {e.actions.reject && (
        <DropdownMenuItem onClick={() => post(`/estimates/${e.id}/rejection`)}>
          <XIcon />
          {t("detail.actions.reject")}
        </DropdownMenuItem>
      )}
      {e.actions.invoice && (
        <DropdownMenuItem render={<Link href={`/invoices/create?estimate_id=${e.id}`} />}>
          <ReceiptIcon />
          {t("detail.issueInvoice")}
        </DropdownMenuItem>
      )}
      <DropdownMenuItem render={<Link href={`/estimates/${e.id}/edit`} />}>
        <PencilIcon />
        {tc("actions.edit")}
      </DropdownMenuItem>
      <DropdownMenuItem render={<Link href={`/estimates/create?from=${e.id}`} />}>
        <CopyIcon />
        {t("detail.duplicate")}
      </DropdownMenuItem>
    </DropdownMenuGroup>
  );
}

function EstimateRowMenu({ e }: { e: EstimateListItem }) {
  const { t } = useTranslation("estimates");
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="ghost-muted"
            size="icon-sm"
            aria-label={t("list.rowActions", { number: e.number ?? "" })}
          />
        }
      >
        <EllipsisIcon />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-64">
        <EstimateMenuItems e={e} />
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export function EstimateRow({ e, inTable }: { e: EstimateListItem; inTable?: boolean }) {
  const { t } = useTranslation("estimates");
  const status = e.display_status;
  const valid = status === EstimateDisplayStatus.Open || status === EstimateDisplayStatus.Sent;
  const label = t(`status.${status}`);
  const cell = inTable ? "cell" : undefined;
  return (
    <div role={inTable ? "row" : undefined} className={LIST_ROW_CELL}>
      <span
        role={inTable ? "rowheader" : undefined}
        className={cn(LIST_COL.number, "flex items-center gap-1.5")}
      >
        <Link
          href={`/estimates/${e.id}`}
          aria-label={`${t("list.rowLabel")} ${e.number ?? ""}`}
          className="record-link truncate"
        >
          {e.number ?? t("status.draft")}
        </Link>
        {e.viewed ? (
          <EyeIcon className="size-3.5 text-muted-foreground" aria-label={t("list.viewed")} />
        ) : (
          <span className="sr-only">{t("list.notViewed")}</span>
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
          <Initials name={e.client_name} />
        </span>
        {e.contact_id ? (
          <Link
            href={`/contacts/${e.contact_id}`}
            title={e.client_name}
            className="truncate text-inherit hover:link-mark"
          >
            <span className="sr-only">{t("form.client")} </span>
            {e.client_name}
          </Link>
        ) : (
          <span className="truncate">{e.client_name}</span>
        )}
        {e.tags?.length ? <TagChips tags={e.tags} list={TagList.Estimates} /> : null}
      </span>
      <span role={cell} className={LIST_COL.status}>
        {e.invoice_id && status === EstimateDisplayStatus.Invoiced ? (
          <Link
            href={`/invoices/${e.invoice_id}`}
            className="text-primary hover:link-mark hover:text-foreground"
          >
            {label}
          </Link>
        ) : (
          <DocumentStatus status={status}>{label}</DocumentStatus>
        )}
      </span>
      <span role={cell} className={cn(LIST_COL.date, "text-muted-foreground")}>
        <Tooltip>
          <TooltipTrigger render={<span className="whitespace-nowrap" />}>
            {shortDate(e.status_date)}
          </TooltipTrigger>
          <TooltipContent>
            <span className="flex flex-col gap-0.5">
              {status !== EstimateDisplayStatus.Open && (
                <span className="flex justify-between gap-3">
                  <span>{t("status.open")}</span>
                  <time dateTime={e.issued_on}>{date(e.issued_on)}</time>
                </span>
              )}
              {valid && (
                <span className="flex justify-between gap-3">
                  <span>{t("detail.validUntilLabel")}</span>
                  <time dateTime={e.expires_on}>{date(e.expires_on)}</time>
                </span>
              )}
            </span>
          </TooltipContent>
        </Tooltip>
      </span>
      <span role={cell} className={cn(LIST_COL.amount, "tabular-nums")}>
        {money(e.total, e.currency)}
      </span>
      <span role={cell} className={LIST_COL.more}>
        <EstimateRowMenu e={e} />
      </span>
    </div>
  );
}
