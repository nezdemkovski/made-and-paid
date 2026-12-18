import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { inner, Panel, PageHeader } from "@/components/layout/page";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import { RankingTable } from "@/features/reports/components/ranking-table";
import { YearPager } from "@/features/reports/components/report-toolbar";
import { reportHref, visitReport } from "@/features/reports/lib/search";
import { cn } from "cn";
import type { Rankings as RankingsData } from "@/types/reports";
import { RankingKind } from "@/types/reports";

type Filters = { year: number } & Partial<Record<RankingKind, boolean>>;

interface Props {
  rankings: RankingsData;
  filters: Filters;
}

const KINDS = Object.values(RankingKind);
const isFiltered = (kind: RankingKind) => kind !== RankingKind.Creditors;
const FILTERED = KINDS.filter(isFiltered);

export default function Rankings({ rankings: data, filters }: Props) {
  const { t } = useTranslation("reports");
  const year = data.year;
  const go = (patch: Partial<Filters>) => {
    const next = { ...filters, ...patch };
    visitReport("/reports/rankings", {
      year: next.year,
      ...Object.fromEntries(FILTERED.filter((k) => next[k]).map((k) => [k, "true"])),
    });
  };
  return (
    <Panel>
      <PageHeader
        title={t("rankings.title", { year })}
        actions={<YearPager year={year} onChange={(y) => go({ year: y })} />}
      />
      <div className={cn(inner, "grid gap-x-12 gap-y-10 py-8 md:grid-cols-2")}>
        {KINDS.map((kind) => (
          <section key={kind} aria-labelledby={`ranking-${kind}`}>
            <div className="mb-2 flex flex-wrap items-center justify-between gap-3">
              <h2 id={`ranking-${kind}`} className="text-lg">
                {t(`rankings.${kind}.title`)}
              </h2>
              {isFiltered(kind) && (
                <div className="flex items-center gap-2">
                  <Checkbox
                    id={`only-${kind}`}
                    checked={!!filters[kind]}
                    onCheckedChange={(on) => go({ [kind]: on })}
                  />
                  <Label htmlFor={`only-${kind}`}>{t(`rankings.${kind}.only`)}</Label>
                </div>
              )}
            </div>
            {data[kind].length ? (
              <RankingTable rows={data[kind]} kind={kind} />
            ) : (
              <div className="flex flex-col items-start gap-3 py-4 text-muted-foreground">
                <p>{t(`rankings.${kind}.empty`, { year })}</p>
                {kind === RankingKind.Customers && (
                  <ButtonLink href="/invoices/create" variant="outline" size="sm">
                    {t("rankings.newInvoice")}
                  </ButtonLink>
                )}
              </div>
            )}
            <div className="mt-2 text-right">
              <Link
                href={reportHref(`/reports/rankings/${kind}`, {
                  year,
                  only: isFiltered(kind) && filters[kind] ? "true" : undefined,
                })}
              >
                {t(`rankings.${kind}.all`)}
              </Link>
            </div>
          </section>
        ))}
      </div>
    </Panel>
  );
}
