import { Hotkeys } from "@/features/navigation/lib/hotkeys";
import { normalized } from "@/lib/normalized";
import { useLayoutEffect, useRef, useState, type RefObject } from "react";
import { Link } from "@inertiajs/react";
import { SearchIcon, XIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";
import { Button } from "@/components/ui/button";
import { DialogClose } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { Kbd } from "@/components/ui/kbd";
import { useShellProps } from "@/features/navigation/lib/shell-props";
import { useSettingsGroups } from "@/features/settings/lib/settings-pages";
import { SETTINGS_HOME } from "@/features/settings/lib/settings-layout";
import { AppearanceTab, SettingsGroup } from "@/types/settings";
import { TaxTab } from "@/types/taxes";
import { SettingsArt } from "./settings-art";

function destination(url: string) {
  const { pathname, searchParams } = new URL(url, window.location.origin);
  if (pathname === SETTINGS_HOME) return "/settings/user";
  if (pathname.startsWith("/settings/email-templates/")) return "/settings/emails";
  if (pathname.startsWith("/settings/members/")) return "/settings/members";
  if (pathname.startsWith("/settings/webhooks/")) return "/settings/webhooks";
  if (pathname === "/settings/appearance" || pathname === "/settings/taxes") {
    const tab = searchParams.get("tab");
    if (tab === AppearanceTab.Options || tab === TaxTab.Deductions) return pathname + "?tab=" + tab;
  }
  return pathname;
}

export function SettingsDirectory({
  url,
  search,
  navigate,
  disabled,
}: {
  url: string;
  search: RefObject<HTMLInputElement | null>;
  navigate: (href: string) => void;
  disabled: boolean;
}) {
  const { t } = useTranslation("settings");
  const { t: common } = useTranslation();
  const { account, auth } = useShellProps();
  const [query, setQuery] = useState("");
  const directory = useSettingsGroups();
  const list = useRef<HTMLDivElement>(null);
  const term = normalized(query);
  const terms = term.split(/\s+/);
  const active = destination(url);
  const sections = [true, false]
    .map((profile) => ({
      profile,
      name: profile ? auth.user?.name || auth.user?.email : account?.name,
      title: t(profile ? "profileTitle" : "title"),
      groups: directory
        .filter((group) => group.profile === profile)
        .map((group) => ({
          ...group,
          entries: group.entries.filter(({ searchText }) =>
            terms.every((word) => searchText.includes(word)),
          ),
        }))
        .filter((group) => group.entries.length),
    }))
    .filter((section) => section.groups.length);
  const clear = () => {
    setQuery("");
    search.current?.focus();
  };
  useLayoutEffect(() => {
    if (term) list.current?.scrollTo(0, 0);
    else list.current?.querySelector('[aria-current="page"]')?.scrollIntoView({ block: "nearest" });
  }, [term, active]);
  return (
    <div
      className="settings-directory"
      inert={disabled}
      onKeyDown={(event) => {
        if (event.key === "Escape" && query) {
          event.preventDefault();
          event.stopPropagation();
          clear();
          return;
        }
        if (event.key !== "ArrowDown" && event.key !== "ArrowUp") return;
        event.preventDefault();
        const links = Array.from(list.current?.querySelectorAll("a") ?? []);
        const index = links.indexOf(document.activeElement as HTMLAnchorElement);
        if (index === 0 && event.key === "ArrowUp") search.current?.focus();
        else links[index + (event.key === "ArrowUp" ? -1 : 1)]?.focus();
      }}
    >
      <div className="flex items-center justify-between gap-2 px-2">
        <h2 className="font-heading text-2xl font-extrabold tracking-tight">
          {common("nav.settings")}
        </h2>
        <div className="lg:hidden">
          <DialogClose
            render={
              <Button variant="outline" size="icon-round" aria-label={common("actions.close")} />
            }
          >
            <XIcon />
          </DialogClose>
        </div>
      </div>
      <form
        role="search"
        className="relative mx-1"
        onSubmit={(event) => {
          event.preventDefault();
          const links = Array.from(list.current?.querySelectorAll("a") ?? []);
          const best =
            links.find((link) => normalized(link.textContent).startsWith(term)) ??
            links.find((link) => normalized(link.textContent).includes(term));
          (best ?? links[0])?.click();
        }}
      >
        <SearchIcon className="pointer-events-none absolute top-1/2 left-3 z-10 size-4 -translate-y-1/2" />
        <Input
          ref={search}
          type="search"
          aria-label={t("findSetting")}
          placeholder={t("findSetting")}
          value={query}
          autoComplete="off"
          size="directory"
          onChange={(event) => setQuery(event.target.value)}
        />
        <div className="absolute top-1/2 right-1.5 -translate-y-1/2">
          {query ? (
            <Button
              size="icon-sm"
              variant="ghost"
              type="button"
              aria-label={t("clearSearch")}
              onClick={clear}
            >
              <XIcon />
            </Button>
          ) : (
            <span className="mr-1 hidden lg:inline-flex">
              <Kbd>{Hotkeys.Search.defaultHotkey}</Kbd>
            </span>
          )}
        </div>
      </form>
      <div ref={list} className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-1 pb-5">
        {sections.map(({ profile, name, title, groups }) => (
          <nav key={title} aria-label={title} className="settings-scope">
            <div className="settings-scope-heading">
              <SettingsArt group={profile ? SettingsGroup.Personal : SettingsGroup.Business} />
              <div className="min-w-0">
                <div className="text-xs font-medium text-muted-foreground">{title}</div>
                <div className="truncate text-sm font-bold" title={name}>
                  {name}
                </div>
              </div>
            </div>
            {groups.map((group) => (
              <div key={group.group} className="settings-cluster">
                {group.entries.map((entry) => (
                  <Link
                    key={entry.key}
                    href={entry.href}
                    title={
                      entry.key === "notifications"
                        ? t("notificationCompany", { company: account?.name })
                        : entry.description
                    }
                    aria-current={active === destination(entry.href) ? "page" : undefined}
                    className="settings-link"
                    onClick={(event) => {
                      if (
                        event.metaKey ||
                        event.ctrlKey ||
                        event.shiftKey ||
                        event.altKey ||
                        event.button !== 0
                      )
                        return;
                      event.preventDefault();
                      setQuery("");
                      navigate(entry.href);
                    }}
                  >
                    <entry.icon className="size-4.5 shrink-0" />
                    {entry.label}
                  </Link>
                ))}
              </div>
            ))}
          </nav>
        ))}
        {!sections.length && (
          <div role="status" className="px-2 py-6 text-center">
            <p className="mb-3 text-sm font-semibold">{t("noMatch")}</p>
            <Button variant="outline" onClick={clear}>
              {t("clearSearch")}
            </Button>
          </div>
        )}
      </div>
    </div>
  );
}
