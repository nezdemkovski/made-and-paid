import { BanknoteIcon } from "@/components/icons";
import { Link } from "@inertiajs/react";
import {
  ArrowDownLeftIcon,
  ArrowUpRightIcon,
  CheckIcon,
  ChevronRightIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Cat } from "@/components/layout/cats";
import { money } from "@/lib/format";
import { cn } from "cn";
import { WidgetSize } from "@/types/dashboard";
import type { OwedSums, UnpaidOverview } from "@/types/dashboard";

function Receipts() {
  return (
    <svg
      aria-hidden
      className="pointer-events-none absolute -right-2 -bottom-3 -z-10 w-1/4 rotate-12 @2xl:max-w-25 @5xl:max-w-32"
      viewBox="0 0 105 145"
      fill="none"
      stroke="var(--ink)"
      strokeWidth="3"
      strokeLinejoin="round"
      strokeLinecap="round"
    >
      <path d="m27 30 8-7 7 6 8-8 9 6 8-9 10 5 8-6 14 112-66 3Z" fill="var(--color-gold)" />
      <path d="m11 10 9 7 8-6 9 8 9-6 9 8 9-6 9 7 8-7-10 125-72-6Z" fill="var(--color-paper)" />
      <path
        d="m26 35 33 4m-34 6 20 2M17 60l45 5M16 70l17 2m17 2 11 1m-46 5 24 2m10 1 11 1m-46 6 20 2m14 1 11 1"
        strokeWidth="2.4"
      />
      <path d="m14 102 46 4" strokeDasharray="3 5" strokeWidth="2" />
      <path d="m32 110 25 3" />
      <circle cx="61" cy="112" r="23" fill="var(--color-mint)" />
      <circle cx="61" cy="112" r="18" strokeWidth="1.5" />
      <path d="m51 111 7 7 12-15" strokeWidth="4" />
    </svg>
  );
}

function balanceCat(sums: OwedSums, incoming: boolean) {
  if (!incoming) return sums.overdue_count > 0 ? Cat.OverdueCalendar : null;
  if (sums.unpaid_count === 0) return Cat.Resting;
  if (sums.overdue_count === 0) return Cat.Running;
  return sums.overdue_count === sums.unpaid_count ? Cat.OverdueHourglass : Cat.Overdue;
}

function Balance({
  href,
  sums,
  refunds,
  currency,
}: {
  href: "/invoices" | "/expenses";
  sums: OwedSums;
  refunds?: OwedSums | null;
  currency: string;
}) {
  const { t } = useTranslation("dashboard");
  const incoming = href === "/invoices";
  const cat = balanceCat(sums, incoming);
  const Icon = incoming ? ArrowDownLeftIcon : ArrowUpRightIcon;
  const name = incoming ? t("invoices") : t("expenses");
  return (
    <section className={cn("banknote group", !incoming && "banknote-out")}>
      {cat ? (
        <img src={cat} alt="" draggable={false} className="banknote-portrait" />
      ) : (
        <Receipts />
      )}
      <Link
        href={`${href}?filter=unpaid`}
        className={cn(
          "flex min-w-0 flex-col justify-center gap-1 text-summary-foreground after:absolute after:inset-0 focus-visible:after:ring-2 focus-visible:after:ring-inset",
          cat ? "col-span-8 @md:col-span-7" : "col-span-9",
        )}
      >
        <h3 className="flex items-center gap-2 text-base font-semibold @md:text-section">
          <span className="grid size-7 place-items-center rounded-full bg-ink text-paper transition-transform motion-safe:group-hover:-rotate-12">
            <Icon className="size-4.5" />
          </span>
          <span className="sr-only">{name}</span>
          <span aria-hidden>{t(incoming ? "incoming" : "outgoing")}</span>
          <span className="text-body font-medium" aria-hidden>
            ({sums.unpaid_count})
          </span>
        </h3>
        <span className="sr-only">
          {t("unpaid")} ({sums.unpaid_count})
        </span>
        <p className="font-heading text-balance-amount leading-tight font-extrabold tracking-tighter tabular-nums wrap-anywhere">
          {money(sums.unpaid, currency)}
        </p>
        {refunds && refunds.unpaid_count > 0 && (
          <span className="text-body font-medium tabular-nums wrap-anywhere">
            {t("refunds")} ({refunds.unpaid_count}): {money(refunds.unpaid, currency)}
          </span>
        )}
      </Link>
      {sums.overdue_count > 0 ? (
        <Link href={`${href}?filter=overdue`} className="banknote-ribbon">
          <span className="size-2 rounded-full bg-vermilion" />
          <span className="sr-only">{name}</span>
          {t("overdue")} ({sums.overdue_count})
          <span className="flex min-w-0 items-center gap-1 font-bold tabular-nums wrap-anywhere">
            {money(sums.overdue, currency)}
            <ChevronRightIcon className="size-4 shrink-0" />
          </span>
        </Link>
      ) : (
        <span className="col-span-full mt-4 flex w-fit items-center gap-1 py-1.5 text-body font-medium @md:col-span-7">
          <CheckIcon className="size-4" />
          {t("clear")}
        </span>
      )}
    </section>
  );
}

