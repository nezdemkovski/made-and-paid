import { Hotkeys } from "@/features/navigation/lib/hotkeys";
import { identityLabel, registrationIdentity, useIdentityTypes } from "@/lib/identities";
import { sourceUrl } from "@/lib/source";
import { useInBackground, useWorkspaceAddress } from "@/lib/workspace";
import { useLayoutEffect, useRef, useState } from "react";
import {
  Dialog,
  DialogTrigger,
  DialogContent,
  DialogTitle,
  DialogClose,
} from "@/components/ui/dialog";
import type { Location } from "@/features/navigation/lib/use-current-section";
import { Link, router } from "@inertiajs/react";
import {
  XIcon,
  ChevronDownIcon,
  FileCodeIcon,
  CirclePlusIcon,
  LanguagesIcon,
  LogOutIcon,
  MenuIcon,
  BellIcon,
  SearchIcon,
  SettingsIcon,
  Building2Icon,
} from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { DASHBOARD, SECTION_NAV } from "@/features/navigation/lib/navigation";

import { SectionArt } from "@/components/layout/section-art";
import { Kbd } from "@/components/ui/kbd";
import { useFormatForDisplay } from "@tanstack/react-hotkeys";
import { ThemeMenu } from "@/components/layout/theme-menu";
import { Brand } from "@/components/layout/brand";

import { useAccess, useShellProps } from "@/features/navigation/lib/shell-props";
import { SETTINGS_HOME } from "@/features/settings/lib/settings-layout";
import { useSavePreferences } from "@/features/navigation/lib/use-preferences";
import { currentLanguage, type Language, languages, SUPPORTED_LANGUAGES } from "@/i18n";

import { cn } from "cn";
import { flag } from "@/lib/flag";

const signOut = () => router.post("/logout");
const switchTo = (id: number) => router.put("/settings/current-account", { account_id: id });
const groups = [
  { title: "work", keys: ["dashboard", "invoices", "estimates", "expenses", "subjects"] },
  { title: "manage", keys: ["deals", "inventory", "bank", "inbox"] },
  { title: "review", keys: ["reports", "exports"] },
] as const;

function useNavigation() {
  const access = useAccess();
  return groups
    .map(({ title, keys }) => ({
      title,
      items: keys.flatMap((key) =>
        SECTION_NAV.filter((item) => item.key === key && access.opens(item)),
      ),
    }))
    .filter((group) => group.items.length);
}

function Navigation({ location, close }: { location: Location; close?: () => void }) {
  const { t } = useTranslation();
  const { t: ts } = useTranslation("shell");
  const navigation = useNavigation();
  const access = useAccess();
  const { inboxCount } = useShellProps();
  const { section, child } = location;
  const [expanded, setExpanded] = useState(section?.key);
  const container = useRef<HTMLElement>(null);

  useLayoutEffect(() => {
    const nav = container.current;
    if (!nav) return;
    const target =
      nav.querySelector('[aria-expanded="true"]')?.closest("li") ??
      nav.querySelector('[aria-current="page"]');
    if (!target) return;
    const area = nav.getBoundingClientRect();
    const box = target.getBoundingClientRect();
    if (box.top < area.top) nav.scrollTop += box.top - area.top;
    else if (box.bottom > area.bottom)
      nav.scrollTop += Math.min(box.bottom - area.bottom, box.top - area.top);
  }, [expanded, child]);

  return (
    <nav ref={container} aria-label={t("nav.main")} className="index-tree">
      {navigation.map((group) => (
        <div key={group.title}>
          <p className="index-caption">{ts(`catalog.${group.title}`)}</p>
          <ul className="flex flex-col gap-0.5">
            {group.items.map((item) => {
              const children = item.children?.filter(access.opens);
              const active = section === item;
              const open = expanded === item.key;
              const label = ts(`items.${item.key}`);
              return (
                <li key={item.key}>
                  <div className={cn("index-row", active && "is-current")}>
                    <Link
                      href={item.href}
                      aria-current={active && (!child || !open) ? "page" : undefined}
                      onClick={close}
                      className="index-link group min-w-0 flex-1"
                    >
                      <SectionArt item={item} />
                      {label}
                      {item.key === "inbox" && !!inboxCount && (
                        <span className="ml-auto rounded-full bg-lilac px-2 text-xs leading-5 text-ink">
                          {inboxCount}
                        </span>
                      )}
                    </Link>
                    {!!children?.length && (
                      <button
                        type="button"
                        className="index-toggle"
                        aria-expanded={open}
                        aria-label={ts("location.pages", { name: label })}
                        onClick={() => setExpanded(open ? undefined : item.key)}
                      >
                        <ChevronDownIcon className="size-4" />
                      </button>
                    )}
                  </div>
                  {open && !!children?.length && (
                    <ul className="index-branch">
                      {children.map((entry) => (
                        <li key={entry.key}>
                          <Link
                            href={entry.href}
                            aria-current={child === entry ? "page" : undefined}
                            onClick={close}
                          >
                            {ts(`items.${entry.key}`)}
                          </Link>
                        </li>
                      ))}
                    </ul>
                  )}
                </li>
              );
            })}
          </ul>
        </div>
      ))}
    </nav>
  );
}

