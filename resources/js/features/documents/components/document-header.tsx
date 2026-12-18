import type { ReactNode } from "react";
import { router } from "@inertiajs/react";
import { RotateCcwIcon } from "@/components/icons";
import { cva } from "class-variance-authority";

import { inner } from "@/components/layout/page";
import { Alert, AlertAction, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import { HeaderDivider } from "@/features/documents/lib/header-divider";
import { cn } from "cn";

const headerBar = cva("flex flex-col gap-5 bg-surface py-5 md:py-6", {
  variants: {
    divider: {
      [HeaderDivider.None]: "",
      [HeaderDivider.Mobile]: "border-b md:border-b-0",
      [HeaderDivider.Always]: "border-b",
    },
  },
});

export function DocumentHeader({
  title,
  summary,
  divider = HeaderDivider.None,
  actions,
  children,
}: {
  title: ReactNode;
  summary?: ReactNode;
  divider?: HeaderDivider;
  actions: ReactNode;
  children?: ReactNode;
}) {
  return (
    <div className={cn(inner, headerBar({ divider }))}>
      <header className="flex min-w-0 flex-wrap items-start justify-between gap-4">
        <div className="min-w-0 flex-1">
          <h1 className="text-title tracking-tight wrap-anywhere">{title}</h1>
          {children}
        </div>
        {summary}
      </header>
      {actions}
    </div>
  );
}

export function TrashAlert({
  message,
  restore,
  href,
}: {
  message: string;
  restore?: string;
  href: string;
}) {
  return (
    <Alert className="md:max-w-md">
      <AlertDescription>{message}</AlertDescription>
      {restore && (
        <AlertAction>
          <Button variant="outline" size="sm" onClick={() => router.put(href)}>
            <RotateCcwIcon data-icon="inline-start" />
            {restore}
          </Button>
        </AlertAction>
      )}
    </Alert>
  );
}
