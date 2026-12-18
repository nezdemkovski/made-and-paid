import { ChevronLeftIcon, ChevronRightIcon } from "@/components/icons";
import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";

import { cn } from "cn";
import type { ReactNode } from "react";
import type { PageLink } from "@/types/shared";

const item =
  "inline-flex min-h-9 min-w-9 items-center justify-center gap-1 rounded-lg px-2 text-sm font-semibold text-foreground hover:bg-wash";

function Direction({
  href,
  rel,
  replace,
  only,
  children,
}: {
  href?: string | null;
  replace?: boolean;
  only?: string[];
  rel: "prev" | "next";
  children: ReactNode;
}) {
  return href ? (
    <Link only={only} replace={replace} href={href} rel={rel} className={item}>
      {children}
    </Link>
  ) : (
    <span
      role="link"
      aria-disabled="true"
      className={cn(item, "cursor-default text-muted-foreground opacity-60 hover:bg-transparent")}
    >
      {children}
    </span>
  );
}

export function Pagination({
  links,
  neutral,
  replace,
  only,
}: {
  links: PageLink[];
  neutral?: boolean;
  replace?: boolean;
  only?: string[];
}) {
  const { t } = useTranslation();
  const previous = links.at(0);
  const next = links.at(-1);
  const pages = links.slice(1, -1);
  if (pages.length <= 1) return null;
  return (
    <nav
      aria-label={t("pager.label")}
      className="flex flex-wrap items-center justify-center gap-1 px-2 py-4 tabular-nums"
    >
      <Direction only={only} replace={replace} href={previous?.url} rel="prev">
        <ChevronLeftIcon className="size-4" /> {t(neutral ? "pager.previous" : "pager.newer")}
      </Direction>
      {pages.map((link, i) =>
        link.url === null ? (
          <span key={`gap-${i}`} className={cn(item, "hidden md:inline-flex")}>
            …
          </span>
        ) : link.active ? (
          <em
            key={link.label}
            aria-current="page"
            className={cn(
              item,
              "border border-ink bg-secondary font-bold text-ink not-italic shadow-key hover:bg-secondary",
            )}
          >
            {link.label}
          </em>
        ) : (
          <Link
            key={link.label}
            only={only}
            replace={replace}
            href={link.url}
            aria-label={t("pager.page", { page: link.page })}
            className={cn(item, "hidden md:inline-flex")}
          >
            {link.label}
          </Link>
        ),
      )}
      <Direction only={only} replace={replace} href={next?.url} rel="next">
        {t(neutral ? "pager.next" : "pager.older")} <ChevronRightIcon className="size-4" />
      </Direction>
    </nav>
  );
}