function MobileMenu({ location }: { location: Location }) {
  const { t } = useTranslation();
  const covered = useInBackground();
  const [open, setOpen] = useState(false);
  if (covered && open) setOpen(false);
  const close = () => setOpen(false);
  return (
    <Dialog open={open} onOpenChange={setOpen}>
      <DialogTrigger render={<Button variant="ghost" size="icon" aria-label={t("nav.menu")} />}>
        <MenuIcon />
      </DialogTrigger>
      <DialogContent size="navigation" showCloseButton={false}>
        <DialogTitle className="sr-only">{t("nav.menu")}</DialogTitle>
        <div className="flex items-center justify-between pl-2">
          <Brand />
          <DialogClose
            render={<Button variant="outline" size="icon-round" aria-label={t("actions.close")} />}
          >
            <XIcon />
          </DialogClose>
        </div>
        <Navigation location={location} close={close} />
        <div className="mt-auto flex shrink-0 items-center gap-2 border-t pt-2">
          <div className="min-w-0 flex-1">
            <AccountMenu />
          </div>
          <ThemeMenu />
          <Link
            href={SETTINGS_HOME}
            className="index-link"
            aria-label={t("nav.settings")}
            onClick={close}
          >
            <SettingsIcon className="size-5" />
          </Link>
        </div>
      </DialogContent>
    </Dialog>
  );
}

function AccountBadge({ name, current }: { name: string; current?: boolean }) {
  return (
    <span
      className={cn(
        "grid size-12 flex-none place-items-center rounded-lg border-2 bg-muted text-xl font-bold text-foreground",
        current ? "border-primary/40" : "border-transparent",
      )}
    >
      {name.trim().charAt(0).toUpperCase() || "?"}
    </span>
  );
}

function AccountSwitcher() {
  const { t } = useTranslation("shell");
  const accounts = useShellProps().accounts ?? [];
  const access = useAccess();
  const current = accounts.find((a) => a.current);
  const others = accounts.filter((a) => !a.current);
  if (others.length === 0) {
    if (!access.owner) return null;
    return (
      <>
        <DropdownMenuGroup>
          <DropdownMenuItem render={<Link href="/settings/accounts?add=1" />}>
            <CirclePlusIcon />
            {t("accounts.add")}
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </>
    );
  }
  const card = (a: (typeof accounts)[number]) => (
    <>
      <AccountBadge name={a.name} current={a.current} />
      <span className="min-w-0 leading-tight">
        <span className="block truncate font-bold">{a.name}</span>
      </span>
    </>
  );
  return (
    <>
      <DropdownMenuGroup>
        <DropdownMenuLabel>{t("accounts.current")}</DropdownMenuLabel>
        {current && <div className="flex items-center gap-3 px-2 py-1.5">{card(current)}</div>}
        <DropdownMenuLabel className="mt-1">{t("accounts.switch")}</DropdownMenuLabel>
        {others.map((a) => (
          <DropdownMenuItem key={a.id} onClick={() => switchTo(a.id)}>
            {card(a)}
          </DropdownMenuItem>
        ))}
        {access.owner && (
          <DropdownMenuItem render={<Link href="/settings/accounts?add=1" />}>
            <span className="grid size-12 flex-none place-items-center rounded-lg border bg-card text-primary">
              <CirclePlusIcon className="size-6" />
            </span>
            <span className="text-muted-foreground">{t("accounts.add")}</span>
          </DropdownMenuItem>
        )}
      </DropdownMenuGroup>
    </>
  );
}

