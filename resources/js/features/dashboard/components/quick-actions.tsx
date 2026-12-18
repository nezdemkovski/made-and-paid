import { LinkIcon } from "@/components/icons";
import type { WidgetProps } from "@/features/dashboard/lib/widget";
import { Link } from "@inertiajs/react";
import { ArrowUpRightIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";
import { cn } from "cn";
import type { DashboardLink } from "@/types/dashboard";
import { defaultLinks, useLinkCatalog } from "../lib/use-link-catalog";

export function QuickActions({ links = defaultLinks }: { links?: DashboardLink[] }) {
  const { t } = useTranslation("dashboard");
  const { describe } = useLinkCatalog();
  const actions = links.map((link) => ({ ...link, ...describe(link) })).filter((a) => a.allowed);
  if (!actions.length) return null;
  return (
    <div className="@container flex h-full items-center">
      <nav
        aria-label={t("panels.quick_links")}
        className={cn(
          "grid w-full gap-2 p-1 @3xl:flex @3xl:gap-3",
          actions.length > 4
            ? "grid-flow-col grid-rows-2 auto-cols-auto snap-x overflow-x-auto"
            : actions.length === 1
              ? "grid-cols-1"
              : "grid-cols-2",
        )}
      >
        {actions.map(({ href, title, icon, external }, index) => {
          const style = cn(
            "group flex h-14 @3xl:h-12 min-w-0 max-w-80 snap-start items-center gap-2 rounded-xl border border-input bg-card p-2 shadow-lip text-body leading-tight font-semibold text-foreground transition hover:border-foreground motion-safe:hover:-translate-y-0.5 @5xl:px-3 @5xl:text-base",
            actions.length > 4 ? "w-40 @3xl:w-1/5 @3xl:shrink-0" : "flex-1",
          );
          const content = (
            <>
              {icon}
              <span className="line-clamp-2 min-w-0 wrap-anywhere @3xl:line-clamp-1">{title}</span>
              <ArrowUpRightIcon className="ml-auto hidden size-4 shrink-0 text-muted-foreground @lg:block" />
            </>
          );
          return external ? (
            <a
              key={index}
              href={href}
              target="_blank"
              rel="noopener noreferrer"
              title={href}
              className={style}
            >
              {content}
            </a>
          ) : (
            <Link key={index} href={href} title={title} className={style}>
              {content}
            </Link>
          );
        })}
      </nav>
    </div>
  );
}

export function QuickLinksWidget({ widget }: WidgetProps) {
  return <QuickActions links={widget.links} />;
}
QuickLinksWidget.icon = LinkIcon;
QuickLinksWidget.field = () => undefined;
QuickLinksWidget.artwork = () => (
  <>
    {["fill-gold", "fill-mint", "fill-lilac", "fill-peach"].map((fill, i) => (
      <g key={fill} transform={`translate(${32 + (i % 2) * 56} ${24 + Math.floor(i / 2) * 28})`}>
        <rect width="48" height="22" rx="6" className={fill} />
        <path d="M7 11h15m9 4 9-9m-8 0h8v8" />
      </g>
    ))}
  </>
);

QuickLinksWidget.frameless = true;
