import { useTranslation } from "react-i18next";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { money } from "@/lib/format";
import type { CorrectionSummary } from "@/types/invoices";

export function CorrectionSummaryTable({
  summary,
  currency,
}: {
  summary: Omit<CorrectionSummary, "original_number">;
  currency: string;
}) {
  const { t } = useTranslation("invoices");
  const rows = [
    ["base", "base"],
    ["vat", "vat"],
    ["total", "total"],
  ] as const;
  return (
    <section className="w-full max-w-xl">
      <h2 className="mb-2 text-lg">{t("correction.summary")}</h2>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead />
            <TableHead className="text-right">{t("correction.original")}</TableHead>
            <TableHead className="text-right">{t("correction.correction")}</TableHead>
            <TableHead className="text-right">{t("correction.after")}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map(([key, label]) => (
            <TableRow key={key}>
              <TableCell tone="muted">{t(`correction.${label}`)}</TableCell>
              <TableCell className="text-right">{money(summary.original[key], currency)}</TableCell>
              <TableCell className="text-right">
                {money(summary.correction[key], currency)}
              </TableCell>
              <TableCell className="text-right">{money(summary.after[key], currency)}</TableCell>
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </section>
  );
}
