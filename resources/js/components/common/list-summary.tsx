import { Link } from "@inertiajs/react";
import type { IconComponent } from "@/components/icons";
import { ArrowUpRightIcon, CheckIcon, ChevronDownIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";
import { cn } from "cn";

import { ReceiptMark } from "@/components/layout/brand";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
} from "@/components/ui/dropdown-menu";
import { Skeleton } from "@/components/ui/skeleton";
import { money } from "@/lib/format";
import { ListKind } from "@/types/lists";

export type ListView = {
  key: string;
  title: string;
  icon: IconComponent;
  href: string;
  active: boolean;
  note?: string;
  count?: number;
  amount?: string;
  danger?: boolean;
};

export function ListSummary({
  views,
  noun,
  currency,
  label,
  only,
  fallback,
}: {
  views: ListView[];
  noun: ListKind;
  currency: string;
  label: string;
  only?: string[];
  fallback?: string;
}) {
  const { t } = useTranslation();
  const selected = views.find((view) => view.active);
  const attention = views.find((view) => view.danger && view.count && !view.active);
  const color =
    noun === ListKind.Expenses
      ? "bg-payable"
      : noun === ListKind.Estimates
        ? "bg-estimate"
        : "bg-receivable";
  const visit = { only, preserveScroll: true, preserveState: only !== undefined };
  return (
    <section
      aria-label={label}
      className={cn(
        "relative mb-4 flex min-w-0 flex-wrap items-stretch overflow-hidden rounded-2xl border border-current/15 text-summary-foreground shadow-sheet",
        color,
      )}
    >
      <div className="relative isolate flex min-w-0 flex-1 flex-wrap items-center gap-x-3 gap-y-2 p-3 sm:gap-x-5 sm:px-5">
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                variant="view"
                size="view"
                aria-label={`${label} · ${selected?.title ?? fallback ?? ""}`}
              />
            }
          >
            {selected && <selected.icon className="size-4.5" />}
            <span className="truncate">{selected?.title ?? fallback ?? label}</span>
            {selected?.count !== undefined && (
              <span className="rounded-full bg-current/10 px-2 text-sm leading-6 tabular-nums">
                {selected.count}
              </span>
            )}
            <ChevronDownIcon className="transition-transform group-aria-expanded/button:rotate-180" />
          </DropdownMenuTrigger>
          <DropdownMenuContent sideOffset={8} className="w-100 max-w-(--available-width) p-1.5">
            {views.map((view) => (
              <DropdownMenuItem
                key={view.key}
                variant="navigation"
                aria-current={view.active ? "page" : undefined}
                render={<Link href={view.href} {...visit} />}
              >
                <span
                  className={cn(
                    "grid size-8 shrink-0 place-items-center rounded-full",
                    view.active ? cn(color, "text-summary-foreground") : "bg-paper text-ink",
                  )}
                >
                  {view.active ? (
                    <CheckIcon className="size-4" />
                  ) : (
                    <view.icon className="size-4" />
                  )}
                </span>
                <span className="flex min-w-0 flex-1 flex-col gap-0.5">
                  <span className="flex flex-wrap items-center gap-x-2 text-sm font-bold">
                    {view.title}
                    {view.count !== undefined && (
                      <span className="text-xs font-medium text-muted-foreground">
                        {view.count}
                      </span>
                    )}
                  </span>
                  {view.note && <span className="text-xs text-muted-foreground">{view.note}</span>}
                </span>
                {view.amount !== undefined && (
                  <span
                    className={cn(
                      "max-w-1/2 text-right text-sm font-bold tabular-nums wrap-anywhere",
                      view.danger && !!view.count && "text-destructive",
                    )}
                  >
                    {money(view.amount, currency)}
                  </span>
                )}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
        {selected && (
          <div
            className="flex min-w-0 flex-1 basis-30 flex-col items-end gap-0.5 sm:items-start"
            aria-live="polite"
          >
            {selected.amount !== undefined ? (
              <strong className="font-heading text-lg leading-tight font-extrabold tracking-tight tabular-nums wrap-anywhere sm:text-2xl">
                {money(selected.amount, currency)}
              </strong>
            ) : (
              selected.count === undefined && <Skeleton className="h-6 w-28 sm:h-7.5" />
            )}
            <span className="text-xs font-medium text-summary-foreground/90">
              {selected.count !== undefined && (
                <span className="sr-only">{t(`count.${noun}`, { count: selected.count })} </span>
              )}
              {selected.note}
            </span>
          </div>
        )}
        <div className="pointer-events-none absolute inset-y-0 right-0 -z-10 hidden w-2/5 items-center justify-end overflow-hidden pr-7 lg:flex">
          <div className="relative -rotate-12">
            <ReceiptMark />
          </div>
        </div>
      </div>
      {attention && (
        <Link
          href={attention.href}
          {...visit}
          className="flex w-full flex-wrap items-center gap-x-3 gap-y-1 border-t border-dashed border-current/40 bg-summary-chip px-3 py-2 text-sm text-summary-foreground transition-colors hover:border-current sm:w-auto sm:min-w-52 sm:border-t-0 sm:border-l sm:px-5 sm:py-3"
        >
          <span className="flex flex-wrap items-center gap-2 sm:flex-col sm:items-start sm:gap-0.5">
            <span className="flex items-center gap-1.5 font-semibold">
              <span className="size-2 rounded-full bg-vermilion" />
              {attention.title} · {attention.count}
              {attention.note && <span className="sr-only">{attention.note}</span>}
            </span>
            {attention.amount !== undefined && (
              <span className="font-heading font-bold tracking-tight tabular-nums wrap-anywhere sm:text-xl">
                {money(attention.amount, currency)}
              </span>
            )}
          </span>
          <ArrowUpRightIcon className="ml-auto size-4" />
        </Link>
      )}
    </section>
  );
}
