import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { TodoCompletion } from "@/types/todos";
import { PaymentDirection } from "@/types/todos";
import { Link, useForm } from "@inertiajs/react";
import {
  AlarmClockIcon,
  BanknoteIcon,
  CheckIcon,
  LinkIcon,
  ReceiptIcon,
  Undo2Icon,
} from "@/components/icons";
import { Trans, useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { Pagination } from "@/components/common/pagination";
import type { Paginator } from "@/types/shared";
import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { ActivityDays } from "@/features/activity/components/activity-days";
import { Activity } from "@/features/activity/lib/activity";
import { ActivityHeader } from "@/features/activity/components/activity-header";
import { Button } from "@/components/ui/button";
import { Tooltip, TooltipContent, TooltipTrigger } from "@/components/ui/tooltip";
import { withQuery } from "@/features/activity/lib/query";
import { TodoText } from "@/features/todos/components/todo-text";
import type { FeedLinks } from "@/types/feeds";
import type { TodoFilters, TodoSummary, TodoView } from "@/types/todos";
import { TodoCategory } from "@/types/todos";

interface Props {
  items: Paginator<TodoView>;
  summary: TodoSummary;
  filters: TodoFilters;
  categories: TodoCategory[];
  directions: PaymentDirection[];
  feeds: FeedLinks;
}

const TodoTab = { All: "all", ...TodoCategory } as const;
type TodoTab = (typeof TodoTab)[keyof typeof TodoTab];

const UNPAIRED: TodoCategory = TodoCategory.UnpairedPayments;

const icons = {
  [TodoCategory.UnpairedPayments]: BanknoteIcon,
  [TodoCategory.Reminders]: AlarmClockIcon,
  [TodoCategory.Others]: ReceiptIcon,
};

function TodoRow({ todo: x, resolved }: { todo: TodoView; resolved: boolean }) {
  const { t } = useTranslation("todos");
  const form = useForm({});
  const label = resolved ? t("reopen") : t("complete");
  const toggle = () => {
    const path = `/todos/${x.id}/resolution`;
    if (resolved) form.delete(path, { preserveScroll: true });
    else form.post(path, { preserveScroll: true });
  };
  const { relativeDateTime } = useCompanyClock();
  const at = relativeDateTime(x.created_at);
  const Icon = icons[x.category];
  return (
    <li className="flex items-start gap-3 rounded-xl px-3 py-4 hover:bg-wash focus-within:bg-wash">
      <Icon aria-hidden className="mt-1 size-6 shrink-0" />
      <div className="min-w-0 flex-1">
        <div id={`todo-${x.id}`} className="text-sm leading-relaxed wrap-anywhere">
          <TodoText todo={x} />
        </div>
        <div className="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1">
          <time dateTime={x.created_at} className="text-xs text-muted-foreground">
            {at.time}
          </time>
          {x.can_resolve && !resolved && x.movement?.unpaired && (
            <ButtonLink variant="secondary" size="xs" href={`/bank/movements/${x.movement.id}`}>
              <LinkIcon data-icon="inline-start" />
              {t("pair")}
            </ButtonLink>
          )}
        </div>
      </div>
      {x.can_resolve && (
        <Tooltip>
          <TooltipTrigger
            render={
              <Button
                variant="outline"
                size="icon-sm"
                aria-label={label}
                aria-describedby={`todo-${x.id}`}
                disabled={form.processing}
                onClick={toggle}
              />
            }
          >
            {resolved ? <Undo2Icon /> : <CheckIcon />}
          </TooltipTrigger>
          <TooltipContent>{label}</TooltipContent>
        </Tooltip>
      )}
    </li>
  );
}

export default function Index({ items, summary, filters, categories, directions, feeds }: Props) {
  const { t } = useTranslation("todos");
  const resolveAll = useForm({});
  const resolved = filters.completion === TodoCompletion.Completed;
  const tab: TodoTab = filters.category ?? TodoTab.All;
  const completion = filters.completion;
  const tabs = [
    { key: TodoTab.All, count: summary.all, href: withQuery("/todos", { completion }) },
    ...categories.map((c) => ({
      key: c as TodoTab,
      count: summary[c],
      href: withQuery("/todos", { completion, category: c }),
    })),
  ];
  const directionCount = (d: PaymentDirection) =>
    d === PaymentDirection.Incoming ? summary.unpaired_incoming : summary.unpaired_outgoing;
  const showCompleteAll =
    !resolved && tab === TodoTab.All && items.data.some((item) => item.can_resolve);
  const title = resolved ? t(`resolvedTitles.${tab}`) : t(`titles.${tab}`);
  const count = tab === TodoTab.All ? summary.all : summary[tab];
  return (
    <>
      <ActivityHeader
        view={Activity.Tasks}
        title={title}
        filters={tabs.map((x) => ({
          label: t(`tabs.${x.key}`),
          href: x.href,
          count: resolved ? undefined : x.count,
          active: tab === x.key,
        }))}
        history={{
          label: resolved ? t("showOpen", { count }) : t("showResolved"),
          active: resolved,
          href: withQuery("/todos", {
            category: filters.category,
            direction: filters.direction,
            completion: resolved ? undefined : TodoCompletion.Completed,
          }),
        }}
        feeds={feeds}
        complete={
          showCompleteAll
            ? {
                label: t("completeAll", { count: summary.all }),
                busy: resolveAll.processing,
                run: () => resolveAll.post("/resolved-todos", { preserveScroll: true }),
              }
            : undefined
        }
      />
      {tab === UNPAIRED && (
        <div className="flex flex-wrap items-center gap-2 px-4 pb-2 sm:px-6">
          {directions.map((d) => (
            <ButtonLink
              key={d}
              replace
              variant={
                (filters.direction ?? PaymentDirection.Incoming) === d ? "default" : "outline"
              }
              size="sm"
              href={withQuery("/todos", { completion, category: tab, direction: d })}
              aria-current={
                (filters.direction ?? PaymentDirection.Incoming) === d ? "true" : undefined
              }
            >
              {t(`tabs.${d}`)} {!resolved && directionCount(d)}
            </ButtonLink>
          ))}
        </div>
      )}
      <div className="activity-feed" scroll-region="">
        {items.data.length === 0 ? (
          resolved ? (
            <EmptyNotice cat={Cat.Archive} title={t("resolvedEmpty")} />
          ) : (
            <EmptyNotice cat={Cat.Resting} title={t(`empty.${tab}`)}>
              <Trans
                t={t}
                i18nKey={`empty.${tab}Text`}
                components={{ pairing: <Link href="/bank/accounts" /> }}
              />
            </EmptyNotice>
          )
        ) : (
          <ActivityDays items={items.data}>
            {(rows) => (
              <ul>
                {rows.map((x) => (
                  <TodoRow key={x.id} todo={x} resolved={resolved} />
                ))}
              </ul>
            )}
          </ActivityDays>
        )}
      </div>
      <Pagination replace links={items.links} />
    </>
  );
}
