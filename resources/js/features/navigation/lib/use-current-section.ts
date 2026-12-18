import { useWorkspaceAddress, useWorkspacePage } from "@/lib/workspace";

import { isActive } from "@/lib/active-link";
import { SECTION_NAV } from "@/features/navigation/lib/navigation";
import type { NavTarget } from "@/features/navigation/lib/navigation";
import type { DealStatus } from "@/types/deals";
import { InventoryItemKind } from "@/types/inventory";

export const InventoryView = {
  Stocktake: "stocktake",
  Export: "export",
} as const;
export type InventoryView = (typeof InventoryView)[keyof typeof InventoryView];

export function useInventoryView() {
  const [url = "", hash] = useWorkspaceAddress().split("#");
  const view = new URLSearchParams(url.split("?")[1]).get("view") ?? hash;
  return view === InventoryView.Stocktake || view === InventoryView.Export ? view : undefined;
}

type RecordProps = {
  generator?: { recurring: boolean };
  values?: { recurring?: boolean };
  deal?: { status: DealStatus };
  item?: { kind: InventoryItemKind };
};

export type Location = { section?: NavTarget; child?: NavTarget };

export function useCurrentSection(): Location {
  const { url, props } = useWorkspacePage<RecordProps>();
  const view = useInventoryView();
  const address = url.split("#")[0]!;
  const path = address.split("?")[0]!;
  function matches(item: NavTarget) {
    if (
      path === "/inventory-items/create" &&
      new URLSearchParams(url.split("?")[1]).get("kind") === InventoryItemKind.PriceList
    )
      return item.key === "priceList";
    if (item.key === "allSubjects")
      return path === "/contacts" || /^\/contacts\/(\d+|create)/.test(path);
    if (item.key === "priceList" && props.item?.kind === InventoryItemKind.PriceList) return true;
    if (path === "/inventory-imports/create")
      return item.href === (view ? `${path}?view=${view}` : path);
    if (path.startsWith("/generators/")) {
      return (
        item.href ===
        `/generators?recurring=${props.generator?.recurring ?? props.values?.recurring ?? false}`
      );
    }
    if (path.startsWith("/deals/") && props.deal)
      return item.href === `/deals?status=${props.deal.status}`;
    if (path.startsWith("/inventory-batches/")) return item.key === "movements";
    if (path.startsWith("/bank/movements/")) return item.key === "ledgerAccounts";
    return isActive(address, item.href);
  }

  for (const section of SECTION_NAV) {
    const child = section.children?.find(matches);
    if (
      child ||
      isActive(address, section.href) ||
      section.paths?.some((prefix) => isActive(address, prefix))
    ) {
      return { section, child };
    }
  }
  return {};
}
