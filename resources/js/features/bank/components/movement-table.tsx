import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { date, money } from "@/lib/format";
import type { Movement } from "@/types/bank";
import { PaymentDocumentType } from "@/types/bank";
import { MovementOrigin } from "@/types/bank";

const movementPath = (m: Pick<Movement, "id">) => `/bank/movements/${m.id}`;

function Basis({ movement: m }: { movement: Movement }) {
  const { t } = useTranslation("bank");
  if (m.document?.type === PaymentDocumentType.Invoice)
    return <Link href={`/invoices/${m.document.id}`}>{m.document.number}</Link>;
  if (m.document?.type === PaymentDocumentType.Expense)
    return <Link href={`/expenses/${m.document.id}`}>{m.document.number}</Link>;
  if (m.origin === MovementOrigin.Manual) return <Link href={movementPath(m)}>{t("manual")}</Link>;
  if (m.unpaired)
    return (
      <Link href={movementPath(m)}>
        <Badge variant="destructive">{t("unpaired.badge")}</Badge>
      </Link>
    );
  return <span className="text-muted-foreground">{t("manual")}</span>;
}

export function MovementTable({
  movements,
  showAccount = false,
  showVs = true,
}: {
  movements: Movement[];
  showAccount?: boolean;
  showVs?: boolean;
}) {
  const { t } = useTranslation("bank");
  const reference = usePaymentReference();
  if (!movements.length) return <p className="py-4 text-muted-foreground">{t("noMovements")}</p>;
  return (
    <Table>
      <TableHeader>
        <TableRow>
          <TableHead>{t("columns.paidOn")}</TableHead>
          {showAccount && <TableHead>{t("columns.account")}</TableHead>}
          <TableHead className="text-right">{t("columns.amount")}</TableHead>
          <TableHead>{t("columns.basis")}</TableHead>
          {showVs && <TableHead>{reference.short}</TableHead>}
          <TableHead>{t("columns.counterparty")}</TableHead>
          <TableHead>{t("columns.note")}</TableHead>
        </TableRow>
      </TableHeader>
      <TableBody>
        {movements.map((m) => (
          <TableRow key={m.id}>
            <TableCell className="whitespace-nowrap">{date(m.paid_on)}</TableCell>
            {showAccount && (
              <TableCell>
                <Link href={`/bank/accounts/${m.bank_account_id}`}>{m.bank_account_name}</Link>
              </TableCell>
            )}
            <TableCell
              tone={m.amount.startsWith("-") ? "destructive" : "primary"}
              className="text-right"
            >
              {money(m.amount, m.currency)}
            </TableCell>
            <TableCell>
              <Basis movement={m} />
            </TableCell>
            {showVs && <TableCell>{m.payment_reference}</TableCell>}
            <TableCell>
              {m.contact_id ? (
                <Link href={`/contacts/${m.contact_id}`}>{m.contact_name ?? m.counterparty}</Link>
              ) : (
                <span>
                  {m.counterparty}
                  {m.counterparty_account && (
                    <span className="ml-1 text-xs text-muted-foreground">
                      {m.counterparty_account}
                    </span>
                  )}
                </span>
              )}
            </TableCell>
            <TableCell tone="muted" truncate className="max-w-64">
              {m.note}
            </TableCell>
          </TableRow>
        ))}
      </TableBody>
    </Table>
  );
}
