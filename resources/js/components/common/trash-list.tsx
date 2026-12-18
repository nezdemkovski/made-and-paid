import { Link, router } from "@inertiajs/react";
import { RotateCcwIcon, Trash2Icon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { Pagination } from "@/components/common/pagination";
import { EmptyNotice } from "@/components/common/empty-notice";
import { Cat } from "@/components/layout/cats";
import { inner } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { useToday } from "@/features/navigation/lib/shell-props";
import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { date, money } from "@/lib/format";
import { cn } from "cn";
import type { ListKind } from "@/types/lists";
import type { Paginator } from "@/types/shared";

export type TrashItem = {
  id: number;
  number: string;
  party: string;
  total: string;
  currency: string;
  deletedAt: string | null;
  canRestore?: boolean;
};

export function TrashList<T>({
  kind,
  paginator,
  item,
  emptyText,
}: {
  kind: ListKind;
  paginator: Paginator<T>;
  item: (row: T) => TrashItem;
  emptyText?: string;
}) {
  const { t } = useTranslation();
  const [confirm, dialog] = useConfirm();
  const basePath = `/trashed-${kind}`;
  const items = paginator.data.map(item);
  const now = useToday();
  const clock = useCompanyClock();
  return (
    <>
      {dialog}
      {!(emptyText && items.length === 0) && (
        <div className={cn(inner, "py-6")}>
          <Alert>
            <AlertDescription>{t("trash.intro")}</AlertDescription>
          </Alert>
        </div>
      )}
      {items.length === 0 ? (
        <div className="border-t">
          <EmptyNotice cat={Cat.Trash} title={t("trash.empty")}>
            {emptyText}
          </EmptyNotice>
        </div>
      ) : (
        <ul className="border-t">
          {items.map((entry) => {
            const day = entry.deletedAt ? clock.day(entry.deletedAt) : null;
            return (
              <li
                key={entry.id}
                className={cn(inner, "flex flex-wrap items-center gap-x-4 gap-y-1 border-b py-3")}
              >
                <Link
                  href={`/${kind}/${entry.id}`}
                  className="w-32 flex-none font-semibold text-primary hover:link-mark"
                >
                  {entry.number}
                </Link>
                <span className="w-32 flex-none text-sm text-muted-foreground">
                  {day &&
                    (day === now
                      ? t("trash.deletedToday", { context: kind })
                      : t("trash.deletedOn", { context: kind, date: date(day) }))}
                </span>
                <span className="min-w-0 flex-1 truncate text-muted-foreground">{entry.party}</span>
                <span className="tabular-nums">{money(entry.total, entry.currency)}</span>
                <span className="flex gap-1">
                  {entry.canRestore !== false && (
                    <Button
                      variant="outline"
                      size="sm"
                      onClick={() =>
                        router.put(`${basePath}/${entry.id}`, {}, { preserveScroll: true })
                      }
                    >
                      <RotateCcwIcon data-icon="inline-start" />
                      {t("trash.restore")}
                    </Button>
                  )}
                  <Button
                    variant="link-muted"
                    size="sm"
                    onClick={() =>
                      confirm({
                        title: t(`trash.confirmDestroy.${kind}.title`, { number: entry.number }),
                        description: t(`trash.confirmDestroy.${kind}.description`),
                        confirm: t("trash.destroy"),
                        destructive: true,
                        onConfirm: () =>
                          router.delete(`${basePath}/${entry.id}`, { preserveScroll: true }),
                      })
                    }
                  >
                    <Trash2Icon data-icon="inline-start" />
                    {t("trash.destroy")}
                  </Button>
                </span>
              </li>
            );
          })}
        </ul>
      )}
      <Pagination links={paginator.links} />
    </>
  );
}
