import { Link } from "@inertiajs/react";
import {
  CalendarDaysIcon,
  CalendarIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  ClockIcon,
  LockOpenIcon,
  MegaphoneIcon,
  ReceiptIcon,
} from "@/components/icons";
import type { IconComponent } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Pagination } from "@/components/common/pagination";
import { ListSummary } from "@/components/common/list-summary";
import type { ListView } from "@/components/common/list-summary";
import { ListEmpty } from "@/features/lists/components/list-empty";
import { BulkBar } from "@/features/bulk/components/bulk-bar";
import { BulkActionKey } from "@/features/bulk/lib/bulk-actions";
import { useBulkSelection } from "@/features/bulk/lib/use-bulk-selection";
import { ListFilterBar } from "@/features/lists/components/list-filter-bar";
import { ListTrashLink } from "@/features/lists/components/list-trash-link";
import { ListTable, ListTableHeader } from "@/features/lists/components/list-table";
import { ExpenseRow } from "@/features/expenses/components/expense-row";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, monthName } from "@/lib/format";
import { listUrl, useListFilters, useListSearch } from "@/lib/list-filters";
import { ExpenseFilter } from "@/types/expenses";
import type { ExpenseMonth, ExpenseSummary, ExpenseView } from "@/types/expenses";
import { ExpenseSort } from "@/types/expenses";
import type { ListFacets, ListFilters, ListMoreOptions, PeriodOption } from "@/types/lists";
import type { Paginator } from "@/types/shared";
import type { TagRef } from "@/types/tags";
import { ListKind } from "@/types/lists";
import { SortOrder } from "@/types/lists";

type Filters = ListFilters & {
  filter: ExpenseFilter;
  month?: string;
  sort: ExpenseSort;
  order?: SortOrder;
};

const PAGE_PROPS = ["expenses", "filters", "month"];
const LIST_PROPS = [...PAGE_PROPS, "summary", "facets"];

interface Props {
  expenses: Paginator<ExpenseView>;
  filters: Filters;
  tags: TagRef[];
  sortOptions: ExpenseSort[];
  month: ExpenseMonth | null;
  summary?: ExpenseSummary;
  facets?: ListFacets;
  periodOptions: PeriodOption[];
  moreOptions: ListMoreOptions;
}

const monthTitle = (month: string) => {
  const name = monthName(Number(month.slice(5, 7)));
  return name.charAt(0).toLocaleUpperCase() + name.slice(1);
};

