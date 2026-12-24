import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { DownloadIcon } from "@/components/icons";

import { ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { CatSpot } from "@/components/common/cat-spot";
import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { PageHeader, inner, Panel } from "@/components/layout/page";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import { ListSearch } from "@/features/lists/components/list-search";
import { TaxNumberDue } from "@/features/settings/components/tax-number-due";
import { Section } from "@/types/shared";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { date, money } from "@/lib/format";
import { useListFilters } from "@/lib/list-filters";
import { cn } from "cn";
import type { GeneratorView, RecurringInvoiceStats } from "@/types/generators";
import { GeneratorState } from "@/types/generators";

type Filters = { recurring?: boolean; q?: string };

interface Props {
  generators: GeneratorView[];
  filters: Filters;
  stats: RecurringInvoiceStats;
}

const STATS = [
  ["next30Days", "next_30_days"],
  ["restOfYear", "rest_of_year"],
  ["year", "year"],
] as const;

const isActive = (g: GeneratorView) => g.state === GeneratorState.Active;

export default function Index({ generators: data, filters, stats }: Props) {
  const localCurrency = useLocalCurrency();
  const access = useAccess();
  const { t } = useTranslation("templates");
  const { t: tc } = useTranslation();
  const recurring = filters.recurring === true;
  const { visit } = useListFilters("/generators", filters);
  const [confirm, dialog] = useConfirm();
  const newHref = recurring ? "/generators/create?recurring=true" : "/generators/create";
  const groups =
    filters.recurring === undefined
      ? [
          { key: "templates" as const, items: data.filter((g) => !g.recurring) },
          { key: "active" as const, items: data.filter((g) => g.recurring && isActive(g)) },
          { key: "inactive" as const, items: data.filter((g) => g.recurring && !isActive(g)) },
        ]
      : recurring
        ? [
            { key: "active" as const, items: data.filter(isActive) },
            { key: "inactive" as const, items: data.filter((g) => !isActive(g)) },
          ]
        : [{ key: "templates" as const, items: data }];

  return (
    <>
      {recurring && <TaxNumberDue className="mb-gutter" />}
      <PageHeader
        title={filters.recurring === undefined ? t("allTemplates") : undefined}
        actions={
          <>
            {recurring && access.sees(Section.Reports) && (
              <ButtonLink
                variant="outline"
                size="sm"
                className="rounded-2xl"
                href="/exports/create?kind=recurring"
              >
                <DownloadIcon data-icon="inline-start" />
                {t("exportShort")}
              </ButtonLink>
            )}
          </>
        }
      />
      {dialog}
      {recurring && (
        <Panel className="mb-4">
          <div className={cn(inner, "py-4")}>
            <ListSearch
              className="md:max-w-md"
              query={filters.q}
              visit={visit}
              label={t("search")}
            />
          </div>
        </Panel>
      )}
      {recurring && data.length > 0 && (
        <Panel className="mb-4">
          <h2 className={cn(inner, "pt-6 text-sm tracking-wide uppercase")}>{t("stats.title")}</h2>
          <div className={cn(inner, "grid gap-4 py-4 md:grid-cols-3")}>
            {STATS.map(([label, key]) => (
              <div key={key} className="rounded-lg border p-4">
                <div className="text-muted-foreground">{t(`stats.${label}`)}</div>
                <div className="text-2xl tabular-nums">{money(stats[key].net, localCurrency)}</div>
                <div className="text-sm text-muted-foreground">
                  {tc("count.invoices", { count: stats[key].count })} ·{" "}
                  {t("stats.withVat", { amount: money(stats[key].gross, localCurrency) })}
                </div>
              </div>
            ))}
          </div>
          <p className={cn(inner, "pb-4 text-sm text-muted-foreground")}>
            {t("stats.active", { count: stats.active })}
          </p>
        </Panel>
      )}
      <Panel className="py-6">
        {data.length === 0 && filters.q && (
          <EmptyNotice cat={Cat.Searching} title={t("noResults")} />
        )}
        {data.length === 0 && !filters.q && (
          <Empty>
            <EmptyHeader>
              <CatSpot src={recurring ? Cat.Schedule : Cat.Writing} />
              <EmptyTitle>
                {recurring ? t("empty.recurringTitle") : t("empty.templateTitle")}
              </EmptyTitle>
              <EmptyDescription>
                {recurring ? t("empty.recurringText") : t("empty.templateText")}
              </EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
              <ButtonLink variant="secondary" href={newHref}>
                {recurring ? t("new.recurring") : t("new.template")}
              </ButtonLink>
            </EmptyContent>
          </Empty>
        )}
        {groups
          .filter((group) => group.items.length > 0)
          .map((group) => (
            <section key={group.key} className="mb-4">
              <h2
                className={cn(inner, "pb-2 text-sm tracking-wide text-muted-foreground uppercase")}
              >
                {t(`group.${group.key}`)}
              </h2>
              <ul className={cn(inner, "flex flex-col")}>
                {group.items.map((g) => (
                  <li
                    key={g.id}
                    className="flex items-center gap-4 border-b py-2.5 last:border-b-0"
                  >
                    <div className="min-w-0 flex-1">
                      <Link href={`/generators/${g.id}`}>{g.name}</Link>
                      {g.contact_name && (
                        <span className="ml-3 text-sm text-muted-foreground">{g.contact_name}</span>
                      )}
                      {g.recurring && (
                        <span className="ml-3 text-sm text-muted-foreground">
                          {isActive(g) ? (
                            t("next", { date: date(g.next_occurrence_on) })
                          ) : (
                            <Badge variant="outline">
                              {t(`detail.state.${g.state ?? GeneratorState.Finished}`)}
                            </Badge>
                          )}
                        </span>
                      )}
                    </div>
                    <span className="tabular-nums">{money(g.total, g.currency)}</span>
                    {!g.recurring && (
                      <ButtonLink variant="outline" href={`/invoices/create?generator_id=${g.id}`}>
                        {tc("actions.use")}
                      </ButtonLink>
                    )}
                  </li>
                ))}
              </ul>
            </section>
          ))}
        {recurring && data.length > 0 && !filters.q && (
          <div className={cn(inner, "flex justify-center pt-2")}>
            <Button
              variant="link-destructive"
              onClick={() =>
                confirm({
                  title: t("deleteAll.confirm"),
                  confirm: t("deleteAll.button"),
                  destructive: true,
                  onConfirm: () => router.delete("/recurring-invoices"),
                })
              }
            >
              {t("deleteAll.button")}
            </Button>
          </div>
        )}
      </Panel>
    </>
  );
}