export function UnpaidInvoicesAndExpensesWidget({
  data,
  currency,
  size,
}: {
  size: WidgetSize;
  data: UnpaidOverview;
  currency: string;
}) {
  const { t } = useTranslation("dashboard");
  if (size === WidgetSize.Small) {
    const { invoices, expenses } = data;
    const amount = (v: string) => money(v, currency);
    return (
      <section
        aria-label={t("panels.unpaid_invoices_and_expenses")}
        className="flex h-full flex-col gap-3 pb-1"
      >
        {[invoices, expenses].map((s, i) => {
          if (!s) return null;
          const href = i ? "/expenses" : "/invoices";
          return (
            <div
              key={href}
              className={cn(
                "flex flex-1 flex-col justify-center gap-1 rounded-2xl border-2 border-summary-border px-4 py-2 text-summary-foreground shadow-key",
                i ? "bg-payable" : "bg-receivable",
              )}
            >
              <Link
                href={href + "?filter=unpaid"}
                className="flex items-center justify-between gap-2 text-summary-foreground"
              >
                <h3 className="flex items-center gap-1 text-body">
                  {i ? (
                    <ArrowUpRightIcon className="size-4" />
                  ) : (
                    <ArrowDownLeftIcon className="size-4" />
                  )}
                  {t(i ? "expenses" : "invoices")} <span aria-hidden>({s.unpaid_count})</span>
                </h3>
                <span className="text-right font-heading text-lg @md/slot:text-xl font-bold tabular-nums wrap-anywhere">
                  {amount(s.unpaid)}
                </span>
              </Link>
              {!i && data.refunds && data.refunds.unpaid_count > 0 && (
                <Link
                  className="flex justify-between gap-2 text-body text-summary-foreground"
                  href={href + "?filter=unpaid"}
                >
                  {t("refunds")} ({data.refunds.unpaid_count})
                  <span>{amount(data.refunds.unpaid)}</span>
                </Link>
              )}
              {s.overdue_count > 0 ? (
                <Link
                  className="flex justify-between gap-2 text-body text-summary-foreground"
                  href={href + "?filter=overdue"}
                >
                  {t("overdue")} ({s.overdue_count})<span>{amount(s.overdue)}</span>
                </Link>
              ) : (
                <span className="text-body">{t("clear")}</span>
              )}
            </div>
          );
        })}
      </section>
    );
  }
  return (
    <section
      aria-label={t("panels.unpaid_invoices_and_expenses")}
      className="@container h-full pb-1"
    >
      <div
        className={cn(
          "grid h-full auto-rows-fr gap-4",
          data.invoices &&
            data.expenses &&
            "@3xl:grid-cols-[1.4fr_1fr] @4xl:grid-cols-[1.55fr_1fr]",
        )}
      >
        {data.invoices && (
          <Balance
            href="/invoices"
            sums={data.invoices}
            refunds={data.refunds}
            currency={currency}
          />
        )}
        {data.expenses && <Balance href="/expenses" sums={data.expenses} currency={currency} />}
      </div>
    </section>
  );
}

UnpaidInvoicesAndExpensesWidget.field = "unpaid" as const;
UnpaidInvoicesAndExpensesWidget.icon = BanknoteIcon;
UnpaidInvoicesAndExpensesWidget.artwork = () => (
  <>
    <rect x="32" y="25" width="48" height="48" rx="6" className="fill-gold" />
    <rect x="88" y="25" width="48" height="48" rx="6" className="fill-lilac" />
    <path d="M51 34 41 44V35m0 9h9m48 0 10-10h-9m9 0v9" />
    <path strokeWidth="5" d="M42 59h25m32 0h19" />
  </>
);

UnpaidInvoicesAndExpensesWidget.frameless = true;
