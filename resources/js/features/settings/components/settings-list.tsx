import { normalized } from "@/lib/normalized";
import { ChevronLeftIcon, ChevronRightIcon } from "@/components/icons";
import { createPortal } from "react-dom";
import { useSettingsControls } from "@/features/settings/lib/pending-changes";
import { useState } from "react";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";

export function SettingsPager({ children }: { children: ReactNode }) {
  const controls = useSettingsControls();
  if (!controls) return children;
  return (
    controls.footer &&
    createPortal(<div className="settings-pager">{children}</div>, controls.footer)
  );
}

interface Props<T> {
  pageFooter?: boolean;
  items: T[];
  text: (item: T) => string;
  pageSize?: number;
  selectedIndex?: number;
  children: (rows: T[]) => ReactNode;
}

export function SettingsList<T>({
  pageFooter = false,
  items,
  text,
  pageSize = 6,
  selectedIndex = -1,
  children,
}: Props<T>) {
  const { t } = useTranslation("settings");
  const [query, setQuery] = useState("");
  const selected = items[selectedIndex];
  const selection = selected && `${selectedIndex}:${text(selected)}`;
  const [previous, setPrevious] = useState(selection);
  const [page, setPage] = useState(Math.floor(Math.max(0, selectedIndex) / pageSize));
  if (items.length <= pageSize) return children(items);

  const terms = normalized(query).split(/\s+/);
  const filtered = query
    ? items.filter((item) => {
        const value = normalized(text(item));
        return terms.every((part) => value.includes(part));
      })
    : items;
  if (selection !== previous) {
    setPrevious(selection);
    if (selected) {
      const match = filtered.indexOf(selected);
      if (match < 0) setQuery("");
      setPage(Math.floor((match < 0 ? selectedIndex : match) / pageSize));
    }
  }
  const total = filtered.length;
  const pages = Math.ceil(total / pageSize);
  const current = Math.max(0, Math.min(page, pages - 1));
  const start = current * pageSize;
  const pager = (
    <div className="settings-list-pager">
      <span role="status" className="text-sm whitespace-nowrap text-muted-foreground tabular-nums">
        {total === 0
          ? t("rows.none")
          : t("rows.range", { start: start + 1, end: Math.min(start + pageSize, total), total })}
      </span>
      {pages > 1 && (
        <>
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            aria-label={t("rows.prev")}
            disabled={!current}
            onClick={() => setPage(current - 1)}
          >
            <ChevronLeftIcon />
          </Button>
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            aria-label={t("rows.next")}
            disabled={current === pages - 1}
            onClick={() => setPage(current + 1)}
          >
            <ChevronRightIcon />
          </Button>
        </>
      )}
    </div>
  );
  return (
    <>
      <div className="settings-search">
        <div className="settings-query">
          <Input
            type="search"
            size="sm"
            aria-label={t("rows.search")}
            placeholder={t("rows.search")}
            value={query}
            onKeyDown={(event) => {
              if (event.key === "Enter") event.preventDefault();
              if (event.key === "Escape" && query) {
                event.preventDefault();
                event.stopPropagation();
                setQuery("");
                setPage(0);
              }
            }}
            onChange={(e) => {
              setQuery(e.target.value);
              setPage(0);
            }}
          />
        </div>
        {pageFooter && pages > 1 ? <SettingsPager>{pager}</SettingsPager> : pager}
      </div>
      {total > 0 && children(filtered.slice(start, start + pageSize))}
    </>
  );
}
