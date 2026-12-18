import { router } from "@inertiajs/react";
import { PaperclipIcon } from "@/components/icons";

import type { Attachment } from "@/types/documents";

import { AttachmentsField } from "./attachments-field";

export function DocumentAttachments({
  title,
  files,
  locked,
  url,
}: {
  title: string;
  files: Attachment[];
  locked: boolean;
  url: string;
}) {
  if (locked && !files.length) return null;
  return (
    <section className="w-full px-2 py-6 md:px-8 lg:py-8 lg:pl-16">
      <h2 className="mb-3 flex items-center gap-2 text-lg">
        <PaperclipIcon className="size-6 text-muted-foreground" strokeWidth={1.5} />
        {title}
      </h2>
      <AttachmentsField
        value={files}
        disabled={locked}
        url={url}
        onRemove={(f) => router.delete(`${url}/${f.id}`, { preserveScroll: true })}
      />
    </section>
  );
}
