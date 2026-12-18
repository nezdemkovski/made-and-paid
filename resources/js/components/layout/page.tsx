import type { ReactNode } from "react";
import { cn } from "cn";
import { createPortal } from "react-dom";
import { useHeaderActions } from "@/components/layout/header-actions";
import { useLayoutProps } from "@/features/navigation/lib/layout-props";

export function Panel({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <div
      className={cn(
        "relative w-full overflow-clip border-y bg-card shadow-sheet md:rounded-2xl md:border",
        className,
      )}
    >
      {children}
    </div>
  );
}

export const inner = "px-gutter";

export function PageHeader({
  title,
  parentHref,
  subtitle,
  actions,
  center,
  className,
  inline = false,
}: {
  title?: string;
  parentHref?: string;
  subtitle?: ReactNode;
  actions?: ReactNode;
  center?: ReactNode;
  className?: string;
  inline?: boolean;
}) {
  useLayoutProps(inline || !title ? {} : { title, parentHref });
  const actionsSlot = useHeaderActions();
  if (actionsSlot && !inline) {
    return (
      <>
        {actions && createPortal(actions, actionsSlot)}
        {(subtitle || center) && (
          <div
            className={cn(
              inner,
              "flex flex-wrap items-center gap-x-4 gap-y-3 border-b py-4",
              className,
            )}
          >
            {subtitle && <div className="min-w-0 flex-1 text-sm">{subtitle}</div>}
            {center && <div className="w-full md:w-auto">{center}</div>}
          </div>
        )}
      </>
    );
  }
  return (
    <div
      className={cn(
        inner,
        "flex flex-wrap items-center gap-x-4 gap-y-3 border-b py-4 md:flex-nowrap md:bg-surface",
        className,
      )}
    >
      <header className="min-w-0 flex-1">
        {title && <h1 className="text-title">{title}</h1>}
        {subtitle && <div className="mt-2 text-sm">{subtitle}</div>}
      </header>
      {actions && <div className="flex justify-end md:order-last md:flex-1">{actions}</div>}
      {center && <div className="w-full md:w-auto">{center}</div>}
    </div>
  );
}

export function SectionTitle({ children, className }: { children: ReactNode; className?: string }) {
  return (
    <h2 className={cn(inner, "pt-6 pb-3 text-section text-foreground", className)}>{children}</h2>
  );
}
