import { type ReactNode, useContext, useState } from "react";
import { SaveBlocked, Blockers } from "@/components/common/editor-guard";
import { CircleEllipsisIcon, CircleXIcon } from "@/components/icons";

import { cn } from "cn";
import { inner } from "@/components/layout/page";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";

export function DocumentEditor({
  children,
  onSubmit,
}: {
  children: ReactNode;
  onSubmit?: () => void;
}) {
  const [blocks, setBlocks] = useState(0);
  return (
    <Blockers value={setBlocks}>
      <SaveBlocked value={blocks > 0}>
        {onSubmit ? (
          <form
            onSubmit={(event) => {
              event.preventDefault();
              if (!blocks) onSubmit();
            }}
          >
            {children}
          </form>
        ) : (
          children
        )}
      </SaveBlocked>
    </Blockers>
  );
}

export function EditorActions({
  children,
  sticky = true,
}: {
  children: ReactNode;
  sticky?: boolean;
}) {
  return (
    <fieldset
      disabled={useContext(SaveBlocked)}
      className={cn(
        inner,
        sticky
          ? "editor-actions sticky bottom-0 z-10 border-t bg-card/95 py-3 backdrop-blur-md md:py-4"
          : "py-6",
      )}
    >
      {children}
    </fieldset>
  );
}

export function EditorHeading({ step, children }: { step: number; children: ReactNode }) {
  return (
    <h2 className="flex items-center gap-3 text-xl font-extrabold after:min-w-3 after:flex-1 after:border-t after:border-dashed after:border-input">
      <span
        aria-hidden
        className={cn(
          "inline-grid size-8 shrink-0 -rotate-6 place-items-center rounded-xl border-2 border-ink text-base font-extrabold text-ink shadow-key",
          step === 1 ? "bg-secondary" : step === 2 ? "rotate-3 bg-lilac" : "bg-peach",
        )}
      >
        {step}
      </span>
      {children}
    </h2>
  );
}

export function MoreOptionsButton({
  open,
  onToggle,
  children,
}: {
  open: boolean;
  onToggle: () => void;
  children: ReactNode;
}) {
  return (
    <div className="flex justify-start">
      <Button
        type="button"
        variant="outline-primary"
        size="sm"
        aria-expanded={open}
        onClick={onToggle}
      >
        {open ? (
          <CircleXIcon data-icon="inline-start" />
        ) : (
          <CircleEllipsisIcon data-icon="inline-start" />
        )}
        {children}
      </Button>
    </div>
  );
}

export function UnshownErrors({
  errors,
  shown,
}: {
  errors: Record<string, string>;
  shown: (key: string) => boolean;
}) {
  const unshown = Object.entries(errors).filter(
    ([key]) => !shown(key) && !key.startsWith("lines."),
  );
  if (unshown.length === 0) return null;
  return (
    <Alert variant="destructive" className="mb-4">
      <AlertDescription>
        {unshown.map(([key, message]) => (
          <p key={key}>{message}</p>
        ))}
      </AlertDescription>
    </Alert>
  );
}
