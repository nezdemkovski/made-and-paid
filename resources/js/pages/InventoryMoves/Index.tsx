import { Fragment, useState } from "react";
import { Link, router } from "@inertiajs/react";
import { ChevronLeftIcon, ChevronRightIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { MovesTable } from "@/features/inventory/components/moves-table";
import { isZero } from "@/features/inventory/lib/inventory";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { monthName, number } from "@/lib/format";
import { cn } from "cn";
import type { InventoryMoveView } from "@/types/inventory";

interface InventoryMonth {
  year: number;
  month: number;
}

interface InventoryOverviewItem {
  inventory_item_id: number;
  name: string;
  unit_name: string | null;
  count: number;
  received: string;
  issued: string;
  margin: string | null;
  moves: InventoryMoveView[];
}

interface InventoryMovesOverview extends InventoryMonth {
  previous: InventoryMonth;
  next: InventoryMonth;
  years: number[];
  items: InventoryOverviewItem[];
}

interface Props {
  overview: InventoryMovesOverview;
}

const MONTHS = Array.from({ length: 12 }, (_, i) => i + 1);

const go = (year: number, month: number) =>
  router.get("/inventory-moves", { year, month }, { preserveScroll: true });

const monthHref = (m: InventoryMonth) => `/inventory-moves?year=${m.year}&month=${m.month}`;

export default function Index({ overview: data }: Props) {
  const { t } = useTranslation("inventory");
  const localCurrency = useLocalCurrency();
  const [open, setOpen] = useState<Set<number>>(new Set());
  const toggle = (id: number) =>
    setOpen((s) => {
      const next = new Set(s);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });

  return (
    <Panel>
      <PageHeader
        actions={
          <div className="flex flex-wrap items-center gap-2">
            <ButtonLink
              variant="ghost"
              size="icon"
              href={monthHref(data.previous)}
              preserveScroll
              aria-label={t("moves.previousMonth")}
            >
              <ChevronLeftIcon />
            </ButtonLink>
            <NativeSelect
              aria-label={t("moves.month")}
              value={data.month}
              onChange={(e) => go(data.year, Number(e.target.value))}
            >
              {MONTHS.map((m) => (
                <NativeSelectOption key={m} value={m}>
                  {monthName(m)}
                </NativeSelectOption>
              ))}
            </NativeSelect>
            <NativeSelect
              aria-label={t("moves.year")}
              value={data.year}
              onChange={(e) => go(Number(e.target.value), data.month)}
            >
              {data.years.map((y) => (
                <NativeSelectOption key={y} value={y}>
                  {y}
                </NativeSelectOption>
              ))}
            </NativeSelect>
            <ButtonLink
              variant="ghost"
              size="icon"
              href={monthHref(data.next)}
              preserveScroll
              aria-label={t("moves.nextMonth")}
            >
              <ChevronRightIcon />
            </ButtonLink>
          </div>
        }
      />
      <div className={cn(inner, "py-4")}>
        {data.items.length === 0 ? (
          <EmptyNotice cat={Cat.Archive} title={t("moves.empty")} />
        ) : (
          <Table aria-label={t("moves.title")}>
            <TableHeader>
              <TableRow>
                <TableHead>{t("moves.item")}</TableHead>
                <TableHead className="text-right">{t("moves.count")}</TableHead>
                <TableHead className="text-right">{t("moves.margin")}</TableHead>
                <TableHead className="text-right">{t("moves.received")}</TableHead>
                <TableHead className="text-right">{t("moves.issued")}</TableHead>
                <TableHead />
              </TableRow>
            </TableHeader>
            <TableBody>
              {data.items.map((i) => (
                <Fragment key={i.inventory_item_id}>
                  <TableRow>
                    <TableCell className="whitespace-normal">
                      <Link href={`/inventory-items/${i.inventory_item_id}`}>{i.name}</Link>
                    </TableCell>
                    <TableCell className="text-right">{i.count}</TableCell>
                    <TableCell className="text-right">
                      {i.margin !== null && `${number(i.margin, 1)} %`}
                    </TableCell>
                    <TableCell tone="primary" className="text-right">
                      {!isZero(i.received) && `+${number(i.received, 3)} ${i.unit_name ?? ""}`}
                    </TableCell>
                    <TableCell tone="destructive" className="text-right">
                      {!isZero(i.issued) && `${number(i.issued, 3)} ${i.unit_name ?? ""}`}
                    </TableCell>
                    <TableCell className="text-right">
                      <Button
                        variant="link"
                        size="sm"
                        aria-expanded={open.has(i.inventory_item_id)}
                        onClick={() => toggle(i.inventory_item_id)}
                      >
                        {open.has(i.inventory_item_id) ? t("moves.collapse") : t("moves.expand")}
                      </Button>
                    </TableCell>
                  </TableRow>
                  {open.has(i.inventory_item_id) && (
                    <TableRow>
                      <TableCell colSpan={6} variant="expanded">
                        <MovesTable
                          moves={i.moves}
                          unitName={i.unit_name}
                          label={t("moves.itemMoves", { name: i.name })}
                          localCurrency={localCurrency}
                        />
                      </TableCell>
                    </TableRow>
                  )}
                </Fragment>
              ))}
            </TableBody>
          </Table>
        )}
      </div>
    </Panel>
  );
}
