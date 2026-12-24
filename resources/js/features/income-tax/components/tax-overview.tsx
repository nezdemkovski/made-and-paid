import { Link, router } from "@inertiajs/react";
import { ChevronDownIcon } from "@/components/icons";
import { Trans, useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from "@/components/ui/collapsible";
import { useCanLeave } from "@/features/settings/lib/pending-changes";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money } from "@/lib/format";
import { cn } from "cn";
import type { TaxEstimate } from "@/types/taxes";
import { AccountingType } from "@/types/taxes";

export function TaxOverview({ data, currency }: { data: TaxEstimate; currency?: string }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("taxes");
  const amount = (v: string) => money(v, currency ?? localCurrency);
  const canLeave = useCanLeave();
  const settings = (
    <Link
      href="/settings/taxes/profile"
      onBefore={() => canLeave(() => router.visit("/settings/taxes/profile"))}
    />
  );
  return (
    <section aria-labelledby="tax-overview" className="@container flex flex-col gap-3">
      <h2
        id="tax-overview"
        className="flex items-center gap-2 text-lg leading-tight @3xl/slot:text-2xl"
      >
        {t("overview.title")}
      </h2>
      <dl className="flex flex-col gap-3 text-sm @2xl:flex-row">
        {data.rows.map((r) => (
          <div
            key={r.kind}
            className="flex flex-wrap items-baseline justify-between gap-1 @2xl:flex-1 @2xl:flex-col"
          >
            <dt>{t(`kind.${r.kind}`)}</dt>
            <dd
              className={cn(
                "font-semibold tabular-nums wrap-anywhere @2xl:text-lg",
                r.owed ? "text-destructive" : "text-success",
              )}
            >
              {amount(r.difference)}
            </dd>
          </div>
        ))}
      </dl>
      <p className="text-xs leading-snug text-muted-foreground">
        {data.accounting_type === AccountingType.FlatRate && !data.mixed_rates ? (
          <Trans
            t={t}
            i18nKey="overview.flatRateNote"
            values={{ rate: data.applied_flat_rate }}
            components={{ to: settings }}
          />
        ) : (
          <Trans
            t={t}
            i18nKey="overview.typeNote"
            values={{ type: t(`accountingType.${data.accounting_type}`) }}
            components={{ to: settings }}
          />
        )}
      </p>
      <Collapsible className="flex w-full flex-col items-start">
        <CollapsibleTrigger className="group" render={<Button variant="ghost-muted" size="sm" />}>
          {t("overview.details")}
          <ChevronDownIcon className="size-4 transition-transform group-data-[panel-open]:rotate-180" />
        </CollapsibleTrigger>
        <CollapsibleContent className="mt-3 w-full">
          <dl className="grid gap-4 text-left @2xl:grid-cols-3">
            {data.rows.map((r) => (
              <div key={r.kind} className="rounded-lg bg-surface p-3">
                <dt className="mb-2 text-base">{t(`kind.${r.kind}`)}</dt>
                <dd className="flex flex-col gap-1 text-sm">
                  <span className="flex justify-between gap-2">
                    {t("overview.balance")}
                    <span className={cn("tabular-nums", r.owed && "text-destructive")}>
                      {amount(r.difference)}
                    </span>
                  </span>
                  <span className="flex justify-between gap-2">
                    {t("overview.underpayment")}
                    <span className={cn("tabular-nums", r.underpaid && "text-destructive")}>
                      {amount(r.underpayment)}
                    </span>
                  </span>
                </dd>
              </div>
            ))}
          </dl>
          <p className="mt-3 text-sm text-muted-foreground">
            {t("overview.profitNote", { income: amount(data.income), profit: amount(data.profit) })}
          </p>
        </CollapsibleContent>
      </Collapsible>
    </section>
  );
}