function AccountMenu() {
  const { t } = useTranslation();
  const save = useSavePreferences();
  const language = currentLanguage();
  const { auth, account, accounts } = useShellProps();
  const name = account?.name || auth.user?.name || "";
  const registration = registrationIdentity(
    useIdentityTypes(),
    accounts?.find((a) => a.current)?.identities,
    account?.country,
  );
  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <Button
            variant="ghost"
            size="tile"
            aria-label={name}
            title={name}
            className="w-full justify-start text-left"
          />
        }
      >
        <Building2Icon className="size-5 shrink-0" />
        <span className="min-w-0 flex-1">
          <span className="block truncate text-sm font-bold">{name}</span>
          {registration && (
            <span className="block truncate text-xs text-muted-foreground">
              {identityLabel(registration.type)}: {registration.code}
            </span>
          )}
        </span>
        <ChevronDownIcon className="size-4 text-muted-foreground" />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" sideOffset={6} className="w-72">
        <AccountSwitcher />
        <DropdownMenuSeparator />
        <DropdownMenuGroup>
          <DropdownMenuSub>
            <DropdownMenuSubTrigger openOnHover={false}>
              <LanguagesIcon />
              {t("language.title")}
              <span
                data-slot="dropdown-menu-sub-value"
                className="ml-auto flex items-center gap-1.5 text-muted-foreground"
                lang={language}
              >
                <span aria-hidden>{flag(languages[language].country)}</span>
                {languages[language].name}
              </span>
            </DropdownMenuSubTrigger>
            <DropdownMenuSubContent>
              <DropdownMenuRadioGroup
                value={language}
                onValueChange={(choice: Language) => save({ interface_language: choice })}
              >
                {SUPPORTED_LANGUAGES.map((choice) => (
                  <DropdownMenuRadioItem key={choice} value={choice} lang={choice} closeOnClick>
                    <span aria-hidden>{flag(languages[choice].country)}</span>
                    {languages[choice].endonym}
                  </DropdownMenuRadioItem>
                ))}
              </DropdownMenuRadioGroup>
            </DropdownMenuSubContent>
          </DropdownMenuSub>
          <DropdownMenuItem render={<a href={sourceUrl} target="_blank" rel="noreferrer" />}>
            <FileCodeIcon />
            {t("nav.sourceCode")}
          </DropdownMenuItem>
          <DropdownMenuItem onClick={signOut}>
            <LogOutIcon />
            {t("nav.signOut")}
          </DropdownMenuItem>
        </DropdownMenuGroup>
      </DropdownMenuContent>
    </DropdownMenu>
  );
}

export function Masthead({ onSearch, location }: { onSearch: () => void; location: Location }) {
  const format = useFormatForDisplay();
  const { t } = useTranslation();
  const { t: ts } = useTranslation("shell");
  const { todos } = useShellProps();
  const url = useWorkspaceAddress();
  const open = todos?.all;
  const brand = (
    <Link href={DASHBOARD.href} className="group flex shrink-0 items-center">
      <Brand />
    </Link>
  );
  const bell = todos && (
    <Link
      href="/todos"
      aria-current={url.startsWith("/todos") ? "page" : undefined}
      aria-label={open ? `${t("nav.notifications")} (${open})` : t("nav.notifications")}
      className="index-link index-bell group max-desk:w-10 max-desk:justify-center max-desk:px-0"
    >
      <BellIcon className="size-5 shrink-0" />
      <span className="index-label text-sm">{t("nav.notifications")}</span>
      {!!open && (
        <span className="index-counter ml-auto rounded-full bg-vermilion px-1.5 py-0.5 text-xs font-bold text-ink max-desk:absolute max-desk:top-0 max-desk:right-0">
          {open > 99 ? "99+" : open}
        </span>
      )}
    </Link>
  );
  return (
    <>
      <header className="sticky top-0 z-30 flex h-15 shrink-0 items-center gap-1 border-b bg-sidebar px-3 desk:hidden">
        <MobileMenu key={url} location={location} />
        {brand}
        <div className="ml-auto flex items-center">
          <Button variant="ghost" size="icon" aria-label={t("nav.search")} onClick={onSearch}>
            <SearchIcon />
          </Button>
          {bell}
        </div>
      </header>
      <aside className="paper-index">
        <div className="px-1">{brand}</div>
        <div className="flex items-center gap-1">
          <div className="min-w-0 flex-1">
            <Button variant="finder" aria-label={t("nav.search")} onClick={onSearch}>
              <SearchIcon />
              {ts("catalog.search")}
              <Kbd className="ml-auto">{format(Hotkeys.Launcher.defaultHotkey)}</Kbd>
            </Button>
          </div>
          <div className="index-compact-bell">{bell}</div>
        </div>
        <Navigation key={location.child?.key ?? location.section?.key} location={location} />
        <div className="index-tools">
          {bell}
          <div className="flex items-center">
            <Link
              href={SETTINGS_HOME}
              title={t("nav.settings")}
              aria-label={t("nav.settings")}
              className="index-link flex-1"
            >
              <SettingsIcon className="size-5" />
              <span className="index-label text-sm">{t("nav.settings")}</span>
            </Link>
            <ThemeMenu />
          </div>
          <div className="index-account">
            <AccountMenu />
          </div>
        </div>
      </aside>
    </>
  );
}
