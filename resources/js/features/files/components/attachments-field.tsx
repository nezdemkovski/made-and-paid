import { useBlockSave } from "@/components/common/editor-guard";
import { type ReactNode, useRef, useState } from "react";
import { useTranslation } from "react-i18next";
import { PaperclipIcon, XIcon } from "@/components/icons";

import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { fileUrl, useFileUpload } from "@/features/files/lib/files";
import { fileSize } from "@/lib/format";
import { Input } from "@/components/ui/input";
import { notifyError, notifyWarning } from "@/lib/notify";
import type { Attachment } from "@/types/documents";
import type { FlashData } from "@/types/flash";

const MAX_FILES = 5;
const MAX_BYTES = 25 * 1024 * 1024;

export function AttachmentsField({
  value,
  url,
  onUploaded,
  fileAction,
  onRemove,
  disabled = false,
  id,
}: {
  value: Attachment[];
  url: string;
  fileAction?: (file: Attachment) => ReactNode;
  onUploaded?: (flash: FlashData) => void;
  onRemove: (file: Attachment) => void;
  disabled?: boolean;
  id?: string;
}) {
  const { t } = useTranslation();
  const input = useRef<HTMLInputElement>(null);
  const [dragging, setDragging] = useState(false);
  const { upload, uploading: busy } = useFileUpload(url);
  useBlockSave(busy);

  const add = (picked: File[]) => {
    if (!picked.length || busy || disabled) return;
    if (value.length + picked.length > MAX_FILES) return notifyWarning(t("attachments.tooMany"));
    const bytes = [...value, ...picked].reduce((s, f) => s + f.size, 0);
    if (bytes > MAX_BYTES) return notifyWarning(t("attachments.tooLarge"));
    upload(picked, {
      uploaded: (flash) => onUploaded?.(flash),
      failed: (message) => message && notifyError(message),
    });
  };

  return (
    <div className="flex w-full flex-col gap-2">
      {value.length > 0 && (
        <ul className="flex flex-col gap-1">
          {value.map((f) => (
            <li
              key={f.id}
              className="flex min-w-0 items-center gap-2 rounded-lg border bg-wash px-3 py-1.5 text-sm"
            >
              <PaperclipIcon className="size-4 flex-none text-muted-foreground" />
              <a
                href={fileUrl(f.id)}
                target="_blank"
                rel="noreferrer"
                title={f.name}
                className="truncate font-semibold hover:link-mark"
              >
                {f.name}
              </a>
              <span className="flex-none text-xs text-muted-foreground">{fileSize(f.size)}</span>
              {!disabled && fileAction?.(f)}
              {!disabled && (
                <Button
                  type="button"
                  variant="ghost"
                  size="icon-sm"
                  aria-label={t("attachments.remove", { name: f.name })}
                  onClick={() => onRemove(f)}
                >
                  <XIcon />
                </Button>
              )}
            </li>
          ))}
        </ul>
      )}
      {!disabled && value.length < MAX_FILES && (
        <div
          data-dragging={dragging}
          aria-busy={busy}
          className="flex flex-wrap items-center gap-x-3 gap-y-1.5 rounded-xl border border-dashed border-control bg-wash p-3 transition-colors data-[dragging=true]:border-foreground data-[dragging=true]:bg-highlight data-[dragging=true]:shadow-focus"
          onDragOver={(event) => {
            if (!event.dataTransfer.types.includes("Files")) return;
            event.preventDefault();
            event.dataTransfer.dropEffect = busy ? "none" : "copy";
            setDragging(!busy);
          }}
          onDragLeave={(event) => {
            if (
              event.relatedTarget instanceof Node &&
              event.currentTarget.contains(event.relatedTarget)
            )
              return;
            setDragging(false);
          }}
          onDrop={(event) => {
            event.preventDefault();
            setDragging(false);
            add([...event.dataTransfer.files]);
          }}
        >
          <Input
            ref={input}
            id={id}
            type="file"
            multiple
            hidden
            disabled={busy}
            aria-label={t("attachments.choose")}
            onChange={(e) => {
              const files = [...(e.target.files ?? [])];
              e.target.value = "";
              add(files);
            }}
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={busy}
            onClick={() => input.current?.click()}
          >
            {busy ? (
              <Spinner data-icon="inline-start" />
            ) : (
              <PaperclipIcon data-icon="inline-start" />
            )}
            {busy ? t("attachments.uploading") : t("attachments.choose")}
          </Button>
          <div className="min-w-0 text-xs leading-relaxed text-muted-foreground">
            <span className="hidden font-semibold pointer-fine:block">{t("attachments.drop")}</span>
            {t("attachments.hint")}
          </div>
        </div>
      )}
    </div>
  );
}
