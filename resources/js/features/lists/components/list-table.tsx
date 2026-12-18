import { SelectionState } from "@/types/lists";
import { SortOrder } from "@/types/lists";
import type { ReactNode } from "react";
import { ArrowDownIcon, ArrowUpIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { LIST_COL, LIST_ROW } from "@/features/lists/lib/list-columns";
import { cn } from "cn";

export type DateSort<S extends string> = {
  value: S;
  label: string;
  column: string;
};

export function ListTableHeader<S extends string>({
  columns,
  sort,
  order,
  numberSort,
  dateSorts,
  onSort,
  selection,
  onSelectAll,
}: {
  columns: { number: string; status: string; date: string; party: string; amount: string };
  sort: S;
  order: SortOrder;
  numberSort: S;
  dateSorts: DateSort<S>[];
  onSort: (sort: S, order: SortOrder) => void;
  selection?: SelectionState;
  onSelectAll?: (all: boolean) => void;
}) {
  const { t } = useTranslation("lists");
  const { t: tb } = useTranslation("bulk");
  const Arrow = order === SortOrder.Asc ? ArrowUpIcon : ArrowDownIcon;
  const arrow = <Arrow className="text-foreground" aria-hidden="true" />;
  const direction = order === SortOrder.Asc ? "ascending" : "descending";
  const byNumber = sort === numberSort;
  const date = dateSorts.find((d) => d.value === sort)?.column ?? columns.date;
  return (
    <div
      role="row"
      className={cn(
        LIST_ROW,
        "min-h-10 border-b bg-wash py-1 text-xs font-bold text-muted-foreground",
      )}
    >
      <span
        role="columnheader"
        aria-hidden={!onSelectAll}
        aria-label={tb("selectPage")}
        className={cn(LIST_COL.check, "md:flex")}
      >
        {selection && onSelectAll && (
          <Checkbox
            checked={selection === SelectionState.All}
            indeterminate={selection === SelectionState.Some}
            onCheckedChange={() => onSelectAll(selection === SelectionState.None)}
            aria-label={selection === SelectionState.None ? tb("selectPage") : tb("clear")}
          />
        )}
      </span>
      <span
        role="columnheader"
        aria-sort={byNumber ? direction : undefined}
        className={LIST_COL.number}
      >
        <Button
          variant="ghost-muted"
          size="xs"
          className="-ml-2"
          onClick={() =>
            onSort(
              numberSort,
              byNumber && order === SortOrder.Desc ? SortOrder.Asc : SortOrder.Desc,
            )
          }
        >
          <span className={cn(byNumber && "font-bold text-foreground")}>{columns.number}</span>
          {byNumber && arrow}
        </Button>
      </span>
      <span role="columnheader" className={cn(LIST_COL.party, "max-md:sr-only")}>
        {columns.party}
      </span>
      <span role="columnheader" className={cn(LIST_COL.status, "max-md:sr-only")}>
        {columns.status}
      </span>
      <span
        role="columnheader"
        aria-sort={!byNumber ? direction : undefined}
        aria-label={date}
        className="col-start-3 row-start-1 justify-self-end md:col-start-5 md:justify-self-start"
      >
        <DropdownMenu>
          <DropdownMenuTrigger
            render={<Button variant="ghost-muted" size="xs" className="-ml-2" />}
            aria-label={`${t("sortBy")} ${date}`}
          >
            <span className={cn(!byNumber && "font-bold text-foreground")}>{date}</span>
            {!byNumber && arrow}
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start" className="w-48">
            <DropdownMenuGroup>
              <DropdownMenuLabel>{t("sortBy")}</DropdownMenuLabel>
              <DropdownMenuRadioGroup
                value={byNumber ? "" : sort}
                onValueChange={(v) => onSort(v as S, order)}
              >
                {dateSorts.map((d) => (
                  <DropdownMenuRadioItem key={d.value} value={d.value}>
                    {d.label}
                  </DropdownMenuRadioItem>
                ))}
              </DropdownMenuRadioGroup>
            </DropdownMenuGroup>
            <DropdownMenuSeparator />
            <DropdownMenuGroup>
              <DropdownMenuRadioGroup
                value={order}
                onValueChange={(v) => onSort(byNumber ? dateSorts[0]!.value : sort, v as SortOrder)}
              >
                <DropdownMenuRadioItem value={SortOrder.Desc}>
                  {t("order.desc")}
                </DropdownMenuRadioItem>
                <DropdownMenuRadioItem value={SortOrder.Asc}>
                  {t("order.asc")}
                </DropdownMenuRadioItem>
              </DropdownMenuRadioGroup>
            </DropdownMenuGroup>
          </DropdownMenuContent>
        </DropdownMenu>
      </span>
      <span role="columnheader" className={cn(LIST_COL.amount, "max-md:sr-only")}>
        {columns.amount}
      </span>
      <span role="columnheader" className="sr-only" aria-label={t("rowActions")}>
        <span role="status" aria-live="polite" aria-atomic="true">
          {t(`sorted.${order}`, { column: byNumber ? columns.number : date })}
        </span>
      </span>
    </div>
  );
}

export function ListTable({ children }: { children: ReactNode }) {
  return (
    <section className="overflow-hidden rounded-2xl border bg-card shadow-sheet">
      {children}
    </section>
  );
}
