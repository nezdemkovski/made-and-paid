import { router } from "@inertiajs/react";
import { useCallback } from "react";

import { useWorkspacePage } from "@/lib/workspace";
import { SortOrder } from "@/types/lists";

export function useListSearch() {
  const { url } = useWorkspacePage();
  const params = new URLSearchParams(url.split("?")[1]);
  const filtered = Array.from(params.keys()).some(
    (key) => !["sort", "order", "focus"].includes(key),
  );
  return { filtered, hasQuery: params.has("q") };
}

const kept = ([k, v]: [string, unknown]) =>
  v !== undefined &&
  v !== null &&
  v !== "" &&
  !(Array.isArray(v) && v.length === 0) &&
  !(k.endsWith("_id") && v === 0);

export function listUrl(path: string, filters: Record<string, unknown>) {
  const params = new URLSearchParams();
  for (const [k, v] of Object.entries(filters).filter(kept)) {
    if (Array.isArray(v)) v.forEach((item) => params.append(`${k}[]`, String(item)));
    else params.append(k, String(v));
  }
  const query = params.toString();
  return query ? `${path}?${query}` : path;
}

export function useListFilters<F extends { q?: string; sort?: string; order?: SortOrder }>(
  path: string,
  filters: F,
  only?: string[],
  sortOnly = only,
) {
  const visit = useCallback(
    (patch: Partial<F> | { sort: F["sort"]; order?: SortOrder }, props = only) =>
      router.get(path, Object.fromEntries(Object.entries({ ...filters, ...patch }).filter(kept)), {
        preserveState: true,
        preserveScroll: true,
        replace: true,
        only: props,
      }),
    [path, filters, only],
  );
  const sortBy = (sort: F["sort"], order: SortOrder) =>
    visit({ sort, order: order === SortOrder.Asc ? SortOrder.Asc : undefined }, sortOnly);
  return { visit, sortBy };
}
