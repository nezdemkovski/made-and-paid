import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { cn } from "cn";

import { ReceiptMark } from "@/components/layout/brand";
import { inner, Panel } from "@/components/layout/page";
import { money } from "@/lib/format";
import { ListKind } from "@/types/lists";

export function DocumentDesk({
  kind,
  title,
  party,
  status,
  amount,
  balance,
  paid,
  currency,
  summary,
  actions,
  children,
}: {
  kind: ListKind;
  title: ReactNode;
  party: string | null;
  status: ReactNode;
  amount: string;
  balance?: string;
  paid?: boolean;
  currency: string;
  summary?: ReactNode;
  actions: ReactNode;
  children: ReactNode;
}) {
  const { t } = useTranslation("shell");
  return (
    <>
      <div className="grid min-w-0 items-start gap-y-4 md:gap-x-5 lg:grid-cols-[minmax(0,1fr)_20rem] document-columns lg:gap-y-0 2xl:grid-cols-[minmax(0,1fr)_22rem]">
        <header
          className={cn(
            inner,
            "relative min-w-0 pt-1 md:pt-0 lg:rounded-t-2xl lg:border lg:border-b-0 lg:bg-card lg:py-6",
          )}
        >
          <h1 className="text-title font-extrabold tracking-tight wrap-anywhere">{title}</h1>
          {party && <p className="mt-1 font-semibold wrap-anywhere lg:hidden">{party}</p>}
          {status}
        </header>
        <aside className="mx-3 min-w-0 overflow-clip rounded-2xl border border-input bg-card shadow-sheet md:mx-0 lg:sticky lg:top-20 desk:top-6 lg:col-start-2 lg:row-span-2 lg:row-start-1">
          <div
            className={cn(
              "receipt-head relative isolate p-5 text-ink",
              paid
                ? "bg-mint"
                : kind === ListKind.Expenses
                  ? "bg-lilac"
                  : kind === ListKind.Estimates
                    ? "bg-peach"
                    : "bg-secondary",
            )}
          >
            <div className="flex items-center justify-between gap-2">
              <div className="min-w-0">
                <p className="text-sm font-semibold">
                  {balance !== undefined ? t("desk.balance") : t("desk.total")}
                </p>
                <p className="font-heading text-3xl leading-tight font-extrabold tracking-tight tabular-nums wrap-anywhere">
                  {money(balance ?? amount, currency)}
                </p>
              </div>
              <ReceiptMark />
            </div>
            {summary && (
              <div className="mt-4 border-t border-dashed border-ink/40 pt-3">{summary}</div>
            )}
          </div>
          <div className="p-4 pt-5">{actions}</div>
        </aside>
        <Panel className="min-w-0 lg:col-start-1 lg:row-start-2 lg:rounded-t-none">
          {children}
        </Panel>
      </div>
    </>
  );
}
