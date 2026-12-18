import { VisitMethod } from "@/types/shared";
import { useEffect, useState } from "react";
import { http } from "@inertiajs/react";

import { useDebounced } from "@/lib/use-debounced";
import type { QuickResults } from "@/types/search";

const MIN_LENGTH = 2;

export const hasQuickResults = (r: QuickResults | null) =>
  !!r && (r.invoices.length || r.estimates.length || r.expenses.length || r.contacts.length) > 0;

export function useQuickSearch(query: string, enabled = true) {
  const q = useDebounced(query.trim(), 200);
  const active = enabled && q.length >= MIN_LENGTH;
  const [found, setFound] = useState<{ q: string; results: QuickResults } | null>(null);

  useEffect(() => {
    if (!active) return;
    const controller = new AbortController();
    http
      .getClient()
      .request({
        method: VisitMethod.Get,
        url: "/search",
        params: { q },
        headers: { Accept: "application/json" },
        signal: controller.signal,
      })
      .then((r) => setFound({ q, results: JSON.parse(r.data) as QuickResults }))
      .catch(() => {});
    return () => controller.abort();
  }, [active, q]);

  return found?.q === q ? found.results : null;
}
