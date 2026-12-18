import { EstimateSort } from "@/types/estimates";
import {
  BanIcon,
  CircleCheckIcon,
  ClockIcon,
  FilesIcon,
  HourglassIcon,
  ShoppingCartIcon,
} from "@/components/icons";
import type { IconComponent } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Pagination } from "@/components/common/pagination";
import { ListSummary } from "@/components/common/list-summary";
import type { ListView } from "@/components/common/list-summary";
import { ListEmpty } from "@/features/lists/components/list-empty";
import { EstimateRow } from "@/features/estimates/components/estimate-row";
import { DraftsLink } from "@/features/drafts/components/drafts-link";
import { ListTable, ListTableHeader } from "@/features/lists/components/list-table";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { ListFilterBar } from "@/features/lists/components/list-filter-bar";
import { ListTrashLink } from "@/features/lists/components/list-trash-link";
import { listUrl, useListFilters } from "@/lib/list-filters";
import type { EstimateListItem, EstimateSummary } from "@/types/estimates";
import { EstimateFilter } from "@/types/estimates";
import type { ListFacets, ListFilters, ListMoreOptions, PeriodOption } from "@/types/lists";
import type { Paginator } from "@/types/shared";
import type { TagRef } from "@/types/tags";
import { ListKind } from "@/types/lists";
import { SortOrder } from "@/types/lists";

type Filters = ListFilters & {
  filter: EstimateFilter;
  sort: EstimateSort;
  order?: SortOrder;
  deal_id?: number;
};

const LIST_PROPS = ["estimates", "filters", "summary", "facets"];

interface Props {
  estimates: Paginator<EstimateListItem>;
  filters: Filters;
  tags: TagRef[];
  filterOptions: EstimateFilter[];
  sortOptions: EstimateSort[];
  summary?: EstimateSummary;
  facets?: ListFacets;
  periodOptions: PeriodOption[];
  moreOptions: ListMoreOptions;
}

const TABS: Record<EstimateFilter, { icon: IconComponent; note: "last12Months" | "allTime" }> = {
  [EstimateFilter.All]: { icon: FilesIcon, note: "last12Months" },
  [EstimateFilter.Active]: { icon: ClockIcon, note: "allTime" },
  [EstimateFilter.Ordered]: { icon: ShoppingCartIcon, note: "allTime" },
  [EstimateFilter.Invoiced]: { icon: CircleCheckIcon, note: "last12Months" },
  [EstimateFilter.Expired]: { icon: HourglassIcon, note: "last12Months" },
  [EstimateFilter.Rejected]: { icon: BanIcon, note: "last12Months" },
};

export default function Index({
  estimates,
  filters,
  tags,
  filterOptions,
  sortOptions,
  summary,
  facets,
  periodOptions,
  moreOptions,
}: Props) {
  const { t } = useTranslation("estimates");
  const localCurrency = useLocalCurrency();
  const { filter } = filters;
  const dated = filters.period || filters.date_from || filters.date_to;
  const { visit, sortBy } = useListFilters("/estimates", filters, LIST_PROPS);

  const tabs: ListView[] = filterOptions.map((key) => ({
    key,
    title: t(`list.cards.${key}`),
    icon: TABS[key].icon,
    note: dated ? undefined : t(`list.notes.${TABS[key].note}`),
    danger: key === EstimateFilter.Expired,
    amount: summary?.[key].amount,
    count: summary?.[key].count,
    href: listUrl("/estimates", {
      ...filters,
      sort: undefined,
      order: undefined,
      filter: key === EstimateFilter.All ? undefined : key,
    }),
    active: filter === key,
  }));

  return (
    <>
      <div className="px-3 md:px-0">
        <ListSummary
          views={tabs}
          noun={ListKind.Estimates}
          currency={localCurrency}
          label={t("list.viewLabel")}
        />
        <div className="mb-3 flex items-start gap-2 sm:gap-4">
          <ListFilterBar
            total={estimates.total}
            kind={ListKind.Estimates}
            filters={filters}
            facets={facets}
            tags={tags}
            periodOptions={periodOptions}
            moreOptions={moreOptions}
            visit={visit}
          />
          <div className="ml-auto flex min-h-9 items-center">
            <DraftsLink href="/drafts/estimates" count={summary?.drafts.count} />
          </div>
        </div>
        <ListTable>
          <div role="table" aria-label={t("list.viewLabel")}>
            <ListTableHeader
              columns={{
                number: t("list.columns.number"),
                status: t("list.columns.status"),
                date: t("list.columns.date"),
                party: t("list.columns.client"),
                amount: t("list.columns.amount"),
              }}
              sort={filters.sort}
              order={filters.order ?? SortOrder.Desc}
              numberSort={EstimateSort.Number}
              dateSorts={sortOptions
                .filter((k) => k !== EstimateSort.Number)
                .map((k) => ({
                  value: k,
                  label: t(`list.sort.${k}`),
                  column: t(`list.columns.${k}`),
                }))}
              onSort={sortBy}
            />
            {estimates.data.map((e) => (
              <EstimateRow inTable key={e.id} e={e} />
            ))}
          </div>
          {estimates.data.length === 0 && <ListEmpty kind={ListKind.Estimates} />}
          <Pagination links={estimates.links} neutral />
          <div className="flex justify-center p-3.5">
            <ListTrashLink kind={ListKind.Estimates} />
          </div>
        </ListTable>
      </div>
    </>
  );
}
