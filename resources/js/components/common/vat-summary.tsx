import { useTranslation } from "react-i18next";
import { InfoIcon } from "@/components/icons";

import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import type { VatRow } from "@/types/documents";

export function VatSummary({
  rows,
  currency,
  className,
}: {
  rows: (Pick<VatRow, "rate" | "base" | "vat"> & Partial<Pick<VatRow, "vat_local">>)[];
  currency: string;
  className?: string;
}) {
  const { t } = useTranslation();
  const localCurrency = useLocalCurrency(currency);
  const foreign = currency !== localCurrency;
  return (
    <Table className={className}>
      <TableHeader>
        <TableRow>
          <TableHead variant="document">{t("vat.rate")}</TableHead>
          <TableHead variant="document" className="text-right">
            {t("vat.base")}
          </TableHead>
          <TableHead variant="document" className="text-right">
            {t("vat.vat")}
          </TableHead>
          {foreign && (
            <TableHead variant="document" className="text-right">
              <Tooltip>
                <TooltipTrigger render={<span className="inline-flex items-center gap-1" />}>
                  {t("vat.vatLocal", { currency: localCurrency })}
                  <InfoIcon className="size-3.5" />
                </TooltipTrigger>
                <TooltipContent className="max-w-xs">
                  {t("vat.localHint", { currency: localCurrency })}
                </TooltipContent>
              </Tooltip>
            </TableHead>
          )}
        </TableRow>
      </TableHeader>
      <TableBody>
        {rows.map((r) => (
          <TableRow key={r.rate}>
            <TableCell>{r.rate} %</TableCell>
            <TableCell className="text-right">{money(r.base, currency)}</TableCell>
            <TableCell className="text-right">{money(r.vat, currency)}</TableCell>
            {foreign && (
              <TableCell className="text-right">
                {r.vat_local === undefined ? "" : money(r.vat_local, localCurrency)}
              </TableCell>
            )}
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
