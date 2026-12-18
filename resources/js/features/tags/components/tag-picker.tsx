import { useId, useState } from "react";
import { CirclePlusIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { NEW_TAG_COLOR, withTyped } from "@/features/tags/lib/tags";
import type { TagRef } from "@/types/tags";
import { TagChip } from "./tag-chip";

export function TagPicker({
  all,
  value,
  onChange,
  autoFocus = false,
  alwaysOpen = false,
  onTyped,
}: {
  all: TagRef[];
  value: string[];
  onChange: (names: string[]) => void;
  autoFocus?: boolean;
  alwaysOpen?: boolean;
  onTyped?: (text: string) => void;
}) {
  const { t } = useTranslation("tags");
  const listId = useId();
  const [adding, setAdding] = useState(autoFocus || alwaysOpen);
  const [text, setText] = useState("");
  const colorOf = (name: string) =>
    all.find((x) => x.name.toLowerCase() === name.toLowerCase())?.color ?? NEW_TAG_COLOR;
  const has = (name: string) => value.some((v) => v.toLowerCase() === name.toLowerCase());
  const setTyped = (typed: string) => {
    setText(typed);
    onTyped?.(typed);
  };

  const add = () => {
    const next = withTyped(value, text);
    if (next.length !== value.length) onChange(next);
    setTyped("");
  };

  return (
    <div className="flex flex-wrap items-center gap-2">
      {value.map((name) => (
        <TagChip
          key={name}
          tag={{ name, color: colorOf(name) }}
          onRemove={() => onChange(value.filter((v) => v !== name))}
        />
      ))}
      {adding ? (
        <>
          <Input
            autoFocus={autoFocus || !alwaysOpen}
            list={listId}
            aria-label={t("placeholder")}
            placeholder={t("placeholder")}
            size="sm"
            className="w-48"
            value={text}
            onChange={(e) => setTyped(e.target.value)}
            onKeyDown={(e) => {
              if (e.key === "Enter" || e.key === ",") {
                e.preventDefault();
                add();
              } else if (e.key === "Escape") {
                setTyped("");
                setAdding(alwaysOpen);
              }
            }}
            onBlur={() => {
              add();
              setAdding(alwaysOpen);
            }}
          />
          <datalist id={listId}>
            {all
              .filter((x) => !has(x.name))
              .map((x) => (
                <option key={x.id} value={x.name} />
              ))}
          </datalist>
        </>
      ) : (
        <Button type="button" variant="link" size="sm" onClick={() => setAdding(true)}>
          <CirclePlusIcon data-icon="inline-start" />
          {t("add")}
        </Button>
      )}
    </div>
  );
}
