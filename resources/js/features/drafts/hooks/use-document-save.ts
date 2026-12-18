import { useMemo } from "react";
import type { InertiaFormProps } from "@inertiajs/react";

import { useAutosave } from "@/features/drafts/hooks/use-autosave";

type SubmitOptions = Parameters<InertiaFormProps<Record<string, unknown>>["post"]>[1];

interface SavableForm<V> {
  data: V;
  transform: (callback: (data: V) => object) => void;
  post: (url: string, options?: SubmitOptions) => void;
  put: (url: string, options?: SubmitOptions) => void;
}

export function useDocumentSave<V>({
  form,
  toInput,
  autosave: enabled,
  storeUrl,
  id = null,
  editVersion,
}: {
  form: SavableForm<V>;
  toInput: (values: V, draft: boolean) => Record<string, unknown>;
  autosave: boolean;
  storeUrl: string;
  id?: number | null;
  editVersion?: string;
}) {
  const draftInput = useMemo(
    () => (enabled ? toInput(form.data, true) : null),
    [enabled, form.data, toInput],
  );
  const autosave = useAutosave({
    data: draftInput,
    storeUrl,
    draftId: id,
    editVersion,
  });
  const save = async (draft: boolean, extra?: Record<string, unknown>, options?: SubmitOptions) => {
    const saved = await autosave.finish();
    if (!saved) return;
    form.transform((data) => ({ ...toInput(data, draft), ...extra, edit_version: saved.version }));
    const visit = { ...options, onError: autosave.resume };
    if (saved.id) form.put(`${storeUrl}/${saved.id}`, visit);
    else form.post(storeUrl, visit);
  };
  return { save, retry: autosave.retry, conflict: autosave.conflict };
}
