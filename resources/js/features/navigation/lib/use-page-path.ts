import { useWorkspacePage } from "@/lib/workspace";
import { useTranslation } from "react-i18next";

import type { Location } from "@/features/navigation/lib/use-current-section";
import { useListOrigin } from "@/features/navigation/lib/list-origin";

type RecordLabel = { number?: string; name?: string; id: number };
type PageRecords = {
  invoice?: RecordLabel;
  estimate?: RecordLabel;
  expense?: RecordLabel;
  deal?: RecordLabel;
  item?: RecordLabel;
  generator?: RecordLabel;
  contact?: RecordLabel;
  movement?: { bank_account_name: string; bank_account_id: number };
};

export function usePagePath({ section, child }: Location, title?: string, parentHref?: string) {
  const { t } = useTranslation("shell");
  const { url, component, props } = useWorkspacePage<PageRecords>();
  const path = url.split("?")[0]!;
  const origin = useListOrigin();
  const source = origin?.split("?")[0];
  const record =
    props.invoice ??
    props.estimate ??
    props.expense ??
    props.deal ??
    props.item ??
    props.generator ??
    props.contact;
  const detail =
    /^\/(invoices|estimates|expenses|deals|contacts|inventory-items|generators|expense-generators)\/\d+$/.test(
      path,
    );
  const edit = path.endsWith("/edit");
  const parents: { href: string; label: string }[] = [];
  const dashboard = section?.key === "dashboard" && !title;
  const activeDeals = section?.key === "deals" && !child && !title && !detail;
  const label = section && t(`items.${section.key}`);
  const heading =
    title ??
    (detail
      ? t("location.detail")
      : activeDeals
        ? t("location.active")
        : child
          ? t(`items.${child.key}`)
          : label);
  const searching = source === "/search" && (detail || edit);
  if (searching && origin) {
    const q = new URLSearchParams(origin.split("?")[1]).get("q");
    parents.push({
      href: origin,
      label: q ? `${t("location.search")} · ${q}` : t("location.search"),
    });
  }
  function link(href: string, text: string) {
    const parent = href.split("?")[0];
    const sameList =
      source === parent &&
      (href !== section?.href || child?.href.split("?")[0] !== parent) &&
      origin;
    parents.push({ href: sameList || href, label: text });
  }
  if (
    section &&
    label &&
    !searching &&
    (path !== section.href || activeDeals || (title && title !== label) || child)
  ) {
    link(!child && parentHref ? parentHref : section.href, label);
  }
  if (
    child &&
    !searching &&
    (path !== child.href.split(/[?#]/)[0] || parentHref) &&
    (detail || edit || title || component.endsWith("/Create"))
  ) {
    link(parentHref ?? child.href, t(`items.${child.key}`));
  }
  if (
    record &&
    (edit || (component.startsWith("InventoryMoves/") && component !== "InventoryMoves/Index"))
  ) {
    const href = component.startsWith("InventoryMoves/")
      ? `/inventory-items/${record.id}`
      : path.slice(0, -5);
    parents.push({ href, label: record.number || record.name || t("location.detail") });
  }
  if (props.movement && component === "Bank/Movements/Show") {
    parents.push({
      href: `/bank/accounts/${props.movement.bank_account_id}`,
      label: props.movement.bank_account_name,
    });
  }
  return {
    parents,
    heading,
    detail,
    dashboard,
    documentTitle: detail ? record?.number || record?.name || label : heading,
  };
}
