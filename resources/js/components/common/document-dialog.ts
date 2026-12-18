import { useState } from "react";
import { router } from "@inertiajs/react";

import type { DocumentDialog } from "@/types/documents";

export function useDocumentDialog(initial: DocumentDialog | null, path: string) {
  const [dialog, setDialog] = useState(initial);
  const close = () => {
    setDialog(null);
    if (initial) router.replace({ url: path, preserveState: true, preserveScroll: true });
  };
  return { dialog, open: setDialog, close };
}
