import { Hotkeys } from "@/features/navigation/lib/hotkeys";
import { useHotkey } from "@tanstack/react-hotkeys";
import { SectionArt } from "@/components/layout/section-art";
import { useRef, type ReactNode } from "react";
import { defaultFilter, useCommandState } from "cmdk";
import { router } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { SearchIcon, SettingsIcon } from "@/components/icons";

import {
  CommandDialog,
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
  CommandSeparator,
  CommandShortcut,
} from "@/components/ui/command";
import { Keys } from "./kbd";
import { INVOICE_SEARCH, JUMP_TO, QUICK_ADD } from "@/features/navigation/lib/navigation";
import type { NavTarget } from "@/features/navigation/lib/navigation";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { QuickSearchGroups } from "@/features/search/components/quick-search-groups";
import { SETTINGS_HOME } from "@/features/settings/lib/settings-layout";
import { useSettingsGroups } from "@/features/settings/lib/settings-pages";

const SearchCommand = {
  All: "all-results",
  Invoices: "search-invoices-query",
} as const;

const matchCommand = (value: string, search: string, keywords?: string[]) =>
  defaultFilter(
    value,
    search,
    value === SearchCommand.All || value === SearchCommand.Invoices ? [search] : keywords,
  );

export function CommandPalette({
  open,
  onOpenChange,
  onClosed,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onClosed: (showHelp: boolean) => void;
}) {
  const helpAfterClose = useRef(false);
  const access = useAccess();
  const settings = useSettingsGroups();
  const { t } = useTranslation("shell");
  const { t: tSettings } = useTranslation("settings");
  const go = (href: string) => {
    onOpenChange(false);
    router.visit(href);
  };
  const item = (target: NavTarget, group: string) => (
    <CommandItem
      key={`${group}-${target.key}`}
      value={`${group}-${target.key}`}
      keywords={[t(`items.${target.key}`), target.parent ? t(`items.${target.parent}`) : ""]}
      onSelect={() => go(target.href)}
    >
      <SectionArt item={target} />
      {t(`items.${target.key}`)}
      {target.parent && (
        <span className="ml-auto text-xs text-muted-foreground">{t(`items.${target.parent}`)}</span>
      )}
      {target.shortcut && (
        <CommandShortcut aria-hidden>
          <Keys shortcut={target.shortcut} />
        </CommandShortcut>
      )}
    </CommandItem>
  );
  const settingsItem = (entry: (typeof settings)[number]["entries"][number]) => (
    <CommandItem
      key={`settings-${entry.key}`}
      value={`settings-${entry.key}`}
      keywords={entry.keywords}
      onSelect={() => go(entry.href)}
    >
      <entry.icon />
      {entry.label}
    </CommandItem>
  );

  return (
    <CommandDialog
      open={open}
      onOpenChange={onOpenChange}
      onOpenChangeComplete={(next) => {
        if (!next) onClosed(helpAfterClose.current);
      }}
      title={t("palette.title")}
      description={t("palette.description")}
      className="top-1/2 -translate-y-1/2 sm:max-w-xl"
      showCloseButton
    >
      <LauncherShortcut close={() => onOpenChange(false)} />
      <Command loop filter={matchCommand}>
        <CommandInput
          placeholder={t("palette.placeholder")}
          aria-label={t("palette.placeholder")}
        />
        <CommandList className="h-112 max-h-launcher">
          <CommandEmpty>{t("palette.empty")}</CommandEmpty>
          <SearchResults open={open} go={go} />
          <CommandGroup heading={t("palette.jumpTo")}>
            {JUMP_TO.filter(access.opens).map((target) => item(target, "jump"))}
          </CommandGroup>
          <CommandGroup heading={t("palette.create")}>
            {QUICK_ADD.filter(access.creates).map((target) => item(target, "create"))}
          </CommandGroup>
          <CommandGroup heading={t("palette.settings")}>
            <CommandItem
              value="settings"
              keywords={[tSettings("title"), tSettings("profileTitle")]}
              onSelect={() => go(SETTINGS_HOME)}
            >
              <SettingsIcon />
              {t("palette.settings")}
            </CommandItem>
            {settings.flatMap((group) => group.entries.map(settingsItem))}
          </CommandGroup>
          <CommandSeparator />
          <CommandGroup heading={t("palette.search")}>
            {access.opens(INVOICE_SEARCH) && (
              <InvoiceSearch go={go}>{item(INVOICE_SEARCH, "search")}</InvoiceSearch>
            )}
          </CommandGroup>
        </CommandList>
      </Command>
      <div className="flex justify-end bg-wash px-3 py-1">
        <Button
          variant="ghost-muted"
          size="sm"
          onClick={() => {
            helpAfterClose.current = true;
            onOpenChange(false);
          }}
        >
          {t("shortcuts.title")}
          <Keys shortcut={Hotkeys.Help} />
        </Button>
      </div>
    </CommandDialog>
  );
}

function SearchResults({ open, go }: { open: boolean; go: (href: string) => void }) {
  const { t } = useTranslation("shell");
  const q = useCommandState((state) => state.search.trim());
  if (q.length < 2) return null;
  return (
    <>
      <QuickSearchGroups query={q} enabled={open} onSelect={go} />
      <CommandGroup heading={t("palette.search")}>
        <CommandItem
          value={SearchCommand.All}
          onSelect={() => go(`/search?${new URLSearchParams({ q })}`)}
        >
          <SearchIcon />
          {t("catalog.viewAll", { query: q })}
        </CommandItem>
      </CommandGroup>
    </>
  );
}

function InvoiceSearch({ go, children }: { go: (href: string) => void; children: ReactNode }) {
  const { t } = useTranslation("shell");
  const q = useCommandState((state) => state.search.trim());
  if (!q) return children;
  return (
    <CommandItem
      value={SearchCommand.Invoices}
      onSelect={() => go(`/invoices?${new URLSearchParams({ q })}`)}
    >
      <SearchIcon />
      {t("palette.searchFor", { query: q })}
    </CommandItem>
  );
}

function LauncherShortcut({ close }: { close: () => void }) {
  useHotkey(Hotkeys.Launcher, close, { requireReset: true });
  return null;
}
