import type { CSSProperties } from "react";
import { Link } from "@inertiajs/react";
import { XIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import { cn } from "cn";
import { Button } from "@/components/ui/button";
import { tagListUrl, textOn } from "@/features/tags/lib/tags";
import type { TagList } from "@/features/tags/lib/tags";
import type { TagRef } from "@/types/tags";

const chip =
  "inline-flex min-h-5 max-w-full items-center gap-1.5 rounded-md border border-ink/15 bg-(--tag-color) px-2 py-0.5 text-xs leading-tight font-semibold wrap-anywhere text-(--tag-text) before:size-1.5 before:shrink-0 before:rounded-full before:border before:border-ink/40 before:bg-paper";

export function TagChip({
  tag,
  href,
  onRemove,
  className,
}: {
  tag: Pick<TagRef, "name" | "color">;
  href?: string;
  onRemove?: () => void;
  className?: string;
}) {
  const { t } = useTranslation("tags");
  const style = {
    "--tag-color": tag.color,
    "--tag-text": textOn(tag.color),
  } as CSSProperties;
  if (href) {
    return (
      <Link href={href} style={style} className={cn(chip, "hover:opacity-85", className)}>
        {tag.name}
      </Link>
    );
  }
  return (
    <span style={style} className={cn(chip, className)}>
      {tag.name}
      {onRemove && (
        <Button
          variant="ghost"
          size="icon-2xs"
          onClick={onRemove}
          aria-label={t("remove", { name: tag.name })}
          className="-mr-1"
        >
          <XIcon />
        </Button>
      )}
    </span>
  );
}

export function TagChips({
  tags,
  list,
  className,
}: {
  tags: TagRef[];
  list?: TagList;
  className?: string;
}) {
  const { t } = useTranslation("tags");
  if (!tags.length) return <span className="sr-only">{t("none")}</span>;
  return (
    <span className={cn("inline-flex flex-wrap gap-1", className)}>
      {tags.map((tag) => (
        <TagChip key={tag.id} tag={tag} href={list && tagListUrl(list, tag.id)} />
      ))}
    </span>
  );
}