export default function Index({
  expenses,
  filters,
  tags,
  sortOptions,
  month,
  summary,
  facets,
  periodOptions,
  moreOptions,
}: Props) {
  const { t } = useTranslation("expenses");
  const localCurrency = useLocalCurrency();
  const { filter } = filters;
  const dated = filters.period || filters.date_from || filters.date_to;
  const pageProps = facets && summary ? PAGE_PROPS : LIST_PROPS;
  const { visit, sortBy } = useListFilters("/expenses", filters, LIST_PROPS, pageProps);

  const bulk = useBulkSelection(
    ListKind.Expenses,
    expenses.data.map((e) => e.id),
  );

  const card = (
    key: Exclude<keyof ExpenseSummary, "months">,
    title: string,
    cardIcon: IconComponent,
    note: string,
    danger = false,
    inMonth?: string,
  ): ListView => ({
    key,
    title,
    icon: cardIcon,
    note: dated ? undefined : note,
    danger,
    amount: summary?.[key].amount,
    count: summary?.[key].count,
    href: listUrl("/expenses", {
      ...filters,
      sort: undefined,
      order: undefined,
      month: inMonth,
      filter: inMonth || key === ExpenseFilter.All ? undefined : key,
    }),
    active: inMonth ? filters.month === inMonth : !filters.month && filter === key,
  });
  const current = summary?.months.current;
  const previous = summary?.months.previous;
  const { filtered } = useListSearch();
  const empty =
    !filtered &&
    !!summary &&
    !expenses.data.length &&
    summary.all.count === 0 &&
    summary.unpaid.count === 0;

  return (
    <>
      <div className="px-3 md:px-0">
        {empty ? (
          <ListTable>
            <ListEmpty kind={ListKind.Expenses} />
          </ListTable>
        ) : (
          <>
            <ListSummary
              fallback={
                month
                  ? monthTitle(month.value)
                  : filter === ExpenseFilter.Paid
                    ? t("list.cards.paid")
                    : undefined
              }
              noun={ListKind.Expenses}
              currency={localCurrency}
              label={t("list.viewLabel")}
              views={[
                card("all", t("list.cards.all"), ReceiptIcon, t("list.notes.last12Months")),
                card(
                  "this_month",
                  current ? t("list.cards.thisMonth", { month: monthTitle(current) }) : "…",
                  CalendarIcon,
                  "",
                  false,
                  current,
                ),
                card(
                  "last_month",
                  previous ? t("list.cards.lastMonth", { month: monthTitle(previous) }) : "…",
                  CalendarDaysIcon,
                  "",
                  false,
                  previous,
                ),
                card("unpaid", t("list.cards.unpaid"), ClockIcon, t("list.notes.allTime")),
                card(
                  "overdue",
                  t("list.cards.overdue"),
                  MegaphoneIcon,
                  t("list.notes.allTime"),
                  true,
                ),
                card("unlocked", t("list.cards.unlocked"), LockOpenIcon, t("list.notes.allTime")),
              ]}
            />
            {month && <MonthNav month={month} />}
            <div className="mb-3 flex items-start gap-2 sm:gap-4">
              <ListFilterBar
                total={expenses.total}
                kind={ListKind.Expenses}
                filters={filters}
                facets={facets}
                tags={tags}
                periodOptions={periodOptions}
                moreOptions={moreOptions}
                visit={visit}
              />
            </div>
            {bulk.selected.size > 0 && (
              <BulkBar
                floating
                tags={tags}
                count={bulk.selected.size}
                total={expenses.data.length}
                pending={bulk.pending}
                amount={bulk.amount ? money(bulk.amount, localCurrency) : undefined}
                actions={[BulkActionKey.Pay, BulkActionKey.Export, BulkActionKey.Tags]}
                menuActions={[BulkActionKey.Lock, BulkActionKey.Unlock, BulkActionKey.Delete]}
                onSelectAll={bulk.selectAll}
                onClear={bulk.clear}
                onAction={bulk.run}
              />
            )}
            <ListTable>
              <div role="table" aria-label={t("list.viewLabel")}>
                <ListTableHeader
                  columns={{
                    number: t("list.columns.number"),
                    status: t("list.columns.status"),
                    date: t("list.columns.date"),
                    party: t("list.columns.supplier"),
                    amount: t("list.columns.amount"),
                  }}
                  sort={filters.sort}
                  order={filters.order ?? SortOrder.Desc}
                  numberSort={ExpenseSort.Number}
                  dateSorts={sortOptions
                    .filter((k) => k !== ExpenseSort.Number)
                    .map((k) => ({
                      value: k,
                      label: t(`list.sort.${k}`),
                      column: t(`list.columns.${k}`),
                    }))}
                  onSort={sortBy}
                  selection={bulk.selection}
                  onSelectAll={(all) => (all ? bulk.selectAll() : bulk.clear())}
                />
                {expenses.data.map((e) => (
                  <ExpenseRow
                    inTable
                    key={e.id}
                    expense={e}
                    selected={bulk.selected.has(e.id)}
                    onSelect={bulk.toggle}
                  />
                ))}
              </div>
              {expenses.data.length === 0 && <ListEmpty kind={ListKind.Expenses} />}
              <Pagination links={expenses.links} only={pageProps} neutral />
              <div className="flex justify-center p-3.5">
                <ListTrashLink kind={ListKind.Expenses} />
              </div>
            </ListTable>
          </>
        )}
      </div>
    </>
  );
}

function MonthNav({ month }: { month: ExpenseMonth }) {
  const { t } = useTranslation("expenses");
  return (
    <nav aria-label={t("list.monthNav")} className="mb-4 flex items-center justify-between gap-3">
      <Link href={`/expenses?month=${month.previous}`} className="flex items-center gap-1 text-sm">
        <ChevronLeftIcon className="size-4" />
        {monthTitle(month.previous)}
      </Link>
      <div className="flex flex-col items-center gap-2 md:flex-row md:gap-4">
        <h3 className="text-xl">
          <Link href={`/reports/period?year=${month.year}&no=${month.no}`}>
            {t("list.monthTitle", { month: monthTitle(month.value), year: month.year })}
          </Link>
        </h3>
      </div>
      <Link href={`/expenses?month=${month.next}`} className="flex items-center gap-1 text-sm">
        {monthTitle(month.next)}
        <ChevronRightIcon className="size-4" />
      </Link>
    </nav>
  );
}
