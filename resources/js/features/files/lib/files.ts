import { useForm } from "@inertiajs/react";

import type { FlashData } from "@/types/flash";

export const fileUrl = (id: number) => `/files/${id}`;

type UploadCallbacks = {
  uploaded?: (flash: FlashData, file: File) => void;
  failed?: (message: string, file: File) => void;
};

const firstError = (errors: Record<string, string>) => Object.values(errors)[0] ?? "";

export function useFileUpload(url: string) {
  const form = useForm<{ file: File | null }>({ file: null });
  const upload = (files: File[], on: UploadCallbacks = {}) => {
    const [file, ...rest] = files;
    if (!file) return;
    let settled = false;
    form.transform(() => ({ file }));
    form.post(url, {
      forceFormData: true,
      preserveState: true,
      preserveScroll: true,
      onSuccess: (page) => {
        settled = true;
        on.uploaded?.(page.flash, file);
      },
      onError: (errors) => {
        settled = true;
        on.failed?.(firstError(errors), file);
      },
      onFinish: () => {
        if (!settled) on.failed?.("", file);
        upload(rest, on);
      },
    });
  };
  return { upload, uploading: form.processing };
}
