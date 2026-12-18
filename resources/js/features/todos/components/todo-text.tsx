import { usePaymentReference } from "@/features/payments/lib/use-payment-reference";
import { TodoCreatedAs } from "@/types/todos";
import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { date, money } from "@/lib/format";
import type { TodoView } from "@/types/todos";
import { TodoKind } from "@/types/todos";

export function TodoText({ todo: x }: { todo: TodoView }) {
  const { t } = useTranslation("todos");
  const reference = usePaymentReference();
  const localCurrency = useLocalCurrency();
  switch (x.kind) {
    case TodoKind.UnpairedPayment:
      return (
        <>
          {t(x.movement?.amount.startsWith("-") ? "kind.unpaid_outgoing" : "kind.unpaid_incoming", {
            amount: x.movement ? money(x.movement.amount, x.movement.currency) : "",
          })}
          {x.movement && (
            <span className="text-muted-foreground">
              {" "}
              · {x.movement.counterparty ?? x.movement.counterparty_account ?? "—"}
              {x.movement.payment_reference &&
                ` · ${reference.short} ${x.movement.payment_reference}`}{" "}
              ·{" "}
              <Link href={`/bank/accounts/${x.movement.bank_account_id}`}>
                {x.movement.bank_account_name}
              </Link>
            </span>
          )}
        </>
      );
    case TodoKind.ExpenseDue:
    case TodoKind.InvoiceOverdue:
      return (
        <>
          {x.kind === TodoKind.ExpenseDue && x.expense_id ? (
            <Link href={`/expenses/${x.expense_id}`}>
              {t("kind.expense_due", { number: x.expense_number ?? "", date: date(x.due_on) })}
            </Link>
          ) : null}
          {x.kind === TodoKind.InvoiceOverdue && x.invoice_id ? (
            <Link href={`/invoices/${x.invoice_id}`}>
              {t("kind.invoice_overdue", { number: x.invoice_number ?? "" })}
            </Link>
          ) : null}
          <span className="text-muted-foreground">
            {x.counterparty && ` · ${x.counterparty}`}
            {x.amount !== null && ` · ${money(x.amount, x.currency ?? localCurrency)}`}
            {x.kind === TodoKind.ExpenseDue && x.amount !== null && ` ${t("excludingVat")}`}
          </span>
        </>
      );
    case TodoKind.ProformaPaid:
      return (
        <>
          <Link href={`/invoices/${x.invoice_id}`}>
            {t("kind.proforma_paid", { number: x.invoice_number ?? "" })}
          </Link>
          <span className="text-muted-foreground">
            {x.counterparty && ` · ${x.counterparty}`}
            {x.amount !== null && ` · ${money(x.amount, x.currency ?? localCurrency)}`}
          </span>{" "}
          <Link href={`/invoices/create?proforma_id=${x.invoice_id}`}>
            {t("kind.issue_final_invoice")}
          </Link>
        </>
      );
    case TodoKind.EetSaleRejected:
      return (
        <Link href={`/invoices/${x.invoice_id}`}>
          {t("kind.eet_sale_rejected", { number: x.invoice_number ?? "" })}
        </Link>
      );
    case TodoKind.EetSaleUnsent:
      return (
        <Link href={`/invoices/${x.invoice_id}`}>
          {t("kind.eet_sale_unsent", { number: x.invoice_number ?? "" })}
        </Link>
      );
    case TodoKind.EetCertificate:
      return <Link href="/settings/eet/edit">{t("kind.eet_certificate")}</Link>;
    case TodoKind.DealNextStep:
      return (
        <Link href={`/deals/${x.deal_id}`}>
          {t("kind.deal_next_step", {
            deal: x.deal_name ?? "",
            step: x.step_name ?? "",
            date: date(x.due_on),
          })}
        </Link>
      );
    default:
      return (
        <>
          {x.created_as === TodoCreatedAs.Draft
            ? t("kind.recurring_draft", { name: x.expense_generator_name ?? "" })
            : t("kind.recurring_expense", {
                name: x.expense_generator_name ?? "",
                number: x.expense_number ?? "",
              })}
          {x.expense_id && (
            <>
              {" "}
              <Link href={`/expenses/${x.expense_id}`}>
                {x.created_as === TodoCreatedAs.Draft ? t("openDraft") : x.expense_number}
              </Link>
            </>
          )}
        </>
      );
  }
}
