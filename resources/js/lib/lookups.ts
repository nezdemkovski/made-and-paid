import { useEffect, useState } from "react";
import type { UseFormSubmitOptions } from "@inertiajs/core";
import { router, useForm } from "@inertiajs/react";

import { t as translate } from "@/i18n";
import { useDebounced } from "@/lib/use-debounced";
import type { Lookup, Problem } from "@/types/shared";

type ReloadData = NonNullable<Parameters<typeof router.reload>[0]>["data"];

export const lookupError = <T>(value: Lookup<T> | null | undefined): Problem | null =>
  value && typeof value === "object" && "error" in value ? value.error : null;

export const lookupValue = <T>(value: Lookup<T> | null | undefined): T | null =>
  value == null || lookupError(value) ? null : (value as T);

export const problemMessage = (p: Problem) =>
  translate(`errors.${p.code}` as "errors.generic", { defaultValue: p.message });

const lookupReload = {
  queryStringArrayFormat: "indices",
  async: true,
  replace: true,
  preserveUrl: true,
} as const;

export const reloadLookup = (
  only: string | string[],
  data: ReloadData,
  onLoaded?: (props: Record<string, unknown>) => void,
) =>
  router.reload({
    ...lookupReload,
    only: Array.isArray(only) ? only : [only],
    data,
    onSuccess: (page) => onLoaded?.(page.props as Record<string, unknown>),
  });

export function useReload(url?: string) {
  const form = useForm({});
  const reload = (
    only: string | string[],
    data?: ReloadData,
    options: UseFormSubmitOptions = {},
  ) => {
    form.transform(() => data ?? {});
    form.get(url ?? window.location.href, {
      ...lookupReload,
      preserveState: true,
      preserveScroll: true,
      only: Array.isArray(only) ? only : [only],
      ...options,
    });
  };
  return { reloading: form.processing, reload };
}

export function useLookup(only: string, data: ReloadData | null, delay = 300) {
  const query = useDebounced(data === null ? "" : JSON.stringify(data), delay);
  useEffect(() => {
    if (query) reloadLookup(only, JSON.parse(query) as ReloadData);
  }, [only, query]);
}

export function useLookupResult<T>(only: string, data: ReloadData | null, delay: number) {
  const key = data === null ? null : JSON.stringify(data);
  const query = useDebounced(key, delay);
  const [result, setResult] = useState<{ query: string; value: T }>();
  useEffect(() => {
    if (query === null) return;
    let active = true;
    reloadLookup(only, JSON.parse(query) as ReloadData, (props) => {
      if (active) setResult({ query, value: props[only] as T });
    });
    return () => {
      active = false;
    };
  }, [only, query]);
  return result?.query === key ? result.value : undefined;
}

export const useCandidates = <T>(term: string | null, delay: number) =>
  useLookupResult<T>("candidates", term === null ? null : { q: term }, delay);
