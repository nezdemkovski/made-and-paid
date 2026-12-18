import { GlobeIcon, LinkIcon } from "@/components/icons";
import { SectionStamp } from "@/components/layout/section-art";
import { useTranslation } from "react-i18next";
import { useAccess } from "@/features/navigation/lib/shell-props";
import { JUMP_TO, QUICK_ADD } from "@/features/navigation/lib/navigation";
import type { DashboardLink } from "@/types/dashboard";

const originals = [
  { href: "/expenses/create", label: "quickExpense", stamp: "expenses" },
  { href: "/estimates/create", label: "quickEstimate", stamp: "estimates" },
  { href: "/inbox", label: "quickInbox", stamp: "inbox" },
  { href: "/contacts/create", label: "quickSubject", stamp: "subjects" },
] as const;

export const defaultLinks: DashboardLink[] = originals.map(({ href }) => ({ href }));

const targets = [...QUICK_ADD, ...JUMP_TO].filter(
  (item, i, all) =>
    item.href !== "/dashboard" && all.findIndex((other) => other.href === item.href) === i,
);

function targetOf(link: DashboardLink) {
  const path = link.href.split(/[?#]/)[0];
  return targets.find((o) => o.href === link.href) ?? targets.find((o) => o.href === path);
}

export function useLinkCatalog() {
  const { t } = useTranslation("dashboard");
  const { t: nav } = useTranslation("shell");
  const access = useAccess();
  const allowed = (target: ReturnType<typeof targetOf>) =>
    !target || ("group" in target ? access.creates(target) : access.opens(target));
  const hasVisibleLinks = (links = defaultLinks) => links.some((link) => allowed(targetOf(link)));
  function describe(link: DashboardLink) {
    const original = originals.find((o) => o.href === link.href);
    const target = targetOf(link);
    const external = !link.href.startsWith("/");
    const Icon = target?.icon ?? (external ? GlobeIcon : LinkIcon);
    return {
      allowed: allowed(target),
      title:
        link.label ||
        (original ? t(original.label) : target ? nav(`items.${target.key}`) : link.href),
      icon: original ? (
        <SectionStamp name={original.stamp} />
      ) : (
        <Icon className="size-5 shrink-0" />
      ),
      external,
    };
  }
  return { describe, targets, hasVisibleLinks };
}
