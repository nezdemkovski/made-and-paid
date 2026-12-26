import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import { t as translate } from "@/i18n";
import { eventLabel } from "@/lib/labels";
import type { EventView } from "@/types/events";
import { EventActorKind, EventName } from "@/types/events";

const statementDetail = (detail: string) => {
  try {
    const d = JSON.parse(detail) as {
      account: string;
      imported: number;
      paired: number;
      unpaired: number;
    };
    return translate("todos:eventLog.statement", d);
  } catch {
    return detail;
  }
};

export function EventList({
  events,
  showInvoice = true,
  showTotal = false,
  timeOnly = false,
}: {
  events: EventView[];
  showInvoice?: boolean;
  showTotal?: boolean;
  timeOnly?: boolean;
}) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation();
  const { relativeDateTime } = useCompanyClock();
  return (
    <ul className="@container px-1">
      {events.map((e) => {
        const at = relativeDateTime(e.created_at);
        const currency = e.document_currency ?? undefined;
        return (
          <li
            key={e.id}
            className="relative flex flex-col gap-1 border-l border-input py-3 pl-5 text-sm before:absolute before:top-4.5 before:-left-1.5 before:size-3 before:rounded-full before:border before:border-control before:bg-card first:before:border-ink first:before:bg-secondary last:border-transparent @lg:flex-row @lg:gap-4"
          >
            <time className="flex-none text-xs font-medium text-muted-foreground tabular-nums @lg:w-34 @lg:pt-0.5">
              {!timeOnly && <span className="font-bold text-foreground">{at.date} </span>}
              {at.time}
            </time>
            <div className="min-w-0 flex-1 wrap-anywhere">
              {e.name === EventName.InvoiceEmailed && e.detail === "OZG-RE"
                ? t("event.ozgHistory")
                : eventLabel(e.name)}
              {e.name === EventName.InvoiceCreatedFromTemplate && e.detail && ` ${e.detail}`}
              {e.name === EventName.InvoicePaymentAdded &&
                e.detail &&
                ` (${money(e.detail, currency ?? localCurrency)})`}
              {e.name === EventName.ExpensePaymentAdded &&
                e.detail &&
                ` ${money(e.detail, currency ?? localCurrency)}`}
              {e.name === EventName.ExpenseCreatedRecurring && e.detail && ` ${e.detail}`}
              {e.name === EventName.BankStatementImported && e.detail && (
                <span className="text-muted-foreground"> · {statementDetail(e.detail)}</span>
              )}
              {showInvoice && e.invoice_id && (
                <>
                  {" "}
                  <Link href={`/invoices/${e.invoice_id}`}>
                    {e.invoice_number ?? t("event.invoiceFallback")}
                  </Link>
                </>
              )}
              {showInvoice && e.expense_id && (
                <>
                  {" "}
                  <Link href={`/expenses/${e.expense_id}`}>
                    {e.expense_number ?? t("event.expenseFallback")}
                  </Link>
                </>
              )}
              {showInvoice && e.estimate_id && (
                <>
                  {" "}
                  <span className="text-muted-foreground">•</span>{" "}
                  <Link href={`/estimates/${e.estimate_id}`}>
                    {e.estimate_number ?? t("event.estimateFallback")}
                  </Link>
                </>
              )}
              {e.contact_id && e.contact_name && (
                <>
                  {" "}
                  <span className="text-muted-foreground">•</span>{" "}
                  <Link href={`/contacts/${e.contact_id}`}>{e.contact_name}</Link>
                </>
              )}
              {showTotal && e.document_total !== null && (
                <>
                  {" "}
                  <span className="text-muted-foreground">•</span>{" "}
                  <span className="text-muted-foreground">
                    {translate("todos:eventLog.total", {
                      amount: money(e.document_total, currency ?? localCurrency),
                    })}
                  </span>
                </>
              )}
              {e.actor && (
                <div className="mt-1 text-xs text-muted-foreground wrap-anywhere">
                  {e.actor.kind === EventActorKind.System
                    ? t("event.systemActor")
                    : e.actor.kind === EventActorKind.API
                      ? t("event.apiActor", { name: e.actor.name })
                      : e.actor.name}
                </div>
              )}
            </div>
          </li>
        );
      })}
    </ul>
  );
}
