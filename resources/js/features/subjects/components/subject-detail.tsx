import { Link, router, useForm } from "@inertiajs/react";
import { CheckIcon, ChevronLeftIcon, ChevronRightIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { IncomeChart } from "@/components/common/income-chart";
import { inner, SectionTitle } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { useLocalCurrency, useShellProps } from "@/features/navigation/lib/shell-props";
import { date, money, monthName } from "@/lib/format";
import { cn } from "cn";
import type { ContactOverview } from "@/types/contact-details";
import type { DealListItem } from "@/types/deals";
import type { GeneratorView } from "@/types/generators";
import type { TodoView } from "@/types/todos";
import { DealTable } from "@/features/deals/components/deal-table";
import { TodoText } from "@/features/todos/components/todo-text";
import { ContactDetailBasis } from "@/types/contact-details";

const onYear = (year: number) => router.reload({ only: ["overview"], data: { year } });

export function SubjectStats({ s }: { s: ContactOverview }) {
  const { t } = useTranslation("subjects");
  const localCurrency = useLocalCurrency();
  const { minYear, maxYear } = useShellProps();
  const supplier = s.basis === ContactDetailBasis.Expenses;
  const chart = s.chart.map((c) => ({
    label: monthName(c.month, "short"),
    title: `${monthName(c.month)} ${s.year}`,
    income: Number(c.amount),
  }));
  return (
    <section
      aria-labelledby="subject-statistics"
      className={cn(inner, "grid items-center gap-6 border-t py-6 md:grid-cols-[2fr_1fr]")}
    >
      <h2 id="subject-statistics" className="sr-only">
        {t("detail.statistics")}
      </h2>
      <div>
        <IncomeChart
          data={chart}
          showProfit={false}
          height={200}
          series={{
            income: supplier ? t("detail.chartExpenses") : t("detail.chartInvoices"),
            expenses: null,
          }}
        />
        <div className="mt-2 flex flex-wrap items-center justify-between gap-2 px-4">
          <span>{supplier ? t("detail.expensesTotal") : t("detail.invoiced")}</span>
          <span className="text-center">
            <span className="block font-bold tabular-nums">
              {money(s.year_subtotal, localCurrency)}
            </span>
            {s.with_vat && (
              <span className="block text-sm text-muted-foreground">
                {t("detail.withVat", { amount: money(s.year_total, localCurrency) })}
              </span>
            )}
          </span>
          <span className="flex items-center gap-3 text-2xl">
            <Button
              variant="ghost"
              size="icon"
              aria-label={t("detail.yearButton", { year: s.year - 1 })}
              disabled={s.year <= minYear}
              onClick={() => onYear(s.year - 1)}
            >
              <ChevronLeftIcon />
            </Button>
            <time>{s.year}</time>
            <Button
              variant="ghost"
              size="icon"
              aria-label={t("detail.yearButton", { year: s.year + 1 })}
              disabled={s.year >= maxYear}
              onClick={() => onYear(s.year + 1)}
            >
              <ChevronRightIcon />
            </Button>
          </span>
        </div>
      </div>
      <div className="text-center">
        <div className="text-sm uppercase">
          {supplier
            ? t("detail.totalExpensesFor", { count: s.document_count })
            : t("detail.totalFor", { count: s.document_count })}
        </div>
        <div className="text-2xl font-bold tabular-nums">
          {money(s.documents_subtotal, localCurrency)}
        </div>
        {s.with_vat && (
          <div className="text-sm text-muted-foreground">
            {t("detail.withVat", { amount: money(s.documents_total, localCurrency) })}
          </div>
        )}
        {s.average_payment_delay !== null && (
          <>
            <div className="mt-4 text-sm uppercase">
              {supplier ? t("detail.averageIPay") : t("detail.averagePays")}
            </div>
            <div className={s.average_payment_delay > 0 ? "text-destructive" : "text-primary"}>
              {s.average_payment_delay === 0
                ? t("detail.onDueDate")
                : s.average_payment_delay > 0
                  ? t("detail.afterDue", { count: s.average_payment_delay })
                  : t("detail.beforeDue", { count: -s.average_payment_delay })}
            </div>
          </>
        )}
      </div>
    </section>
  );
}

export function SubjectGeneratorList({
  title,
  id,
  generators,
  recurring,
}: {
  title: string;
  id: string;
  generators: GeneratorView[];
  recurring: boolean;
}) {
  const { t } = useTranslation("subjects");
  const { t: tc } = useTranslation();
  if (generators.length === 0) return null;
  return (
    <section aria-labelledby={id}>
      <SectionTitle className="border-b bg-surface">
        <span id={id}>{title}</span>
      </SectionTitle>
      <ul>
        {generators.map((g) => (
          <li key={g.id} className={cn(inner, "flex items-center gap-4 border-b py-2.5")}>
            <Link href={`/generators/${g.id}`} className="min-w-0 flex-1">
              {g.name}
            </Link>
            {recurring && g.next_occurrence_on && (
              <span className="text-sm text-muted-foreground">
                {t("detail.nextOccurrence", { date: date(g.next_occurrence_on) })}
              </span>
            )}
            <span className="tabular-nums">{money(g.total, g.currency)}</span>
            {!recurring && (
              <ButtonLink variant="outline" href={`/invoices/create?generator_id=${g.id}`}>
                {tc("actions.use")}
              </ButtonLink>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}

export function SubjectTodos({ todos }: { todos: TodoView[] }) {
  const { t } = useTranslation("subjects");
  const { t: tt } = useTranslation("todos");
  const resolution = useForm({});
  if (todos.length === 0) return null;
  const complete = (id: number) =>
    resolution.post(`/todos/${id}/resolution`, {
      only: ["openTodos", "events"],
      preserveScroll: true,
    });
  return (
    <section aria-labelledby="subject-todos">
      <SectionTitle className="border-b bg-surface">
        <span id="subject-todos">{t("detail.todos")}</span>
      </SectionTitle>
      <ul className={inner}>
        {todos.map((x) => (
          <li
            key={x.id}
            className="flex flex-col gap-2 border-b py-3 last:border-b-0 md:flex-row md:items-center"
          >
            <div className="min-w-0 flex-1">
              <TodoText todo={x} />
            </div>
            {x.can_resolve && (
              <Button
                variant="outline"
                size="sm"
                disabled={resolution.processing}
                onClick={() => complete(x.id)}
              >
                <CheckIcon data-icon="inline-start" />
                {tt("complete")}
              </Button>
            )}
          </li>
        ))}
      </ul>
    </section>
  );
}

export function SubjectDealTable({ deals }: { deals: DealListItem[] }) {
  return <DealTable deals={deals} showSubject={false} />;
}
