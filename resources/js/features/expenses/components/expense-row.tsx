import { isPositive } from "@/lib/amount";
import { Initials } from "@/components/common/initials";
import { DocumentStatus } from "@/features/documents/components/document-status";
import { memo, useState } from "react";
import { Link, router } from "@inertiajs/react";
import {
  CopyIcon,
  EllipsisIcon,
  LockIcon,
  LockOpenIcon,
  PencilIcon,
  WalletIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { LIST_COL, LIST_ROW_CELL, LIST_ROW_SELECTED } from "@/features/lists/lib/list-columns";
import { TagChips } from "@/features/tags/components/tag-chip";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { ExpensePaymentDialog } from "@/features/expenses/components/expense-payment-dialog";
import { ExpenseBalance } from "@/features/expenses/components/expense-balance";
import { money, shortDate } from "@/lib/format";
import { cn } from "cn";
import type { ExpenseView } from "@/types/expenses";
import { ExpenseDisplayStatus } from "@/types/expenses";
import { TagList } from "@/features/tags/lib/tags";

function ExpenseMenuItems({ expense: e, onPay }: { expense: ExpenseView; onPay: () => void }) {
  const { t } = useTranslation("expenses");
  const { t: tc } = useTranslation();
  const locked = !!e.locked_at;
  return (
    <DropdownMenuGroup>
      {e.actions.record_payment && (
        <DropdownMenuItem onClick={onPay}>
          <WalletIcon />
          {t("detail.recordPayment")}
        </DropdownMenuItem>
      )}
      {e.actions.edit && (
        <DropdownMenuItem render={<Link href={`/expenses/${e.id}/edit`} />}>
          <PencilIcon />
          {tc("actions.edit")}
        </DropdownMenuItem>
      )}
      {!locked && (
        <DropdownMenuItem render={<Link href={`/expenses/create?duplicate_of=${e.id}`} />}>
          <CopyIcon />
          {t("detail.duplicate")}
        </DropdownMenuItem>
      )}
      {(e.actions.lock || e.actions.unlock) && (
        <DropdownMenuItem
          onClick={() =>
            locked
              ? router.delete(`/expenses/${e.id}/lock`, { preserveScroll: true })
              : router.post(`/expenses/${e.id}/lock`, {}, { preserveScroll: true })
          }
        >
          {locked ? <LockOpenIcon /> : <LockIcon />}
          {locked ? t("detail.unlock") : t("detail.lock")}
        </DropdownMenuItem>
      )}
    </DropdownMenuGroup>
  );
}

export const ExpenseRow = memo(function ExpenseRow({
  expense: e,
  inTable,
  selected,
  onSelect,
}: {
  expense: ExpenseView;
  inTable?: boolean;
  selected?: boolean;
  onSelect?: (id: number, checked: boolean) => void;
}) {
  const { t } = useTranslation("expenses");
  const { t: tb } = useTranslation("bulk");
  const [paying, setPaying] = useState(false);
  const locked = !!e.locked_at;
  const statusDate =
    e.display_status === ExpenseDisplayStatus.Paid ? e.paid_on : (e.due_on ?? e.issued_on);
  const tags = e.tags ?? [];
  const cell = inTable ? "cell" : undefined;
  return (
    <div
      role={inTable ? "row" : undefined}
      className={cn(LIST_ROW_CELL, "group", selected && LIST_ROW_SELECTED)}
    >
      {paying && <ExpensePaymentDialog expense={e} onClose={() => setPaying(false)} />}
      <span role={cell} className={LIST_COL.check}>
        {onSelect && (
          <Checkbox
            checked={!!selected}
            onCheckedChange={(c) => onSelect(e.id, !!c)}
            aria-label={tb("select", { number: e.number ?? "" })}
          />
        )}
      </span>
      <span
        role={inTable ? "rowheader" : undefined}
        className={cn(LIST_COL.number, "flex items-center gap-1.5")}
      >
        <Link
          href={`/expenses/${e.id}`}
          aria-label={e.draft ? t("draft.title") : t("list.rowTitle", { number: e.number })}
          className="record-link truncate"
        >
          {e.draft ? t("draft.title") : e.number}
        </Link>
        {locked && (
          <LockIcon
            className="size-3.5 flex-none text-muted-foreground"
            aria-label={t("list.locked")}
          />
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
          <Initials name={e.supplier_name || e.description || ""} />
        </span>
        <span className="truncate">
          {e.supplier_name || e.description || e.original_number || "—"}
        </span>
        {tags.length > 0 && <TagChips tags={tags} list={TagList.Expenses} />}
      </span>
      <span role={cell} className={LIST_COL.status}>
        <DocumentStatus status={e.display_status}>
          {t(
            `status.${e.display_status === ExpenseDisplayStatus.Open ? "unpaid" : e.display_status}`,
          )}
        </DocumentStatus>
      </span>
      <span role={cell} className={cn(LIST_COL.date, "whitespace-nowrap text-muted-foreground")}>
        {statusDate && shortDate(statusDate)}
      </span>
      <span role={cell} className="contents">
        <span className={cn(LIST_COL.amount, "tabular-nums")}>{money(e.total, e.currency)}</span>
        {e.actions.record_payment && isPositive(e.paid_amount) && isPositive(e.remaining) && (
          <span className="col-start-2 col-end-4 row-start-3 text-right text-xs text-muted-foreground tabular-nums md:col-start-3 md:col-end-7 md:row-start-2">
            <ExpenseBalance expense={e} />
          </span>
        )}
      </span>
      <span role={cell} className={LIST_COL.more}>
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
          <DropdownMenuContent align="end">
            <ExpenseMenuItems expense={e} onPay={() => setPaying(true)} />
          </DropdownMenuContent>
        </DropdownMenu>
      </span>
    </div>
  );
});
