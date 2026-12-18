import { Hotkeys, ShortcutGroup } from "@/features/navigation/lib/hotkeys";
import { router } from "@inertiajs/react";
import { useHotkey } from "@tanstack/react-hotkeys";
import { useRef } from "react";
import { useTranslation } from "react-i18next";

import { SectionArt } from "@/components/layout/section-art";
import { ArrowRightIcon } from "@/components/icons";
import { Button } from "@/components/ui/button";
import {
  Command,
  CommandEmpty,
  CommandGroup,
  CommandInput,
  CommandItem,
  CommandList,
} from "@/components/ui/command";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { Kbd } from "@/components/ui/kbd";
import { normalized } from "@/lib/normalized";
import type { NavTarget, ShortcutTarget } from "../lib/navigation";
import { Keys } from "./kbd";

function KeyboardArt() {
  return (
    <svg
      aria-hidden="true"
      viewBox="0 0 72 60"
      className="hidden w-16 shrink-0 text-ink sm:block"
      stroke="currentColor"
      strokeWidth="2.5"
      strokeLinejoin="round"
      strokeLinecap="round"
    >
      <path
        fill="var(--color-gold)"
        stroke="none"
        d="M5 32C2 12 20 1 43 4s28 22 21 38-28 17-44 10C11 48 6 41 5 32Z"
      />
      <g transform="rotate(-9 35 32)">
        <rect x="7" y="23" width="56" height="27" rx="5" fill="var(--color-mint)" />
        <rect x="7" y="18" width="56" height="27" rx="5" fill="var(--color-paper)" />
        <path strokeDasharray="2 5" strokeWidth="3" d="M13 24h44M16 31h37" />
        <path d="M14 38h3m6 0h22" />
        <rect x="50" y="35" width="8" height="6" rx="1" fill="var(--color-peach)" />
      </g>
      <path d="m49 8 2-5m5 7 5-4m0 9 6-1" />
    </svg>
  );
}

function matchShortcut(_value: string, search: string, keywords: string[] = []) {
  const [name = "", keys = ""] = keywords;
  const term = normalized(search);
  return normalized(name).includes(term) || keys.toLowerCase().startsWith(term.replaceAll(" ", ""))
    ? 1
    : 0;
}

function LauncherKey({ launch }: { launch: () => void }) {
  useHotkey(Hotkeys.Launcher, launch, { requireReset: true });
  return null;
}

export function ShortcutsDialog({
  open,
  targets,
  create,
  onOpenChange,
  onClosed,
  onPalette,
}: {
  open: boolean;
  targets: ShortcutTarget[];
  create?: NavTarget;
  onOpenChange: (open: boolean) => void;
  onClosed: () => void;
  onPalette: () => void;
}) {
  const { t } = useTranslation("shell");
  const input = useRef<HTMLInputElement>(null);
  const launchAfterClose = useRef(false);
  const launch = () => {
    launchAfterClose.current = true;
    onOpenChange(false);
  };
  const go = (item: NavTarget) => {
    onOpenChange(false);
    router.visit(item.href);
  };
  const group = (title: string, items: ShortcutTarget[], color: string) =>
    items.length > 0 && (
      <CommandGroup
        heading={
          <span className="flex items-center gap-2 font-heading text-base font-bold text-foreground">
            <span className={`size-3 rounded-full border border-ink ${color}`} />
            {title}
          </span>
        }
      >
        {items.map((item) => {
          const name = t(`items.${item.key}`);
          const [first, second] = item.shortcut.defaultHotkey;
          return (
            <CommandItem
              key={item.key}
              value={item.key}
              keywords={[name, item.shortcut.defaultHotkey.join("")]}
              onSelect={() => go(item)}
            >
              <SectionArt item={item} />
              <span className="flex-1">{name}</span>
              <span className="flex items-center gap-1">
                <Kbd>{first}</Kbd>
                <ArrowRightIcon className="size-3 text-muted-foreground" />
                <Kbd>{second}</Kbd>
              </span>
            </CommandItem>
          );
        })}
      </CommandGroup>
    );
  return (
    <Dialog
      open={open}
      onOpenChange={onOpenChange}
      onOpenChangeComplete={(next) => {
        if (next) return;
        onClosed();
        if (launchAfterClose.current) onPalette();
      }}
    >
      <DialogContent
        initialFocus={(interaction) => (interaction === "touch" ? false : input.current)}
        className="flex h-160 max-h-dialog flex-col gap-0 overflow-hidden p-0 sm:max-w-4xl"
      >
        <LauncherKey launch={launch} />
        <Command label={t("shortcuts.title")} loop filter={matchShortcut} directory>
          <div className="flex shrink-0 flex-col gap-3 px-4 pt-4 sm:px-6 sm:pt-5 md:flex-row md:items-center md:pr-14">
            <div className="flex flex-1 items-center gap-3 pr-9 md:pr-0">
              <KeyboardArt />
              <div>
                <DialogTitle>{t("shortcuts.title")}</DialogTitle>
                <DialogDescription>{t("shortcuts.description")}</DialogDescription>
              </div>
            </div>
            <div className="md:w-68">
              <CommandInput
                ref={input}
                placeholder={t("shortcuts.search")}
                aria-label={t("shortcuts.search")}
              />
            </div>
          </div>
          <CommandList columns>
            <CommandEmpty>{t("palette.empty")}</CommandEmpty>
            {group(
              t("shortcuts.jump"),
              targets.filter(({ shortcut }) => shortcut.meta?.group === ShortcutGroup.Jump),
              "bg-gold",
            )}
            {group(
              t("shortcuts.create"),
              targets.filter(({ shortcut }) => shortcut.meta?.group === ShortcutGroup.Create),
              "bg-mint",
            )}
            {group(
              t("shortcuts.documents"),
              targets.filter(({ shortcut }) => shortcut.meta?.group === ShortcutGroup.Documents),
              "bg-peach",
            )}
            {group(
              t("shortcuts.more"),
              targets.filter(({ shortcut }) => shortcut.meta?.group === ShortcutGroup.More),
              "bg-lilac",
            )}
          </CommandList>
        </Command>
        <div className="flex shrink-0 flex-wrap items-center justify-between gap-2 bg-wash px-4 py-2 sm:px-6">
          <Button variant="ghost" size="sm" onClick={launch}>
            {t("shortcuts.palette")} <Keys shortcut={Hotkeys.Launcher} />
          </Button>
          {create && (
            <Button variant="ghost" size="sm" onClick={() => go(create)}>
              {t(`create.${create.key}` as "create.newInvoice")}{" "}
              <Kbd>{Hotkeys.Create.defaultHotkey}</Kbd>
            </Button>
          )}
        </div>
      </DialogContent>
    </Dialog>
  );
}
