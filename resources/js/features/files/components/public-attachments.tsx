import { useTranslation } from "react-i18next";
import { PaperclipIcon } from "@/components/icons";

import { Card, CardContent, CardHeader, CardTitle } from "@/components/ui/card";
import { fileSize } from "@/lib/format";
import type { Attachment } from "@/types/documents";

export function PublicAttachments({ files, path }: { files: Attachment[]; path: string }) {
  const { t } = useTranslation("webinvoice");
  if (!files.length) return null;
  return (
    <Card size="sm">
      <CardHeader>
        <CardTitle className="text-center">{t("attachments")}</CardTitle>
      </CardHeader>
      <CardContent>
        <ul className="flex flex-col gap-2 text-sm">
          {files.map((f) => (
            <li key={f.id} className="flex items-center gap-2">
              <PaperclipIcon className="size-4 flex-none text-muted-foreground" />
              <a href={`${path}/files/${f.id}`} className="min-w-0 truncate">
                {f.name}
              </a>
              <span className="ml-auto flex-none text-xs text-muted-foreground">
                {fileSize(f.size)}
              </span>
            </li>
          ))}
        </ul>
      </CardContent>
    </Card>
  );
}
