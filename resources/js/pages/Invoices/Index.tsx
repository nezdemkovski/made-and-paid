import {
  BanIcon,
  CircleCheckIcon,
  ClockIcon,
  FileClockIcon,
  FilesIcon,
  HourglassIcon,
} from "@/components/icons";
import type { IconComponent } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Pagination } from "@/components/common/pagination";
import { ListTable } from "@/features/lists/components/list-table";
import { ListSummary } from "@/components/common/list-summary";
import { PageHeader } from "@/components/layout/page";
import { ListEmpty } from "@/features/lists/components/list-empty";
import { BulkBar } from "@/features/bulk/components/bulk-bar";
import { BulkActionKey } from "@/features/bulk/lib/bulk-actions";
import { useBulkSelection } from "@/features/bulk/lib/use-bulk-selection";
import { ListFilterBar } from "@/features/lists/components/list-filter-bar";
import { ListTrashLink } from "@/features/lists/components/list-trash-link";
import { InvoiceRow } from "@/features/invoices/components/invoice-row";
import { InvoiceTableHeader } from "@/features/invoices/components/invoice-table";
import { DraftsLink } from "@/features/drafts/components/drafts-link";
import { useLocalCurrency, useShellProps } from "@/features/navigation/lib/shell-props";
import { followupIssuesDocument } from "@/features/invoices/lib/invoice-values";
import { money } from "@/lib/format";
import { useCatchUp } from "@/lib/live";
import { EetSaleStatus } from "@/types/eet";
import { listUrl, useListFilters } from "@/lib/list-filters";
import type {
  InvoiceListFilters,
  InvoiceListItem,
  InvoiceSort,
  InvoiceTabs,
} from "@/types/invoices";
import { DocumentType, InvoiceFilter } from "@/types/invoices";
import type { ListFacets, ListMoreOptions, PeriodOption } from "@/types/lists";
import type { Paginator } from "@/types/shared";
import type { TagRef } from "@/types/tags";
import { ListKind } from "@/types/lists";
import { SortOrder } from "@/types/lists";

type TabFilter = Exclude<InvoiceFilter, typeof InvoiceFilter.Drafts>;

interface Props {
  invoices: Paginator<InvoiceListItem>;
  filters: InvoiceListFilters;
  facets?: ListFacets;
  periodOptions: PeriodOption[];
  moreOptions: ListMoreOptions;
  tags: TagRef[];
  sortOptions: InvoiceSort[];
  focus: boolean;
  tabs?: InvoiceTabs;
}

const PAGE_PROPS = ["invoices", "filters", "focus"];
const LIST_PROPS = [...PAGE_PROPS, "tabs", "facets"];

const TABS: Record<TabFilter, { icon: IconComponent; note: "last12Months" | "allTime" }> = {
  [InvoiceFilter.All]: { icon: FilesIcon, note: "last12Months" },
  [InvoiceFilter.Unpaid]: { icon: ClockIcon, note: "allTime" },
  [InvoiceFilter.Overdue]: { icon: HourglassIcon, note: "allTime" },
  [InvoiceFilter.Paid]: { icon: CircleCheckIcon, note: "last12Months" },
  [InvoiceFilter.Proforma]: { icon: FileClockIcon, note: "allTime" },
  [InvoiceFilter.Cancelled]: { icon: BanIcon, note: "last12Months" },
};

export default function Index({
  invoices,
  filters,
  facets,
  periodOptions,
  moreOptions,
  tags,
  sortOptions,
  tabs,
  focus,
}: Props) {
  const { t } = useTranslation("invoices");
  useCatchUp(
    invoices.data.some((item) => item.eet_sale?.status === EetSaleStatus.Pending),
    ["invoices"],
  );
  const localCurrency = useLocalCurrency();
  const { filter } = filters;
  const pageProps = facets && tabs ? PAGE_PROPS : LIST_PROPS;
  const { visit, sortBy } = useListFilters("/invoices", filters, LIST_PROPS, pageProps);
  const bulk = useBulkSelection(
    ListKind.Invoices,
    invoices.data.map((i) => i.id),
  );
  const vatPayer = !!useShellProps().account?.vat_payer;
  const paymentIssuesDocument = invoices.data.some(
    (i) =>
      bulk.selected.has(i.id) &&
      i.unpaid &&
      i.document_type === DocumentType.Proforma &&
      followupIssuesDocument(i.proforma_followup, vatPayer, true),
  );

  const views = (Object.keys(TABS) as TabFilter[]).map((key) => ({
    key,
    title: t(`list.cards.${key}`),
    icon: TABS[key].icon,
    note: t(`list.notes.${TABS[key].note}`),
    href: listUrl("/invoices", {
      ...filters,
      filter: key === InvoiceFilter.All ? undefined : key,
      sort: undefined,
      order: undefined,
    }),
    count: tabs?.[key].count,
    amount: tabs?.[key].amount,
    active: filter === key,
    danger: key === InvoiceFilter.Overdue,
  }));

  return (
    <>
      {filter === InvoiceFilter.Drafts && <PageHeader title={t("list.drafts")} />}
      <div className="px-3 md:px-0">
        {filter !== InvoiceFilter.Drafts && (
          <ListSummary
            views={views}
            noun={ListKind.Invoices}
            currency={localCurrency}
            label={t("list.viewLabel")}
            only={LIST_PROPS}
          />
        )}
        <div className="mb-3 flex items-start gap-2 sm:gap-4">
          <ListFilterBar
            total={invoices.total}
            kind={ListKind.Invoices}
            filters={filters}
            facets={facets}
            tags={tags}
            periodOptions={periodOptions}
            moreOptions={moreOptions}
            focus={focus}
            visit={visit}
          />
          <div className="ml-auto flex min-h-9 items-center">
            <DraftsLink href="/drafts/invoices" count={tabs?.drafts.count} />
          </div>
        </div>

        {bulk.selected.size > 0 && (
          <BulkBar
            floating
            tags={tags}
            count={bulk.selected.size}
            total={invoices.data.length}
            pending={bulk.pending}
            amount={bulk.amount ? money(bulk.amount, localCurrency) : undefined}
            actions={[
              BulkActionKey.Send,
              BulkActionKey.Pay,
              BulkActionKey.Print,
              BulkActionKey.Tags,
            ]}
            menuActions={[
              BulkActionKey.Remind,
              BulkActionKey.Export,
              BulkActionKey.Lock,
              BulkActionKey.Unlock,
              BulkActionKey.Delete,
            ]}
            onSelectAll={bulk.selectAll}
            onClear={bulk.clear}
            onAction={bulk.run}
            taxNumberWarning={paymentIssuesDocument}
          />
        )}
        <ListTable>
          <div role="table" aria-label={t("list.viewLabel")}>
            <InvoiceTableHeader
              selection={bulk.selection}
              onSelectAll={(all) => (all ? bulk.selectAll() : bulk.clear())}
              sort={filters.sort}
              order={filters.order ?? SortOrder.Desc}
              sortOptions={sortOptions}
              onSort={sortBy}
            />
            {invoices.data.map((i) => (
              <InvoiceRow
                inTable
                key={i.id}
                i={i}
                selected={bulk.selected.has(i.id)}
                onSelect={bulk.toggle}
              />
            ))}
          </div>
          {invoices.data.length === 0 && <ListEmpty kind={ListKind.Invoices} />}
          <Pagination links={invoices.links} only={pageProps} neutral />
          <div className="flex justify-center p-3.5">
            <ListTrashLink kind={ListKind.Invoices} />
          </div>
        </ListTable>
      </div>
    </>
  );
}
