import { Link, router } from "@inertiajs/react";
import { useId, useLayoutEffect, useRef } from "react";
import type { ReactNode } from "react";
import { PlusIcon, StarIcon } from "@/components/icons";

import { Button } from "@/components/ui/button";
import { SettingsList } from "@/features/settings/components/settings-list";
import { useCanLeave } from "@/features/settings/lib/pending-changes";

type Choice = {
  title: string;
  clampTitle?: boolean;
  detail?: string;
  keywords?: string;
  icon?: ReactNode;
  star?: string;
} & (
  | { id: number; onSelect: () => void; href?: never }
  | { id: string; href: string; onSelect?: never }
);

interface EmptyContent {
  art: ReactNode;
  title: string;
  description?: ReactNode;
  extra?: ReactNode;
}

export function SettingsEmpty({
  art,
  title,
  description,
  extra,
  children,
}: EmptyContent & { children?: ReactNode }) {
  return (
    <div className="settings-empty">
      <div className="flex max-w-md flex-col items-center gap-5 text-center">
        {art}
        <div className="space-y-2">
          <h2 className="text-title font-bold tracking-tight text-balance">{title}</h2>
          {description && (
            <p className="leading-relaxed text-pretty wrap-anywhere text-muted-foreground">
              {description}
            </p>
          )}
        </div>
        {children}
      </div>
      {extra && <div className="mt-9 w-full max-w-lg">{extra}</div>}
    </div>
  );
}

interface Props {
  label: string;
  items: Choice[];
  pageSize?: number;
  empty?: EmptyContent;
  selected?: string | number;
  add?: { label: string; active: boolean; onClick: () => void };
  children: ReactNode;
}

export function DefaultStar({ label }: { label: string }) {
  return (
    <span title={label} className="shrink-0">
      <span className="sr-only">{label}</span>
      <StarIcon className="size-4.5 fill-gold text-ink" />
    </span>
  );
}

function revealSelection(row: HTMLLIElement | null) {
  row?.scrollIntoView({ block: "nearest", inline: "nearest" });
}

export function SettingsSplit({
  label,
  items,
  selected,
  add,
  children,
  empty,
  pageSize = 10,
}: Props) {
  const canLeave = useCanLeave();
  const detail = useRef<HTMLDivElement>(null);
  const create = useRef<HTMLButtonElement>(null);
  const creating = add?.active;
  const wasCreating = useRef(false);
  useLayoutEffect(() => {
    if (detail.current) detail.current.scrollTop = 0;
    if (wasCreating.current && !creating) create.current?.focus({ preventScroll: true });
    wasCreating.current = !!creating;
    if (!creating || window.matchMedia("(pointer:coarse)").matches) return;
    detail.current
      ?.querySelector<HTMLInputElement>(
        "input:not([type=hidden],[type=checkbox],[type=radio],[tabindex='-1']):enabled",
      )
      ?.focus({ preventScroll: true });
  }, [selected, creating]);

  const change = (action: () => void) => {
    if (canLeave(action)) action();
  };
  if (!items.length && empty && !creating) {
    return (
      <SettingsEmpty {...empty}>
        {add && (
          <Button
            ref={create}
            type="button"
            variant="secondary"
            size="lg"
            onClick={() => change(add.onClick)}
          >
            <PlusIcon data-icon="inline-start" />
            {add.label}
          </Button>
        )}
      </SettingsEmpty>
    );
  }
  return (
    <div className="settings-split" data-empty={!items.length}>
      {items.length > 0 && (
        <nav aria-label={label} className="settings-choices">
          <h2 className="hidden px-3 pb-3 text-xs font-bold tracking-wider text-muted-foreground uppercase md:block">
            {label}
          </h2>
          <div className="flex min-h-0 min-w-0 flex-1 flex-col">
            <SettingsList
              key={items.length}
              items={items}
              pageSize={pageSize}
              selectedIndex={items.findIndex((item) => item.id === selected)}
              text={(item) => [item.title, item.detail, item.keywords].join(" ")}
            >
              {(rows) => (
                <ul>
                  {rows.map((item) => {
                    const active = selected === item.id;
                    const content = (
                      <>
                        {item.icon}
                        <span className="min-w-0 flex-1 leading-tight">
                          <span
                            title={item.clampTitle ? item.title : undefined}
                            className={
                              item.clampTitle
                                ? "block truncate font-bold md:line-clamp-2 md:whitespace-normal md:wrap-anywhere"
                                : "block truncate font-bold md:whitespace-normal md:wrap-anywhere"
                            }
                          >
                            {item.title}
                          </span>
                          {item.detail && (
                            <span className="mt-1 block truncate text-xs font-medium text-muted-foreground tabular-nums lg:text-sm">
                              {item.detail}
                            </span>
                          )}
                        </span>
                        {item.star && <DefaultStar label={item.star} />}
                      </>
                    );
                    return (
                      <li
                        key={item.id}
                        ref={active ? revealSelection : undefined}
                        className="max-w-56 shrink-0 md:max-w-none"
                      >
                        {item.href !== undefined ? (
                          <Link
                            className="settings-choice"
                            href={item.href}
                            aria-current={active ? "page" : undefined}
                            onBefore={() => !active && canLeave(() => router.visit(item.href))}
                          >
                            {content}
                          </Link>
                        ) : (
                          <button
                            type="button"
                            className="settings-choice"
                            aria-pressed={active}
                            onClick={() => {
                              if (!active) change(item.onSelect);
                            }}
                          >
                            {content}
                          </button>
                        )}
                      </li>
                    );
                  })}
                </ul>
              )}
            </SettingsList>
          </div>
          {add && (
            <button
              type="button"
              className="settings-choice-add"
              ref={create}
              aria-label={add.label}
              title={add.label}
              aria-pressed={add.active}
              onClick={() => {
                if (!add.active) change(add.onClick);
              }}
            >
              <PlusIcon className="size-5 shrink-0" />
              <span className="hidden md:inline">{add.label}</span>
            </button>
          )}
        </nav>
      )}
      <div
        ref={detail}
        className="@container/detail min-h-0 min-w-0 overflow-y-auto overscroll-contain px-gutter py-panel"
      >
        {children}
      </div>
    </div>
  );
}

export function SettingsDetail({
  title,
  icon,
  hint,
  children,
}: {
  title: string;
  icon?: ReactNode;
  hint?: ReactNode;
  children: ReactNode;
}) {
  const id = useId();
  return (
    <section aria-labelledby={id} className="flex min-w-0 flex-col gap-5">
      <div>
        <div className="flex items-center justify-between gap-3">
          <h2 id={id} className="min-w-0 text-title font-bold tracking-tight wrap-anywhere">
            {title}
          </h2>
          {icon}
        </div>
        {hint && <div className="mt-2 text-sm wrap-anywhere text-muted-foreground">{hint}</div>}
      </div>
      {children}
    </section>
  );
}
