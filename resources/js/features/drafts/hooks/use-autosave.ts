import type { Conflict } from "@/types/drafts";
import type { FlashData } from "@/types/flash";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { router } from "@inertiajs/react";

import { randomUUID } from "@/lib/random-uuid";
import { useDebounced } from "@/lib/use-debounced";

type Pending = { json: string; key: string };

export function useAutosave({
  data,
  storeUrl,
  draftId,
  editVersion,
  delay = 1500,
}: {
  data: Record<string, unknown> | null;
  storeUrl: string;
  draftId: number | null;
  editVersion?: string;
  delay?: number;
}) {
  const disabled = data === null;
  const snapshot = useDebounced(data, delay);
  const debounced = useMemo(() => snapshot && JSON.stringify(snapshot), [snapshot]);
  const last = useRef(debounced);
  const id = useRef(draftId);
  const version = useRef(editVersion);
  const running = useRef<Promise<void>>(Promise.resolve());
  const stopped = useRef(false);
  const pending = useRef<Pending | null>(null);
  const [failed, setFailed] = useState(false);
  const [conflict, setConflict] = useState<Conflict>();

  const send = useCallback(
    (attempt: Pending) => {
      return new Promise<void>((resolve) => {
        pending.current = attempt;
        const payload = {
          ...JSON.parse(attempt.json),
          autosave: true,
          autosave_key: attempt.key,
          edit_version: version.current,
        };
        const options = {
          preserveState: true,
          preserveScroll: true,
          preserveUrl: true,
          showProgress: false,
          async: true,
          only: ["autosave"],
          onFlash: (flash: FlashData) => {
            if (flash.error) {
              pending.current = null;
              if (flash.error.code === "STALE_EDIT") {
                stopped.current = true;
                setConflict({
                  message: flash.error.message,
                  latest: id.current ? `${storeUrl}/${id.current}/edit` : `/drafts${storeUrl}`,
                });
              }
            }
            if (flash.draftId === undefined) return;
            id.current = flash.draftId;
            version.current = attempt.key;
            last.current = attempt.json;
            pending.current = null;
          },
          onError: () => {
            pending.current = null;
          },
          onNetworkError: () => false,
          onFinish: () => {
            setFailed(pending.current !== null);
            resolve();
          },
        };
        if (id.current) router.put(`${storeUrl}/${id.current}`, payload, options);
        else router.post(storeUrl, payload, options);
      });
    },
    [storeUrl],
  );

  useEffect(() => {
    if (disabled || debounced === null || stopped.current || failed) return;
    running.current = running.current.then(async () => {
      if (stopped.current || pending.current || debounced === last.current) return;
      await send({ json: debounced, key: randomUUID() });
    });
  }, [disabled, debounced, failed, send]);

  return {
    conflict,
    retry: failed
      ? () => {
          const attempt = pending.current;
          if (!attempt) return;
          setFailed(false);
          running.current = running.current.then(() => send(attempt));
        }
      : undefined,
    finish: async () => {
      stopped.current = true;
      await running.current;
      if (pending.current || conflict) {
        stopped.current = Boolean(conflict);
        return;
      }
      return { id: id.current, version: version.current };
    },
    resume: () => {
      stopped.current = false;
    },
  };
}
