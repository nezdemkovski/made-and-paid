import { useState } from "react";
import { CirclePlusIcon, NotebookPenIcon, PencilIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { inner } from "@/components/layout/page";
import { Button } from "@/components/ui/button";
import { Textarea } from "@/components/ui/textarea";
import { cn } from "cn";

export function PrivateNote({
  value,
  pending,
  onSave,
}: {
  value: string | null;
  pending?: boolean;
  onSave: (note: string | null) => Promise<unknown>;
}) {
  const { t } = useTranslation();
  const [editing, setEditing] = useState(false);
  const [draft, setDraft] = useState(value ?? "");
  const save = async () => {
    await onSave(draft.trim() || null);
    setEditing(false);
  };
  return (
    <section aria-labelledby="private-note" className={cn(inner, "flex flex-col gap-3 py-5")}>
      <div className="flex flex-wrap items-center gap-4">
        <h2 id="private-note" className="flex items-center gap-2 text-lg">
          <NotebookPenIcon className="size-6 text-muted-foreground" strokeWidth={1.5} />
          {t("privateNote.title")}
        </h2>
        {!editing && (
          <Button
            variant="link"
            size="sm"
            onClick={() => {
              setDraft(value ?? "");
              setEditing(true);
            }}
          >
            {value ? (
              <PencilIcon data-icon="inline-start" />
            ) : (
              <CirclePlusIcon data-icon="inline-start" />
            )}
            {value ? t("privateNote.edit") : t("privateNote.add")}
          </Button>
        )}
      </div>
      {editing ? (
        <div className="flex flex-col gap-2">
          <Textarea
            autoFocus
            aria-label={t("privateNote.title")}
            value={draft}
            onChange={(e) => setDraft(e.target.value)}
            rows={3}
          />
          <div className="flex gap-2">
            <Button variant="secondary" size="sm" disabled={pending} onClick={save}>
              {t("actions.save")}
            </Button>
            <Button variant="ghost" size="sm" onClick={() => setEditing(false)}>
              {t("actions.cancel")}
            </Button>
          </div>
        </div>
      ) : (
        value && <p className="note-paper">{value}</p>
      )}
    </section>
  );
}

export function PrivateNoteView({ note }: { note: string }) {
  const { t } = useTranslation();
  return (
    <section className="w-full border-b px-2 py-6 md:px-8 lg:w-1/2 lg:border-r lg:border-b-0 lg:py-8 lg:pl-16">
      <h2 className="flex items-center gap-2 text-lg">
        <NotebookPenIcon className="size-6 text-muted-foreground" strokeWidth={1.5} />
        {t("privateNote.title")}
      </h2>
      <p className="note-paper mt-2 text-sm">{note}</p>
    </section>
  );
}
