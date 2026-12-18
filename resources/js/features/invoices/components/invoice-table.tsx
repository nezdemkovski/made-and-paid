import { useTranslation } from "react-i18next";

import { ListTableHeader } from "@/features/lists/components/list-table";
import { InvoiceSort } from "@/types/invoices";
import type { SelectionState, SortOrder } from "@/types/lists";

export function InvoiceTableHeader({
  sort,
  order,
  sortOptions,
  onSort,
  selection,
  onSelectAll,
}: {
  sort: InvoiceSort;
  order: SortOrder;
  sortOptions: InvoiceSort[];
  onSort: (sort: InvoiceSort, order: SortOrder) => void;
  selection: SelectionState;
  onSelectAll: (all: boolean) => void;
}) {
  const { t } = useTranslation("invoices");
  return (
    <ListTableHeader
      columns={{
        number: t("list.columns.number"),
        status: t("list.columns.status"),
        date: t("list.columns.date"),
        party: t("list.columns.client"),
        amount: t("list.columns.amount"),
      }}
      sort={sort}
      order={order}
      numberSort={InvoiceSort.Number}
      dateSorts={sortOptions
        .filter((s) => s !== InvoiceSort.Number)
        .map((s) => ({ value: s, label: t(`list.sort.${s}`), column: t(`list.columns.${s}`) }))}
      onSort={onSort}
      selection={selection}
      onSelectAll={onSelectAll}
    />
  );
}
