import { ListKind, SelectionState } from "@/types/lists";
import { useCallback, useEffect, useState } from "react";

import { lookupValue, reloadLookup } from "@/lib/lookups";
import { useDebounced } from "@/lib/use-debounced";
import type { Lookup } from "@/types/shared";
import { router, useForm } from "@inertiajs/react";

import { BulkActionKey, reportBulk } from "@/features/bulk/lib/bulk-actions";
import type { PayOptions, TagOptions } from "@/features/bulk/lib/bulk-actions";

const BULK = {
  [ListKind.Invoices]: "/bulk-invoices",
  [ListKind.Expenses]: "/bulk-expenses",
} as const;

export function useBulkSelection(kind: keyof typeof BULK, ids: number[]) {
  const [selected, setSelected] = useState(() => new Set<number>());
  if (selected.size > 0) {
    const visible = selected.intersection(new Set(ids));
    if (visible.size !== selected.size) setSelected(visible);
  }
  const amount = useSelectionAmount(selected);
  const request = useForm({});
  const toggle = useCallback((id: number, checked: boolean) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (checked) next.add(id);
      else next.delete(id);
      return next;
    });
  }, []);
  const clear = () => setSelected(new Set());
  const run = (action: BulkActionKey, opts?: PayOptions | TagOptions) => {
    if (action === BulkActionKey.Print) {
      if (kind === ListKind.Invoices) {
        request.transform(() => ({ ids: [...selected] }));
        request.post("/invoice-bundles");
      }
      return;
    }
    if (action === BulkActionKey.Export) {
      router.visit(`/exports/create?kind=${kind}&ids=${[...selected].join(",")}`);
      return;
    }
    request.transform(() => ({ action, ids: [...selected], ...opts }));
    request.post(BULK[kind], {
      preserveScroll: true,
      onSuccess: (page) => {
        clear();
        reportBulk(page.flash.bulkResult);
      },
    });
  };
  return {
    selected,
    amount,
    selection:
      selected.size === 0
        ? SelectionState.None
        : selected.size === ids.length
          ? SelectionState.All
          : SelectionState.Some,
    pending: request.processing,
    toggle,
    clear,
    selectAll: () => setSelected(new Set(ids)),
    run,
  };
}

function useSelectionAmount(selected: Set<number>) {
  const ids = useDebounced(selected, 150);
  const [sum, setSum] = useState<{ ids: Set<number>; amount: string }>();
  useEffect(() => {
    if (!ids.size) return;
    let active = true;
    reloadLookup("selection", { selected: [...ids] }, ({ selection }) => {
      const result = lookupValue(selection as Lookup<{ total: number; amount: string }>);
      if (active && result?.total === ids.size) setSum({ ids, amount: result.amount });
    });
    return () => {
      active = false;
    };
  }, [ids]);
  return sum?.ids === selected ? sum.amount : undefined;
}
