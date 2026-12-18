import { Head, Link, router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { BellIcon, CheckIcon, EllipsisIcon, HistoryIcon, ListFilterIcon } from "@/components/icons";
import { Segmented } from "@/components/common/segmented";
import { Button } from "@/components/ui/button";
import { DialogTitle } from "@/components/ui/dialog";
import {
  DropdownMenu,
  DropdownMenuTrigger,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu";
import { useShellProps } from "@/features/navigation/lib/shell-props";
import { RssFeeds } from "./rss-feeds";
import type { FeedLinks } from "@/types/feeds";
import { Activity } from "@/features/activity/lib/activity";

type Filter = { label: string; href: string; active?: boolean; count?: number };
interface Props {
  view: Activity;
  title: string;
  filters: Filter[];
  history?: Filter;
  feeds: FeedLinks;
  complete?: { label: string; run: () => void; busy: boolean };
}

export function ActivityHeader({ view, title, filters, history, feeds, complete }: Props) {
  const { t } = useTranslation("todos");
  const { t: tc } = useTranslation();
  const count = useShellProps().todos?.all;
  const Icon = view === Activity.Events || history?.active ? HistoryIcon : BellIcon;
  const filtered = history?.active || filters.slice(1).some((f) => f.active);
  return (
    <header className="shrink-0 px-4 pt-3 pb-3 sm:px-6">
      <Head title={title} />
      <div className="flex min-h-10 items-center gap-3 pr-10">
        <span className="grid size-9 -rotate-6 shrink-0 place-items-center rounded-xl border border-ink bg-gold text-ink shadow-key">
          <Icon className="size-5" />
        </span>
        <div className="min-w-0 flex-1">
          <DialogTitle>{title}</DialogTitle>
        </div>
        <RssFeeds feeds={feeds} />
        {complete && (
          <DropdownMenu>
            <DropdownMenuTrigger
              render={<Button variant="ghost" size="icon" aria-label={tc("actions.more")} />}
            >
              <EllipsisIcon />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              <DropdownMenuItem disabled={complete.busy} onClick={complete.run}>
                <CheckIcon />
                {complete.label}
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        )}
      </div>
      <div className="mt-4 flex items-center gap-2">
        <div className="min-w-0 flex-1">
          <Segmented
            value={view}
            aria-label={t("title")}
            className="w-full"
            onChange={(href) => router.visit(href, { replace: true })}
            options={[
              {
                value: Activity.Tasks,
                label: (
                  <>
                    {t("attention")}
                    {!!count && <span className="ml-1 font-bold tabular-nums">{count}</span>}
                  </>
                ),
              },
              { value: Activity.Events, label: t("events") },
            ]}
          />
        </div>
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                variant={filtered ? "soft" : "outline"}
                size="icon"
                aria-label={t("filter")}
                title={t("filter")}
              />
            }
          >
            <ListFilterIcon />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-68 max-w-(--available-width)">
            {filters.map((f) => (
              <DropdownMenuItem
                key={f.href}
                variant="navigation"
                aria-current={f.active ? "page" : undefined}
                render={<Link replace href={f.href} />}
              >
                <span className="flex-1">{f.label}</span>
                {f.count !== undefined && (
                  <span className="text-muted-foreground tabular-nums">{f.count}</span>
                )}
                {f.active && <CheckIcon />}
              </DropdownMenuItem>
            ))}
            {history && (
              <>
                <DropdownMenuSeparator />
                <DropdownMenuItem render={<Link replace href={history.href} />}>
                  {history.active ? <BellIcon /> : <HistoryIcon />}
                  {history.label}
                </DropdownMenuItem>
              </>
            )}
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  );
}
