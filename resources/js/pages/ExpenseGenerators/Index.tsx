import { Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { DownloadIcon } from "@/components/icons";

import { ButtonLink } from "@/components/common/button-link";
import { useConfirm } from "@/components/common/confirm";
import { CatSpot } from "@/components/common/cat-spot";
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
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { date, money } from "@/lib/format";
import { cn } from "cn";
import type { ExpenseGeneratorView, RecurringExpenseStats } from "@/types/expense-generators";

interface Props {
  generators: ExpenseGeneratorView[];
  stats: RecurringExpenseStats;
}

const STATS = [
  ["next30Days", "next_30_days"],
  ["restOfYear", "rest_of_year"],
  ["year", "year"],
] as const;

function Row({ g }: { g: ExpenseGeneratorView }) {
  const { t } = useTranslation("expenses");
  const { t: tt } = useTranslation("tags");
  return (
    <li className="flex flex-wrap items-center gap-x-4 gap-y-1 border-b py-3 last:border-b-0">
      <span className="w-28 flex-none">
        {g.active ? (
          <Badge>{t("recurring.fields.active")}</Badge>
        ) : (
          <Badge variant="outline">
            {g.next_occurrence_on ? t("recurring.paused") : t("recurring.ended")}
          </Badge>
        )}
      </span>
      <div className="min-w-0 flex-1">
        <div className="text-xs text-muted-foreground">{t("recurring.detail.kind")}</div>
        <Link href={`/expense-generators/${g.id}`}>{g.name}</Link>
        <div className="text-sm text-muted-foreground">
          {g.contact_name}
          {g.active && g.next_occurrence_on && (
            <> · {t("recurring.next", { date: date(g.next_occurrence_on) })}</>
          )}
          <Badge variant="muted" className="ml-2">
            {g.draft ? t("recurring.createAs.draft") : t("recurring.createAs.expense")}
          </Badge>
        </div>
      </div>
      <span className="text-sm text-muted-foreground">
        {g.tags.length ? g.tags.join(", ") : tt("none")}
      </span>
      <span className="w-32 text-right tabular-nums">{money(g.subtotal, g.currency)}</span>
    </li>
  );
}

function Stats({ stats }: { stats: RecurringExpenseStats }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("expenses");
  const { t: tc } = useTranslation();
  return (
    <section aria-labelledby="recurring-stats" className="border-b">
      <h2 id="recurring-stats" className={cn(inner, "pt-6 text-sm tracking-wide uppercase")}>
        {t("recurring.stats.title")}
      </h2>
      <div className={cn(inner, "grid gap-4 py-4 md:grid-cols-3")}>
        {STATS.map(([label, key]) => (
          <div key={key} className="rounded-lg border p-4">
            <div className="text-sm text-muted-foreground uppercase">
              {t(`recurring.stats.${label}`)} {tc("count.expenses", { count: stats[key].count })}
            </div>
            <div className="text-2xl tabular-nums">{money(stats[key].net, localCurrency)}</div>
          </div>
        ))}
      </div>
    </section>
  );
}

export default function Index({ generators: data, stats }: Props) {
  const { t } = useTranslation("expenses");
  const [confirm, dialog] = useConfirm();
  const active = data.filter((g) => g.active);
  const inactive = data.filter((g) => !g.active);
  return (
    <>
      {dialog}
      <PageHeader
        actions={
          <>
            {data.length > 0 && (
              <Button
                variant="outline"
                nativeButton={false}
                render={<a href="/expense-generators/export" />}
              >
                <DownloadIcon data-icon="inline-start" />
                {t("recurring.export")}
              </Button>
            )}
          </>
        }
      />
      <Panel>
        {data.length === 0 ? (
          <Empty className="my-10">
            <EmptyHeader>
              <CatSpot src={Cat.Schedule} />
              <EmptyTitle>{t("recurring.emptyTitle")}</EmptyTitle>
              <EmptyDescription>{t("recurring.emptyText")}</EmptyDescription>
            </EmptyHeader>
            <EmptyContent>
              <ButtonLink variant="secondary" href="/expense-generators/create">
                {t("recurring.emptyTitle")}
              </ButtonLink>
            </EmptyContent>
          </Empty>
        ) : (
          <>
            <Stats stats={stats} />
            {[
              { list: active, title: t("recurring.activeCount", { count: active.length }) },
              { list: inactive, title: t("recurring.inactiveCount", { count: inactive.length }) },
            ]
              .filter((group) => group.list.length > 0)
              .map((group) => (
                <section key={group.title} className="pt-6">
                  <h2 className={cn(inner, "text-lg")}>{group.title}</h2>
                  <ul className={cn(inner, "flex flex-col")}>
                    {group.list.map((g) => (
                      <Row key={g.id} g={g} />
                    ))}
                  </ul>
                </section>
              ))}
            <div className={cn(inner, "flex justify-center py-6")}>
              <Button
                variant="link-muted"
                size="sm"
                onClick={() =>
                  confirm({
                    title: t("recurring.confirmDeleteAll"),
                    description: t("recurring.confirmDeleteText"),
                    destructive: true,
                    onConfirm: () => router.delete("/recurring-expenses"),
                  })
                }
              >
                {t("recurring.deleteAll")}
              </Button>
            </div>
          </>
        )}
      </Panel>
    </>
  );
}
