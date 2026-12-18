import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { MoveActions } from "@/features/inventory/components/move-actions";
import { isNegative } from "@/features/inventory/lib/inventory";
import { date, money, number } from "@/lib/format";
import type { InventoryMoveView } from "@/types/inventory";

export function MovesTable({
  moves,
  unitName,
  label,
  localCurrency,
}: {
  moves: InventoryMoveView[];
  unitName: string | null;
  label: string;
  localCurrency: string;
}) {
  const { t } = useTranslation("inventory");
  const unit = unitName ?? "";
  return (
    <Table aria-label={label}>
      <TableHeader>
        <TableRow>
          <TableHead>{t("moves.date")}</TableHead>
          <TableHead className="text-right">{t("moves.quantity")}</TableHead>
          <TableHead className="text-right">{t("moves.price")}</TableHead>
          <TableHead className="text-right">{t("moves.margin")}</TableHead>
          <TableHead>{t("moves.note")}</TableHead>
          <TableHead className="w-10" />
        </TableRow>
      </TableHeader>
      <TableBody>
        {moves.map((m) => (
          <TableRow key={m.id}>
            <TableCell>{date(m.moved_on)}</TableCell>
            <TableCell
              tone={isNegative(m.quantity) ? "destructive" : "primary"}
              className="text-right"
            >
              {number(m.quantity, 3)} {unit}
            </TableCell>
            <TableCell className="text-right">
              {money(m.price, localCurrency, { maximumFractionDigits: 5 })}
              {unit && `/${unit}`}
            </TableCell>
            <TableCell className="text-right">
              {m.margin !== null && `${number(m.margin, 1)} %`}
            </TableCell>
            <TableCell truncate className="max-w-64">
              {m.invoice_id ? (
                <Link href={`/invoices/${m.invoice_id}`}>
                  {t("moves.fromDocument")} {m.invoice_number ?? m.invoice_id}
                </Link>
              ) : m.expense_id ? (
                <Link href={`/expenses/${m.expense_id}`}>
                  {t("moves.fromDocument")} {m.expense_number ?? m.expense_id}
                </Link>
              ) : (
                m.private_note && (
                  <Tooltip>
                    <TooltipTrigger render={<span />}>{m.private_note}</TooltipTrigger>
                    <TooltipContent className="max-w-xs whitespace-pre-wrap">
                      {m.private_note}
                    </TooltipContent>
                  </Tooltip>
                )
              )}
            </TableCell>
            <TableCell>
              <MoveActions move={m} />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
