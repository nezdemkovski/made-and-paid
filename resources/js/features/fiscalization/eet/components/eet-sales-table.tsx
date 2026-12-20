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
import { EetStatusBadge } from "@/features/fiscalization/eet/components/eet-status";
import { dateTime, money } from "@/lib/format";
import { EetSaleKind } from "@/types/eet";
import type { EetSaleView } from "@/types/eet";

const CZK = "CZK";
const SHOWN_CHARACTERS = 8;

function Shortened({ text }: { text: string }) {
  if (text.length <= SHOWN_CHARACTERS) {
    return <span className="font-mono text-xs">{text}</span>;
  }
  return (
    <Tooltip>
      <TooltipTrigger render={<span className="font-mono text-xs" aria-label={text} />}>
        {`${text.slice(0, SHOWN_CHARACTERS)}…`}
      </TooltipTrigger>
      <TooltipContent>
        <span className="font-mono">{text}</span>
      </TooltipContent>
    </Tooltip>
  );
}

export function EetSalesTable({ sales }: { sales: EetSaleView[] }) {
  const { t } = useTranslation("eet");
  return (
    <Table variant="receipt">
      <TableHeader>
        <TableRow>
          <TableHead>{t("sales.number")}</TableHead>
          <TableHead>{t("sales.client")}</TableHead>
          <TableHead>{t("sales.soldAt")}</TableHead>
          <TableHead className="text-right">{t("sales.total")}</TableHead>
          <TableHead>{t("sales.status")}</TableHead>
          <TableHead>{t("sales.pok")}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {sales.map((s) => (
          <TableRow key={s.id}>
            <TableCell entry="title">
              <Link href={`/invoices/${s.invoice_id}`}>{s.number}</Link>
              {s.kind === EetSaleKind.Storno && (
                <span className="text-muted-foreground"> · {t(`kind.${s.kind}`)}</span>
              )}
            </TableCell>
            <TableCell tone="muted">{s.client_name}</TableCell>
            <TableCell
              caption={t("sales.soldAt")}
            >{`${dateTime(s.sold_at).date} ${dateTime(s.sold_at).time}`}</TableCell>
            <TableCell entry="amount" className="text-right">
              {money(s.total, CZK)}
            </TableCell>
            <TableCell>
              <EetStatusBadge status={s.status} />
            </TableCell>
            <TableCell caption={t("sales.pok")}>
              <Shortened text={s.pok ?? s.error ?? ""} />
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
