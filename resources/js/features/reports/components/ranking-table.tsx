import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { Table, TableBody, TableCaption, TableCell, TableRow } from "@/components/ui/table";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import type { RankingRow } from "@/types/reports";
import { RankingKind } from "@/types/reports";

export function RankingTable({ rows, kind }: { rows: RankingRow[]; kind: RankingKind }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("reports");
  const invoices = kind === RankingKind.Customers || kind === RankingKind.Debtors;
  return (
    <Table>
      {(kind === RankingKind.Debtors || kind === RankingKind.Creditors) && (
        <TableCaption>{t("rankings.openValue")}</TableCaption>
      )}
      <TableBody>
        {rows.map((r, i) => (
          <TableRow key={`${r.contact_id ?? r.name}`}>
            <TableCell tone="muted" className="w-8">
              {i + 1}.
            </TableCell>
            <TableCell>
              {r.contact_id ? (
                <Link href={`/contacts/${r.contact_id}`}>{r.name || t("rankings.unnamed")}</Link>
              ) : (
                r.name || t("rankings.unnamed")
              )}
              <div className="text-xs text-muted-foreground">
                {invoices
                  ? t("rankings.invoiceCount", { count: r.count })
                  : t("rankings.expenseCount", { count: r.count })}
              </div>
            </TableCell>
            <TableCell className="text-right">{money(r.amount, localCurrency)}</TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
