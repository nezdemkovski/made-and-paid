import { InventoryItemKind } from "@/types/inventory";
import { Link, router } from "@inertiajs/react";
import { EllipsisIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { Pagination } from "@/components/common/pagination";
import { ViewFilter } from "@/components/common/view-filter";
import { useConfirm } from "@/components/common/confirm";
import { CatSpot } from "@/components/common/cat-spot";
import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { IMPORT_PAGE } from "@/features/inventory/lib/inventory";
import { ListSearch } from "@/features/lists/components/list-search";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, number } from "@/lib/format";
import { useListFilters } from "@/lib/list-filters";
import type { Paginator } from "@/types/shared";
import type { InventoryItemView } from "@/types/inventory";
import { InventoryFilter } from "@/types/inventory";

interface InventoryCounts {
  all: number;
  stock: number;
  price_list: number;
  low_quantity: number;
  move_in: number;
  move_out: number;
  archived: number;
}

interface Props {
  items: Paginator<InventoryItemView>;
  counts: InventoryCounts;
  filter: InventoryFilter;
  q: string;
}

type ItemFilter = Exclude<InventoryFilter, typeof InventoryFilter.Archived>;

const ITEM_FILTERS: ItemFilter[] = [
  InventoryFilter.All,
  InventoryFilter.Stock,
  InventoryFilter.PriceList,
  InventoryFilter.LowQuantity,
  InventoryFilter.MoveIn,
  InventoryFilter.MoveOut,
];
const RECENT: ItemFilter[] = [InventoryFilter.MoveIn, InventoryFilter.MoveOut];

const filterHref = (f: ItemFilter) =>
  f === InventoryFilter.All ? "/inventory-items" : `/inventory-items?filter=${f}`;

const archive = (item: InventoryItemView, archived: boolean) =>
  archived
    ? router.post(`/inventory-items/${item.id}/archive`, {}, { preserveScroll: true })
    : router.delete(`/inventory-items/${item.id}/archive`, { preserveScroll: true });

function RowActions({ item }: { item: InventoryItemView }) {
  const { t } = useTranslation("inventory");
  const { t: tc } = useTranslation();
  const [confirm, dialog] = useConfirm();
  const stock = item.kind === InventoryItemKind.Stock;
  return (
    <>
      {dialog}
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button
              variant="ghost"
              size="icon-sm"
              aria-label={t("list.moreActions", { name: item.name })}
            />
          }
        >
          <EllipsisIcon />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end">
          <DropdownMenuGroup>
            {stock && (
              <DropdownMenuItem render={<Link href={`/inventory-items/${item.id}/moves/create`} />}>
                {t("actions.addMove")}
              </DropdownMenuItem>
            )}
            <DropdownMenuItem render={<Link href={`/inventory-items/${item.id}/edit`} />}>
              {tc("actions.edit")}
            </DropdownMenuItem>
            <DropdownMenuItem
              render={<Link href={`/inventory-items/create?kind=${item.kind}&from=${item.id}`} />}
            >
              {tc("actions.duplicate")}
            </DropdownMenuItem>
            {stock ? (
              <DropdownMenuItem onClick={() => archive(item, true)}>
                {t("actions.archive")}
              </DropdownMenuItem>
            ) : (
              <DropdownMenuItem
                variant="destructive"
                onClick={() =>
                  confirm({
                    title: t("deleteConfirm"),
                    confirm: tc("actions.delete"),
                    destructive: true,
                    onConfirm: () =>
                      router.delete(`/inventory-items/${item.id}`, { preserveScroll: true }),
                  })
                }
              >
                {tc("actions.delete")}
              </DropdownMenuItem>
            )}
          </DropdownMenuGroup>
        </DropdownMenuContent>
      </DropdownMenu>
    </>
  );
}

function RetailPrice({ item, currency }: { item: InventoryItemView; currency: string }) {
  const { t } = useTranslation("inventory");
  const unit = item.unit_name ? `/${item.unit_name}` : "";
  const price = `${money(item.retail_price, currency, { maximumFractionDigits: 5 })}${unit}`;
  if (!item.retail_prices.length) return price;
  return (
    <Tooltip>
      <TooltipTrigger render={<span className="underline decoration-dotted" />}>
        {price}
      </TooltipTrigger>
      <TooltipContent>
        <p className="font-semibold">{t("detail.otherPrices")}</p>
        <ul>
          {item.retail_prices.map((p) => (
            <li key={p.currency}>
              {money(p.amount, p.currency, { maximumFractionDigits: 5 })}
              {unit}
            </li>
          ))}
        </ul>
      </TooltipContent>
    </Tooltip>
  );
}

