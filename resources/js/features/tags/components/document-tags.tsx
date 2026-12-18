import { useState } from "react";
import { useForm } from "@inertiajs/react";
import { PencilIcon, TagsIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import type { TagRef } from "@/types/tags";
import { TagChip } from "./tag-chip";
import { tagListUrl, withTyped } from "@/features/tags/lib/tags";
import type { TagList } from "@/features/tags/lib/tags";
import { TagPicker } from "./tag-picker";

const keepFocus = (e: React.MouseEvent) => e.preventDefault();

export function DocumentTags({
  title,
  tags,
  all,
  list,
  url,
}: {
  title: string;
  tags: TagRef[];
  all: TagRef[];
  list?: TagList;
  url: string;
}) {
  const { t } = useTranslation("tags");
  const { t: tc } = useTranslation();
  const [editing, setEditing] = useState(false);
  const form = useForm({ tags: tags.map((tag) => tag.name) });
  const [typed, setTyped] = useState("");

  return (
    <section className="flex flex-wrap items-center gap-2 text-sm">
      <TagsIcon className="size-4 text-muted-foreground" aria-hidden />
      <h2 className="sr-only">{title}</h2>
      {editing ? (
        <>
          <TagPicker
            all={all}
            value={form.data.tags}
            onChange={(names) => form.setData("tags", names)}
            onTyped={setTyped}
            autoFocus
            alwaysOpen
          />
          <Button
            type="button"
            variant="outline"
            size="sm"
            disabled={form.processing}
            onMouseDown={keepFocus}
            onClick={() => {
              form.transform((data) => ({ tags: withTyped(data.tags, typed) }));
              form.put(url, { preserveScroll: true });
              setEditing(false);
            }}
          >
            {tc("actions.save")}
          </Button>
          <Button
            type="button"
            variant="link-muted"
            size="sm"
            onMouseDown={keepFocus}
            onClick={() => {
              form.reset();
              setEditing(false);
            }}
          >
            {tc("actions.cancel")}
          </Button>
        </>
      ) : (
        <>
          {tags.map((tag) => (
            <TagChip key={tag.id} tag={tag} href={list && tagListUrl(list, tag.id)} />
          ))}
          <Button type="button" variant="link" size="sm" onClick={() => setEditing(true)}>
            {tags.length ? <PencilIcon data-icon="inline-start" /> : null}
            {tags.length ? tc("actions.edit") : t("add")}
          </Button>
        </>
      )}
    </section>
  );
}
