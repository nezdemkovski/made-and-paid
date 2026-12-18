import { useEffect, useMemo, useState } from "react";
import { router } from "@inertiajs/react";
import type { RequestPayload } from "@inertiajs/core";

import { lookupError, lookupValue } from "@/lib/lookups";
import { useInBackground, useWorkspacePage } from "@/lib/workspace";
import type { Lookup } from "@/types/shared";
import { DocumentType } from "@/types/invoices";

const EXCLUDED_PREVIEW_FIELDS = new Set([
  "attachment_ids",
  "tags",
  "name",
  "description",
  "footer_note",
  "private_note",
  "custom_payment_method",
  "bank_account_number",
  "iban",
  "swift_bic",
]);

export function previewQuery(input: Record<string, unknown>) {
  const query: Record<string, unknown> = {};
  for (const [key, value] of Object.entries(input)) {
    if (EXCLUDED_PREVIEW_FIELDS.has(key)) continue;
    if (key === "note" && input.document_type !== DocumentType.Correction) continue;
    query[key] = value;
  }
  return query as RequestPayload;
}

export function usePreview<T>(data: RequestPayload, preview: Lookup<T> | undefined) {
  const { url } = useWorkspacePage();
  const path = url.split("?")[0];
  const paused = useInBackground();
  const body = useMemo(() => JSON.stringify(data), [data]);
  const [calculated, setCalculated] = useState<string | null>(null);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    if (paused) return;
    let cancel: VoidFunction | undefined;
    const fail = () => {
      setFailed(true);
      return false;
    };
    const timer = setTimeout(() => {
      router.post(path, JSON.parse(body), {
        only: ["preview"],
        async: true,
        replace: true,
        preserveUrl: true,
        preserveScroll: true,
        preserveState: true,
        showProgress: false,
        onCancelToken: (token) => {
          cancel = token.cancel;
        },
        onSuccess: () => {
          setCalculated(body);
          setFailed(false);
        },
        onError: () => {
          fail();
        },
        onHttpException: (response) => {
          if (response.status === 409) {
            setFailed(true);
            return;
          }
          return fail();
        },
        onNetworkError: fail,
      });
    }, 300);
    return () => {
      clearTimeout(timer);
      cancel?.();
    };
  }, [body, attempt, path, paused]);
  const result = failed ? null : lookupValue(preview);
  return {
    result,
    current: result !== null && calculated === body,
    retry: failed || lookupError(preview) ? () => setAttempt((n) => n + 1) : undefined,
  };
}