function ArchivedItems({ items }: { items: Props["items"] }) {
  const { t } = useTranslation("inventory");
  return (
    <Panel>
      <PageHeader title={t("archive.title")} />
      <div className={inner}>
        {items.data.length === 0 ? (
          <EmptyNotice cat={Cat.Archive} title={t("archive.empty")} />
        ) : (
          <Table aria-label={t("archive.title")}>
            <TableBody>
              {items.data.map((i) => (
                <TableRow key={i.id}>
                  <TableCell className="whitespace-normal">
                    <span className="sr-only">{t("archive.item")} </span>
                    <Link href={`/inventory-items/${i.id}`}>{i.name}</Link>
                  </TableCell>
                  <TableCell tone="muted">{i.sku && `SKU: ${i.sku}`}</TableCell>
                  <TableCell className="text-right">
                    <Button variant="link" size="sm" onClick={() => archive(i, false)}>
                      {t("actions.unarchive")}
                    </Button>
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
        <Pagination links={items.links} neutral />
      </div>
    </Panel>
  );
}

export default function Index({ items, counts, filter, q: query }: Props) {
  const { t } = useTranslation("inventory");
  const localCurrency = useLocalCurrency();
  const { visit } = useListFilters(
    "/inventory-items",
    {
      filter: filter === InventoryFilter.All ? undefined : filter,
      q: query,
    },
    ["items", "q"],
  );

  if (filter === InventoryFilter.Archived) return <ArchivedItems items={items} />;

  return (
    <Panel>
      {counts.all === 0 && counts.archived === 0 ? (
        <Empty className="my-6">
          <EmptyHeader>
            <CatSpot src={Cat.Archive} />
            <EmptyTitle>{t("list.emptyTitle")}</EmptyTitle>
            <EmptyDescription>{t("list.emptyDescription")}</EmptyDescription>
          </EmptyHeader>
          <EmptyContent className="justify-center sm:flex-row">
            <ButtonLink variant="secondary" href="/inventory-items/create?kind=stock">
              {t("newStock")}
            </ButtonLink>
            <ButtonLink variant="outline" href="/inventory-items/create?kind=price_list">
              {t("newPriceList")}
            </ButtonLink>
          </EmptyContent>
        </Empty>
      ) : (
        <>
          <div className="flex flex-wrap items-center gap-3 border-b bg-surface p-3 md:px-6">
            <ViewFilter
              label={t("list.filters")}
              options={ITEM_FILTERS.map((f) => ({
                label: t(`filters.${f}`),
                count: counts[f],
                active: filter === f,
                href: filterHref(f),
                detail: [
                  t("list.count", { count: counts[f] }),
                  RECENT.includes(f) ? t("list.recent") : null,
                ]
                  .filter(Boolean)
                  .join(" "),
              }))}
            />
            <ListSearch
              className="min-w-52 flex-1 md:max-w-sm"
              query={query}
              visit={visit}
              label={t("list.search")}
              placeholder={t("list.searchPlaceholder")}
            />
            {counts.low_quantity > 0 && filter !== InventoryFilter.LowQuantity && (
              <Link
                className="flex items-center gap-2 text-sm font-bold text-foreground md:ml-auto"
                href={filterHref(InventoryFilter.LowQuantity)}
              >
                <span className="size-2 rounded-full bg-vermilion" /> {t("filters.low_quantity")} ·{" "}
                {counts.low_quantity}
              </Link>
            )}
          </div>
          <div className={inner}>
            {items.data.length === 0 ? (
              <EmptyNotice
                cat={query ? Cat.Searching : Cat.Archive}
                title={query ? t("list.noResults") : t(`list.empty.${filter}`)}
              />
            ) : (
              <Table aria-label={t("list.title")}>
                <TableHeader>
                  <TableRow>
                    <TableHead>{t("list.name")}</TableHead>
                    <TableHead className="text-right">{t("list.quantity")}</TableHead>
                    <TableHead className="hidden md:table-cell">SKU</TableHead>
                    <TableHead className="hidden md:table-cell">{t("list.code")}</TableHead>
                    <TableHead className="text-right">{t("list.retailPrice")}</TableHead>
                    <TableHead className="hidden text-right md:table-cell">
                      {t("list.saleValue")}
                    </TableHead>
                    <TableHead className="w-10" />
                  </TableRow>
                </TableHeader>
                <TableBody>
                  {items.data.map((i) => (
                    <TableRow key={i.id}>
                      <TableCell truncate className="max-w-72 whitespace-normal">
                        <Link href={`/inventory-items/${i.id}`}>{i.name}</Link>
                      </TableCell>
                      <TableCell
                        tone={i.below_minimum ? "destructive" : "default"}
                        className="text-right"
                      >
                        {i.quantity !== null &&
                          `${number(i.quantity, 3)}${i.unit_name ? ` ${i.unit_name}` : ""}`}
                      </TableCell>
                      <TableCell className="hidden md:table-cell">{i.sku}</TableCell>
                      <TableCell className="hidden md:table-cell">{i.article_number}</TableCell>
                      <TableCell className="text-right">
                        <RetailPrice item={i} currency={localCurrency} />
                      </TableCell>
                      <TableCell className="hidden text-right md:table-cell">
                        {i.sale_value !== null && money(i.sale_value, localCurrency)}
                      </TableCell>
                      <TableCell>
                        <RowActions item={i} />
                      </TableCell>
                    </TableRow>
                  ))}
                </TableBody>
              </Table>
            )}
            <Pagination links={items.links} neutral />
            <div className="flex flex-wrap justify-center gap-4 py-6 text-sm">
              {counts.archived > 0 && (
                <Link href="/inventory-items?filter=archived">{t("list.archived")}</Link>
              )}
              <Link href={`${IMPORT_PAGE}#delete-inventory`}>{t("list.clear")}</Link>
            </div>
          </div>
        </>
      )}
    </Panel>
  );
}
