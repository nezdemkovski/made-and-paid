import { useId, useLayoutEffect, useRef } from "react";
import { CircleHelpIcon, SaveIcon, TriangleAlertIcon } from "@/components/icons";
import { useTranslation } from "react-i18next";

import type { Confirmation } from "@/components/common/confirm";
import { Button } from "@/components/ui/button";
import { cn } from "cn";

export type Decision = Confirmation & {
  discard?: { label: string; action: () => void };
  cancel?: string;
};

export function DecisionBar({
  question,
  onCancel,
  onConfirm,
}: {
  question: Omit<Decision, "onConfirm">;
  onCancel: () => void;
  onConfirm: () => void;
}) {
  const { t } = useTranslation();
  const id = useId();
  const stay = useRef<HTMLButtonElement>(null);
  const { title, description, destructive, discard } = question;
  const Icon = destructive ? TriangleAlertIcon : discard ? SaveIcon : CircleHelpIcon;
  useLayoutEffect(() => {
    stay.current?.focus({ preventScroll: true });
  }, []);
  return (
    <section
      aria-labelledby={id}
      aria-describedby={description ? id + "-message" : undefined}
      className={cn(
        "flex max-h-decision flex-none flex-wrap items-center gap-x-6 gap-y-3 overflow-y-auto border-t border-control px-4 py-4 motion-safe:animate-in motion-safe:slide-in-from-bottom-2 sm:px-7",
        destructive ? "bg-destructive-soft" : "bg-highlight",
      )}
    >
      <div className="flex min-w-0 flex-auto items-center gap-3 sm:flex-1 sm:basis-72">
        <span
          className={cn(
            "hidden size-11 shrink-0 -rotate-6 place-items-center rounded-xl border border-ink text-ink shadow-key sm:grid",
            destructive ? "bg-peach" : "bg-gold",
          )}
        >
          <Icon className="size-5" />
        </span>
        <div className="min-w-0 wrap-anywhere" role="alert">
          <h2 id={id} className="text-lg font-bold leading-tight">
            {title}
          </h2>
          {description && (
            <div id={id + "-message"} className="mt-1 text-sm text-muted-foreground">
              {description}
            </div>
          )}
        </div>
      </div>
      <div className="ml-auto flex max-w-full flex-wrap items-center justify-end gap-2 max-sm:w-full">
        <Button type="button" ref={stay} variant="ghost" className="max-sm:grow" onClick={onCancel}>
          {question.cancel ?? t("actions.cancel")}
        </Button>
        {discard && (
          <Button type="button" variant="outline" className="max-sm:grow" onClick={discard.action}>
            {discard.label}
          </Button>
        )}
        <Button
          type="button"
          variant={destructive ? "destructive" : "secondary"}
          className="max-sm:grow"
          onClick={onConfirm}
        >
          {question.confirm ?? t("actions.confirm")}
        </Button>
      </div>
    </section>
  );
}
