import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { CatSpot } from "@/components/common/cat-spot";
import { Segmented } from "@/components/common/segmented";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import { RankingTable } from "@/features/reports/components/ranking-table";
import { YearPager } from "@/features/reports/components/report-toolbar";
import { reportHref, visitReport } from "@/features/reports/lib/search";
import { cn } from "cn";
import type { Ranking as RankingData } from "@/types/reports";
import { RankingKind } from "@/types/reports";

interface Props {
  ranking: RankingData;
}

const Scope = { All: "all", Only: "only" } as const;

export default function Ranking({ ranking: data }: Props) {
  const { t } = useTranslation("reports");
  const { kind, year, only } = data;
  const go = (patch: { year?: number; only?: boolean }) => {
    const next = { year, only, ...patch };
    visitReport(`/reports/rankings/${kind}`, {
      year: next.year,
      only: next.only ? "true" : undefined,
    });
  };
  const overdueCreditors = kind === RankingKind.Creditors && only;
  const debts = kind === RankingKind.Debtors || kind === RankingKind.Creditors;
  return (
    <Panel>
      <PageHeader
        parentHref={reportHref("/reports/rankings", { year })}
        title={t(`rankings.${kind}.title`)}
      />
      <div className={cn(inner, "flex flex-wrap items-center gap-6 py-4")}>
        <YearPager year={year} onChange={(y) => go({ year: y })} />
        <Segmented
          aria-label={t(`rankings.${kind}.title`)}
          value={only ? Scope.Only : Scope.All}
          onChange={(v) => go({ only: v === Scope.Only })}
          options={[
            { value: Scope.All, label: t("rankings.everything") },
            { value: Scope.Only, label: t(`rankings.${kind}.onlyDetail`) },
          ]}
        />
      </div>
      <div className={cn(inner, "pb-8")}>
        {data.rows.length ? (
          <RankingTable rows={data.rows} kind={kind} />
        ) : (
          <div className="flex flex-col items-center gap-3 py-8 text-center">
            <CatSpot src={debts ? Cat.Resting : Cat.Contacts} />
            <h3 className="text-lg">
              {overdueCreditors
                ? t("rankings.creditors.emptyOnly", { year })
                : t(`rankings.${kind}.empty`, { year })}
            </h3>
            {kind === RankingKind.Customers && (
              <ButtonLink href="/invoices/create" variant="outline" size="sm">
                {t("rankings.newInvoice")}
              </ButtonLink>
            )}
            {kind === RankingKind.Creditors && (
              <ButtonLink href="/expenses/create" variant="outline" size="sm">
                {t("rankings.newExpense")}
              </ButtonLink>
            )}
          </div>
        )}
      </div>
    </Panel>
  );
}
