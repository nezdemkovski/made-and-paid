import { useWorkspacePage } from "@/lib/workspace";
import { useState } from "react";

import { SECTION_NAV } from "@/features/navigation/lib/navigation";

const collections = new Set([
  ...SECTION_NAV.flatMap((section) =>
    [section, ...(section.children ?? [])].map((item) => item.href.split("?")[0]!),
  ),
  "/search",
  "/deals",
  "/drafts/invoices",
  "/drafts/estimates",
  "/trashed-invoices",
  "/trashed-estimates",
  "/trashed-expenses",
]);

function collection(url: string) {
  const [path = "", query] = url.split("?");
  return collections.has(path) &&
    !path.endsWith("/create") &&
    new URLSearchParams(query).get("edit") !== "1"
    ? url
    : undefined;
}

export function useListOrigin() {
  const {
    url,
    props: { account },
  } = useWorkspacePage();
  const accountId = account?.id;
  const [last, setLast] = useState({ accountId, url, list: collection(url) });
  if (last.url !== url || last.accountId !== accountId) {
    const next = collection(url);
    const detail =
      /^\/(?:invoices|estimates|expenses|contacts|deals|inventory-items|generators|expense-generators)\/(?:\d+|create)/.test(
        url,
      ) ||
      url.startsWith("/reports/") ||
      url.startsWith("/bank/");
    const keep = accountId !== undefined && accountId === last.accountId && detail;
    setLast({ accountId, url, list: next ?? (keep ? last.list : undefined) });
  }
  return last.list === url ? undefined : last.list;
}
