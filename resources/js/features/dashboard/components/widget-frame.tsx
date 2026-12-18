import type { ReactNode } from "react";
import { cn } from "cn";
import { WidgetSize } from "@/types/dashboard";
import type { IconComponent } from "@/components/icons";

export function WidgetFrame({
  title,
  icon: Icon,
  size,
  action,
  children,
}: {
  title: string;
  icon: IconComponent;
  size: WidgetSize;
  action?: ReactNode;
  children: ReactNode;
}) {
  const small = size === WidgetSize.Small;
  return (
    <section
      aria-label={title}
      className={cn("flex h-full flex-col", small ? "gap-2 p-inset" : "gap-4 p-panel")}
    >
      <header className="flex items-center justify-between gap-2">
        <h2 className="flex min-w-0 items-center gap-2 text-section">
          <Icon className={small ? "size-5 shrink-0" : "size-6 shrink-0"} />
          {title}
        </h2>
        {action}
      </header>
      {children}
    </section>
  );
}

export function WidgetEmpty({
  icon: Icon,
  children,
}: {
  icon: IconComponent;
  children: ReactNode;
}) {
  return (
    <div className="flex flex-1 flex-col items-center justify-center gap-3 text-center text-body text-muted-foreground">
      <Icon className="size-11 -rotate-6 in-data-[size=medium]:size-20 in-data-[size=large]:size-24" />
      <p className="max-w-xs text-balance">{children}</p>
    </div>
  );
}
