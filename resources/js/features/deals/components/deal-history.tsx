import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";
import { DealHistoryType } from "@/types/deals";
import { FormMethod } from "@/types/shared";
import { useState } from "react";
import { router, useForm } from "@inertiajs/react";
import { CirclePlusIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { useConfirm } from "@/components/common/confirm";
import { Button } from "@/components/ui/button";
import { FieldError } from "@/components/ui/field";
import { Textarea } from "@/components/ui/textarea";
import type { DealDetail, DealHistoryItem } from "@/types/deals";
import { DealEventKind } from "@/types/deals";

function NoteForm({
  method,
  url,
  initial,
  cancelLabel,
  onDone,
  onCancel,
}: {
  method: FormMethod;
  url: string;
  initial: string;
  cancelLabel: string;
  onDone: () => void;
  onCancel: () => void;
}) {
  const { t } = useTranslation("deals");
  const { t: tc } = useTranslation();
  const form = useForm({ text: initial });
  return (
    <form
      className="flex flex-col gap-2"
      onSubmit={(e) => {
        e.preventDefault();
        if (form.data.text.trim()) {
          form.submit(method, url, { preserveScroll: true, onSuccess: onDone });
        }
      }}
    >
      <Textarea
        aria-label={t("history.noteText")}
        placeholder={t("history.addNote")}
        autoFocus
        value={form.data.text}
        aria-invalid={!!form.errors.text}
        onChange={(e) => form.setData("text", e.target.value)}
      />
      <FieldError>{form.errors.text}</FieldError>
      <div className="flex gap-2">
        <Button type="submit" variant="secondary" size="sm" disabled={form.processing}>
          {tc("actions.save")}
        </Button>
        <Button type="button" variant="link-muted" size="sm" onClick={onCancel}>
          {cancelLabel}
        </Button>
      </div>
    </form>
  );
}

export function DealHistory({ deal }: { deal: DealDetail }) {
  const { t } = useTranslation("deals");
  const { relativeDateTime } = useCompanyClock();
  const { t: tc } = useTranslation();
  const [adding, setAdding] = useState(false);
  const [editing, setEditing] = useState<number | null>(null);
  const [confirm, dialog] = useConfirm();
  const notes = `/deals/${deal.id}/notes`;

  const label = (h: DealHistoryItem) => {
    if (h.type === DealHistoryType.Note) return null;
    switch (h.kind) {
      case DealEventKind.StageChanged:
        return t("history.stageChanged", { name: h.text });
      case DealEventKind.StepDone:
        return t("history.stepDone", { name: h.text });
      default:
        return t(`history.${h.kind ?? "reopened"}`);
    }
  };

  return (
    <div className="flex flex-col gap-3">
      {dialog}
      {adding ? (
        <NoteForm
          method={FormMethod.Post}
          url={notes}
          initial=""
          cancelLabel={tc("actions.cancel")}
          onDone={() => setAdding(false)}
          onCancel={() => setAdding(false)}
        />
      ) : (
        <div>
          <Button variant="outline-primary" size="sm" onClick={() => setAdding(true)}>
            <CirclePlusIcon data-icon="inline-start" />
            {t("history.newNote")}
          </Button>
        </div>
      )}
      <ul className="flex flex-col">
        {deal.history.map((h) => {
          const at = relativeDateTime(h.created_at);
          return (
            <li key={`${h.type}-${h.id}`} className="flex flex-col gap-1 border-b py-2 md:flex-row">
              <time className="flex-none text-sm text-muted-foreground md:w-40">
                <span className="uppercase">{at.date}</span>{" "}
                <span className="text-xs">{at.time}</span>
              </time>
              {h.type === DealHistoryType.Note ? (
                editing === h.id ? (
                  <div className="flex-1">
                    <NoteForm
                      method={FormMethod.Put}
                      url={`${notes}/${h.id}`}
                      initial={h.text ?? ""}
                      cancelLabel={t("history.cancelEdit")}
                      onDone={() => setEditing(null)}
                      onCancel={() => setEditing(null)}
                    />
                  </div>
                ) : (
                  <div className="flex flex-1 flex-col gap-1">
                    <p className="whitespace-pre-wrap">{h.text}</p>
                    <div className="flex gap-4">
                      <Button variant="link-muted" size="inline" onClick={() => setEditing(h.id)}>
                        {t("history.editNote")}
                      </Button>
                      <Button
                        variant="link-muted"
                        size="inline"
                        onClick={() =>
                          confirm({
                            title: t("history.deleteNoteConfirm"),
                            confirm: tc("actions.delete"),
                            destructive: true,
                            onConfirm: () =>
                              router.delete(`${notes}/${h.id}`, { preserveScroll: true }),
                          })
                        }
                      >
                        {t("history.deleteNote")}
                      </Button>
                    </div>
                  </div>
                )
              ) : (
                <span className="flex-1">{label(h)}</span>
              )}
            </li>
          );
        })}
      </ul>
    </div>
  );
}
