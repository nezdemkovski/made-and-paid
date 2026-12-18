import { Link } from "@inertiajs/react";
import { FilePlusIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import type { UninvoicedContact } from "@/types/contacts";

export function UninvoicedTable({ rows }: { rows: UninvoicedContact[] }) {
  const { t } = useTranslation("subjects");
  const currency = useLocalCurrency();
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>{t("uninvoiced.name")}</TableHead>
          <TableHead className="text-right">{t("uninvoiced.daysSince")}</TableHead>
          <TableHead className="hidden text-right md:table-cell">
            {t("uninvoiced.averageInterval")}
          </TableHead>
          <TableHead className="hidden text-right md:table-cell">
            {t("uninvoiced.averageAmount")}
          </TableHead>
          <TableHead />
        </TableRow>
      </TableHeader>
      <TableBody>
        {rows.map((r) => (
          <TableRow key={r.id}>
            <TableCell truncate className="max-w-64">
              <Link href={`/contacts/${r.id}`}>{r.name}</Link>
            </TableCell>
            <TableCell className="text-right">{r.days_since}</TableCell>
            <TableCell className="hidden text-right md:table-cell">{r.average_interval}</TableCell>
            <TableCell className="hidden text-right md:table-cell">
              {money(r.average_amount, currency)}
            </TableCell>
            <TableCell className="text-right">
              <ButtonLink variant="outline" size="sm" href={`/invoices/create?contact_id=${r.id}`}>
                <FilePlusIcon data-icon="inline-start" className="text-primary" />
                {t("uninvoiced.issue")}
              </ButtonLink>
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}

export function UninvoicedSummary({ rows }: { rows: UninvoicedContact[] }) {
  const { t } = useTranslation("subjects");
  const currency = useLocalCurrency();
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>{t("uninvoiced.contact")}</TableHead>
          <TableHead className="text-right">{t("uninvoiced.averageInvoice")}</TableHead>
          <TableHead className="text-right">{t("uninvoiced.daysVsAverage")}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {rows.map((r) => (
          <TableRow key={r.id}>
            <TableCell truncate className="max-w-48">
              <Link href={`/contacts/${r.id}`}>{r.name}</Link>
            </TableCell>
            <TableCell className="text-right">{money(r.average_amount, currency)}</TableCell>
            <TableCell className="text-right">
              {t("uninvoiced.versus", { days: r.days_since, average: r.average_interval })}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
