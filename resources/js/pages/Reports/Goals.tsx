import { PencilIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { Segmented } from "@/components/common/segmented";
import { CatSpot } from "@/components/common/cat-spot";
import { Cat } from "@/components/layout/cats";
import { inner, PageHeader, Panel } from "@/components/layout/page";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import {
  Table,
  TableBody,
  TableCell,
  TableFooter,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { GoalsEditor } from "@/features/reports/components/goals-editor";
import { PlanChart } from "@/features/reports/components/plan-chart";
import { YearPager } from "@/features/reports/components/report-toolbar";
import { reportHref, visitReport } from "@/features/reports/lib/search";
import { useLocalCurrency, useShellProps } from "@/features/navigation/lib/shell-props";
import { money, monthName, number } from "@/lib/format";
import { cn } from "cn";
import { GoalTab } from "@/types/reports";
import type { GoalBasis, GoalPlan, GoalRow, Goals as GoalsData } from "@/types/reports";

interface Props {
  goals: GoalsData;
  bases: GoalBasis[];
  plans?: GoalPlan[];
  tab: GoalTab;
  editing: boolean;
}

const TABS = Object.values(GoalTab);

const COLORS: Record<GoalTab, string> = {
  [GoalTab.Invoices]: "var(--chart-1)",
  [GoalTab.Expenses]: "var(--chart-2)",
  [GoalTab.Profits]: "var(--chart-3)",
};

const editHref = (year: number) => reportHref("/reports/goals", { year, edit: "1" });

const fulfilment = (r: GoalRow) => (r.fulfilment === null ? "–" : `${number(r.fulfilment, 0)} %`);

export default function Goals({ goals: data, bases, tab, editing }: Props) {
  const localCurrency = useLocalCurrency();
  const { maxYear } = useShellProps();
  const { t } = useTranslation("reports");
  const year = data.year;
  const go = (patch: { year?: number; tab?: GoalTab }) =>
    visitReport("/reports/goals", {
      year,
      tab: tab === GoalTab.Invoices ? undefined : tab,
      ...patch,
    });

  if (editing) {
    return (
      <Panel>
        <PageHeader
          parentHref={reportHref("/reports/goals", { year })}
          title={t("goals.editTitle", { year })}
        />
        <GoalsEditor key={`${year}:${JSON.stringify(data.months)}`} goals={data} bases={bases} />
      </Panel>
    );
  }

  const series = data.series[tab];
  const points = series.months.map((r, i) => ({
    month: data.months[i]?.month ?? i + 1,
    plan: Number(r.plan),
    actual: Number(r.actual),
  }));
  const { total } = series;

  return (
    <Panel>
      <PageHeader title={t(`goals.title.${tab}`, { year })} />
      <div className={cn(inner, "flex flex-wrap items-center justify-between gap-3 pt-6")}>
        <Segmented
          aria-label={t("goals.tabs")}
          value={tab}
          onChange={(v) => go({ tab: v })}
          options={TABS.map((v) => ({ value: v, label: t(`goals.tab.${v}`) }))}
        />
        <div className="flex items-center gap-3">
          <YearPager year={year} onChange={(y) => go({ year: y })} />
          {data.planned && (
            <ButtonLink href={editHref(year)} variant="outline">
              <PencilIcon data-icon="inline-start" />
              {t("goals.edit")}
            </ButtonLink>
          )}
        </div>
      </div>
      {!data.planned ? (
        <Empty className="my-10">
          <EmptyHeader>
            <CatSpot src={Cat.Goals} />
            <EmptyTitle>{t("goals.emptyTitle", { year })}</EmptyTitle>
            <EmptyDescription>{t("goals.emptyText")}</EmptyDescription>
          </EmptyHeader>
          <EmptyContent className="flex-row justify-center">
            <ButtonLink href={editHref(year)} variant="secondary">
              {t("goals.planYear", { year })}
            </ButtonLink>
            {year < maxYear && (
              <ButtonLink href={editHref(year + 1)} variant="outline">
                {t("goals.planYear", { year: year + 1 })}
              </ButtonLink>
            )}
          </EmptyContent>
        </Empty>
      ) : (
        <>
          <div className={cn(inner, "flex flex-wrap items-center justify-between gap-3 py-6")}>
            <span className="text-sm text-muted-foreground">
              {t("goals.basisNote", { basis: t(`basis.${data.basis}`) })}
            </span>
          </div>
          <section className={inner}>
            <PlanChart data={points} color={COLORS[tab]} />
          </section>
          <section className={cn(inner, "py-8")}>
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead />
                  <TableHead className="text-right">{t("goals.plan")}</TableHead>
                  <TableHead className="text-right">{t("goals.actual")}</TableHead>
                  <TableHead className="text-right">{t("goals.difference")}</TableHead>
                  <TableHead className="w-24 text-right">{t("goals.fulfilment")}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {series.months.map((r, i) => {
                  const month = data.months[i]?.month ?? i + 1;
                  const note = data.months[i]?.note;
                  return (
                    <TableRow key={month}>
                      <TableCell>
                        {monthName(month)}
                        {note && <div className="text-xs text-muted-foreground">{note}</div>}
                      </TableCell>
                      <TableCell className="text-right">{money(r.plan, localCurrency)}</TableCell>
                      <TableCell className="text-right">{money(r.actual, localCurrency)}</TableCell>
                      <TableCell tone={r.behind ? "destructive" : "default"} className="text-right">
                        {money(r.difference, localCurrency)}
                      </TableCell>
                      <TableCell className="text-right">{fulfilment(r)}</TableCell>
                    </TableRow>
                  );
                })}
              </TableBody>
              <TableFooter>
                <TableRow>
                  <TableCell>{t("total")}</TableCell>
                  <TableCell className="text-right">{money(total.plan, localCurrency)}</TableCell>
                  <TableCell className="text-right">{money(total.actual, localCurrency)}</TableCell>
                  <TableCell className="text-right">
                    {money(total.difference, localCurrency)}
                  </TableCell>
                  <TableCell className="text-right">{fulfilment(total)}</TableCell>
                </TableRow>
              </TableFooter>
            </Table>
          </section>
        </>
      )}
    </Panel>
  );
}
