import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";
import { FileSignatureIcon, FileTextIcon, ReceiptIcon, UserIcon } from "@/components/icons";

import { CommandGroup, CommandItem, CommandShortcut } from "@/components/ui/command";
import { TagChips } from "@/features/tags/components/tag-chip";
import { useQuickSearch } from "@/features/search/lib/use-quick-search";
import { money } from "@/lib/format";
import type { TagRef } from "@/types/tags";

type Hit = {
  key: string;
  href: string;
  icon: ReactNode;
  label: string;
  amount?: string;
  tags?: TagRef[];
};

export function QuickSearchGroups({
  query,
  enabled,
  onSelect,
}: {
  query: string;
  enabled: boolean;
  onSelect: (href: string) => void;
}) {
  const { t } = useTranslation("search");
  const results = useQuickSearch(query, enabled);
  if (!results) return null;
  const q = query.trim();
  const groups: { heading: string; hits: Hit[] }[] = [
    {
      heading: t("quick.invoices"),
      hits: results.invoices.map((i) => ({
        key: `invoice-${i.id}`,
        href: `/invoices/${i.id}`,
        icon: <FileTextIcon />,
        label: `${i.number ?? ""} · ${i.client_name}`,
        amount: money(i.total, i.currency),
        tags: i.tags,
      })),
    },
    {
      heading: t("quick.estimates"),
      hits: results.estimates.map((e) => ({
        key: `estimate-${e.id}`,
        href: `/estimates/${e.id}`,
        icon: <FileSignatureIcon />,
        label: `${e.number ?? ""} · ${e.client_name}`,
        amount: money(e.total, e.currency),
        tags: e.tags,
      })),
    },
    {
      heading: t("quick.expenses"),
      hits: results.expenses.map((e) => ({
        key: `expense-${e.id}`,
        href: `/expenses/${e.id}`,
        icon: <ReceiptIcon />,
        label: `${e.number ?? ""} · ${e.supplier_name || e.description || ""}`,
        amount: money(e.total, e.currency),
        tags: e.tags,
      })),
    },
    {
      heading: t("quick.contacts"),
      hits: results.contacts.map((c) => ({
        key: `contact-${c.id}`,
        href: `/contacts/${c.id}`,
        icon: <UserIcon />,
        label: c.name,
      })),
    },
  ];
  return groups
    .filter((g) => g.hits.length > 0)
    .map((g) => (
      <CommandGroup key={g.heading} heading={g.heading}>
        {g.hits.map((h) => (
          <CommandItem
            key={h.key}
            value={h.key}
            keywords={[q, h.label]}
            onSelect={() => onSelect(h.href)}
          >
            {h.icon}
            <span className="min-w-0 flex-1 truncate">{h.label}</span>
            {h.tags && h.tags.length > 0 && <TagChips tags={h.tags} className="shrink-0" />}
            {h.amount && (
              <CommandShortcut>
                <span className="tracking-normal">{h.amount}</span>
              </CommandShortcut>
            )}
          </CommandItem>
        ))}
      </CommandGroup>
    ));
}
