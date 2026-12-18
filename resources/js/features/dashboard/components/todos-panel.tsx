import { Link } from "@inertiajs/react";
import {
  ArrowLeftRightIcon,
  BellIcon,
  EllipsisIcon,
  TriangleAlertIcon,
  ArrowUpRightIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";
import { cn } from "cn";
import { Section } from "@/types/shared";
import { WidgetSize } from "@/types/dashboard";
import { useAccess } from "@/features/navigation/lib/shell-props";
import type { TodoCounts } from "@/types/todos";
import { WidgetFrame } from "./widget-frame";

export function TodosWidget({ data: counts, size }: { data: TodoCounts; size: WidgetSize }) {
  const { t } = useTranslation("dashboard");
  const access = useAccess();
  const small = size === WidgetSize.Small;
  const items = [
    {
      key: "unpairedPayments",
      category: "unpaired_payments",
      icon: ArrowLeftRightIcon,
      tone: "bg-lilac",
    },
    { key: "reminders", category: "reminders", icon: TriangleAlertIcon, tone: "bg-gold" },
    { key: "others", category: "others", icon: EllipsisIcon, tone: "bg-mint" },
  ] as const;
  return (
    <WidgetFrame
      title={t("panels.todos")}
      icon={BellIcon}
      size={size}
      action={
        <Link href="/todos" aria-label={t("panels.todos")} className="p-1 text-foreground">
          <ArrowUpRightIcon className="size-4" />
        </Link>
      }
    >
      <ul
        className={cn("grid flex-1 auto-rows-fr", small ? "gap-1" : "gap-3 @3xl/slot:grid-cols-3")}
      >
        {items.map(({ key, category, icon: Icon, tone }) => {
          const count = counts[category];
          return (
            <li key={key}>
              <Link
                href={`/todos?category=${category}`}
                className={cn(
                  "group flex h-full items-center gap-3 rounded-xl text-body font-medium text-foreground hover:bg-wash",
                  small
                    ? "px-1"
                    : "bg-surface px-4 @3xl/slot:flex-col @3xl/slot:justify-center @3xl/slot:text-base",
                )}
              >
                <span
                  className={cn(
                    "grid shrink-0 place-items-center rounded-full text-ink",
                    tone,
                    small ? "size-7" : "size-10 @3xl/slot:size-14",
                  )}
                >
                  <Icon className={small ? "size-4" : "size-5 @3xl/slot:size-7"} />
                </span>
                <span className="flex-1 group-hover:link-mark @3xl/slot:flex-none">
                  {t(`todos.${key}`)}
                </span>
                <strong
                  className={cn(
                    "font-heading tabular-nums",
                    !count && "text-muted-foreground",
                    small ? "text-lg" : "text-3xl @3xl/slot:text-hero-lg",
                  )}
                >
                  {count}
                </strong>
              </Link>
            </li>
          );
        })}
      </ul>
      {!small && (
        <div className="flex flex-wrap justify-between gap-2 text-body font-medium">
          {access.sees(Section.Expenses) && <Link href="/inbox">{t("todos.inbox")}</Link>}
          <Link href="/events">{t("todos.events")}</Link>
        </div>
      )}
    </WidgetFrame>
  );
}

TodosWidget.field = "todoCounts" as const;
TodosWidget.icon = BellIcon;
