import { useLayoutEffect, useRef, useState } from "react";
import { Link, router } from "@inertiajs/react";
import {
  ArrowRightLeftIcon,
  CalendarIcon,
  ChevronLeftIcon,
  ChevronRightIcon,
  CirclePlusIcon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { ButtonLink } from "@/components/common/button-link";
import { CatSpot } from "@/components/common/cat-spot";
import { Cat } from "@/components/layout/cats";
import { PageHeader, Panel } from "@/components/layout/page";
import { Initials } from "@/components/common/initials";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { Section } from "@/types/shared";
import { Button } from "@/components/ui/button";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/ui/empty";
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select";
import type { DealBoard, DealBoardColumn } from "@/types/deals";
import { useAccess, useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { ContentWidth } from "@/layouts/content-width";
import { date, money } from "@/lib/format";
import { cn } from "cn";

interface Props {
  board: DealBoard;
}

const stageTints = ["bg-secondary", "bg-lilac", "bg-peach", "bg-mint"];

const moveDeal = (dealId: number, stageId: number) =>
  router.put(
    `/deals/${dealId}/stage`,
    { deal_stage_id: stageId },
    {
      preserveScroll: true,
      onSuccess: () => {
        requestAnimationFrame(() => {
          const card = document.getElementById(`deal-${dealId}`);
          card?.querySelector("button")?.focus({ preventScroll: true });
          card?.scrollIntoView({ block: "nearest", inline: "nearest" });
        });
      },
    },
  );

function Column({
  column,
  columns,
  index,
}: {
  column: DealBoardColumn;
  columns: DealBoardColumn[];
  index: number;
}) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("deals");
  const [over, setOver] = useState(false);
  const writable = useAccess().writes(Section.Contacts);
  const targets = columns.filter((stage) => stage.stage_id !== column.stage_id);
  return (
    <section
      aria-label={column.name}
      className={cn(
        "flex w-5/6 max-w-96 flex-none snap-start flex-col overflow-clip rounded-2xl border bg-surface sm:min-w-64 sm:flex-1",
        over && "border-primary bg-primary-soft",
      )}
      onDragOver={(e) => {
        if (!writable || !e.dataTransfer.types.includes("text/deal")) return;
        e.preventDefault();
        setOver(true);
      }}
      onDragLeave={() => setOver(false)}
      onDrop={(e) => {
        e.preventDefault();
        setOver(false);
        const id = Number(e.dataTransfer.getData("text/deal"));
        if (writable && id) moveDeal(id, column.stage_id);
      }}
    >
      <header
        className={cn(
          "border-b border-ink/15 px-4 py-4 text-ink",
          stageTints[index % stageTints.length],
        )}
      >
        <h2 className="text-lg font-bold wrap-anywhere">
          <span className="sr-only">{t("board.stage")}</span> {column.name}
          {column.deals.length > 0 && ` (${column.deals.length})`}
        </h2>
        <div className="mt-2 text-sm text-ink/80">
          <span className="sr-only">{t("board.total")}</span>{" "}
          <span className="font-heading text-2xl font-bold tracking-tight tabular-nums wrap-anywhere">
            {money(column.total, localCurrency)}
          </span>
        </div>
      </header>
      <ul className="flex flex-col gap-3 p-2.5">
        {column.deals.map((d) => (
          <li
            key={d.id}
            id={`deal-${d.id}`}
            draggable={writable}
            onDragStart={(e) => e.dataTransfer.setData("text/deal", String(d.id))}
            className={cn(
              "rounded-xl border bg-card p-3.5 text-sm shadow-sheet hover:border-input",
              writable && "cursor-grab",
            )}
          >
            <div className="flex items-start justify-between gap-2">
              <Link
                href={`/deals/${d.id}`}
                className="text-base font-bold text-foreground hover:text-primary wrap-anywhere"
              >
                {d.name}
              </Link>
              {writable && targets.length > 0 && (
                <DropdownMenu>
                  <DropdownMenuTrigger
                    render={
                      <Button
                        size="icon-sm"
                        variant="outline"
                        aria-label={t("moveDeal", { name: d.name })}
                      />
                    }
                  >
                    <ArrowRightLeftIcon />
                  </DropdownMenuTrigger>
                  <DropdownMenuContent align="end">
                    <DropdownMenuGroup>
                      <DropdownMenuLabel>{t("moveTo")}</DropdownMenuLabel>
                      {targets.map((stage) => (
                        <DropdownMenuItem
                          key={stage.stage_id}
                          onClick={() => moveDeal(d.id, stage.stage_id)}
                        >
                          {stage.name}
                        </DropdownMenuItem>
                      ))}
                    </DropdownMenuGroup>
                  </DropdownMenuContent>
                </DropdownMenu>
              )}
            </div>
            {d.amount !== null && (
              <div className="mt-1 mb-4 font-semibold tabular-nums wrap-anywhere">
                <span className="sr-only">{t("board.value")} </span>
                {money(d.amount, d.currency)}
              </div>
            )}
            <Link
              href={`/contacts/${d.contact_id}`}
              className="mt-2 flex items-center gap-2 text-sm text-muted-foreground hover:text-primary"
            >
              <Initials name={d.contact_name} />
              <span className="truncate">{d.contact_name}</span>
            </Link>
            {d.next_step && (
              <div className="mt-3 border-t border-dashed pt-3">
                <p className="wrap-anywhere">{d.next_step.name}</p>
                <span
                  className={cn(
                    "mt-1 flex items-center gap-1.5 text-xs font-medium",
                    d.next_step.overdue ? "text-destructive" : "text-muted-foreground",
                  )}
                >
                  <CalendarIcon className="size-3.5" />
                  {d.next_step.due_today ? t("nextSteps.today") : date(d.next_step.due_on)}
                </span>
              </div>
            )}
          </li>
        ))}
        {column.deals.length === 0 && (
          <li className="rounded-xl border border-dashed border-input px-3 py-8 text-center text-sm text-muted-foreground">
            {t("board.empty")}
          </li>
        )}
      </ul>
    </section>
  );
}

export default function Board({ board }: Props) {
  const { t } = useTranslation("deals");
  const scroller = useRef<HTMLDivElement>(null);
  const [arrows, setArrows] = useState({ left: false, right: false });
  const access = useAccess();
  useLayoutEffect(() => {
    const rail = scroller.current;
    if (!rail) return;
    const update = () => {
      const left = rail.scrollLeft > 1;
      const right = rail.scrollWidth - rail.clientWidth - rail.scrollLeft > 1;
      setArrows((prev) => (prev.left === left && prev.right === right ? prev : { left, right }));
    };
    const observer = new ResizeObserver(update);
    observer.observe(rail);
    rail.addEventListener("scroll", update);
    update();
    return () => {
      observer.disconnect();
      rail.removeEventListener("scroll", update);
    };
  }, [board.flow_id, board.columns.length]);
  const scroll = (dir: number) => {
    const rail = scroller.current;
    const width = rail?.firstElementChild?.getBoundingClientRect().width;
    if (rail && width) rail.scrollBy({ left: dir * (width + 16) });
  };
  if (board.flows.length === 0) {
    return (
      <Panel>
        <Empty className="my-6">
          <EmptyHeader>
            <CatSpot src={Cat.Goals} />
            <EmptyTitle>{t("intro.title")}</EmptyTitle>
            <EmptyDescription>{t("intro.text")}</EmptyDescription>
          </EmptyHeader>
          {access.writes(Section.Settings) && (
            <EmptyContent>
              <ButtonLink variant="secondary" href="/settings/deal-flows/create">
                {t("intro.start")}
              </ButtonLink>
            </EmptyContent>
          )}
        </Empty>
      </Panel>
    );
  }

  return (
    <>
      <PageHeader
        actions={
          access.writes(Section.Contacts) && (
            <ButtonLink
              variant="secondary"
              href={board.flow_id ? `/deals/create?deal_flow_id=${board.flow_id}` : "/deals/create"}
            >
              <CirclePlusIcon data-icon="inline-start" />
              {t("new")}
            </ButtonLink>
          )
        }
      />
      <div className="px-3 md:px-0">
        <div className="mb-4 flex min-w-0 items-center gap-2">
          {board.flows.length === 1 && (
            <h2 className="min-w-0 flex-1 truncate text-xl font-bold">{board.flows[0]?.name}</h2>
          )}
          {board.flows.length > 1 && (
            <NativeSelect
              aria-label={t("form.flow")}
              value={board.flow_id ?? ""}
              onChange={(e) =>
                router.get(
                  "/deal-board",
                  { deal_flow_id: Number(e.target.value) },
                  { preserveState: true, replace: true },
                )
              }
            >
              {board.flows.map((f) => (
                <NativeSelectOption key={f.id} value={f.id}>
                  {f.name}
                </NativeSelectOption>
              ))}
            </NativeSelect>
          )}
          {(arrows.left || arrows.right) && (
            <div className="ml-auto flex gap-1">
              <Button
                variant="outline"
                size="icon-sm"
                disabled={!arrows.left}
                aria-label={t("board.scrollLeft")}
                onClick={() => scroll(-1)}
              >
                <ChevronLeftIcon />
              </Button>
              <Button
                variant="outline"
                size="icon-sm"
                disabled={!arrows.right}
                aria-label={t("board.scrollRight")}
                onClick={() => scroll(1)}
              >
                <ChevronRightIcon />
              </Button>
            </div>
          )}
        </div>
        <div
          ref={scroller}
          className="flex snap-x gap-4 overflow-x-auto pb-5 motion-safe:scroll-smooth"
        >
          {board.columns.map((c, index) => (
            <Column key={c.stage_id} column={c} columns={board.columns} index={index} />
          ))}
        </div>
      </div>
    </>
  );
}

Board.layout = { width: ContentWidth.Full };
