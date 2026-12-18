import type { ReactNode } from "react";
import { useCompanyClock } from "@/features/navigation/lib/use-company-clock";

export function ActivityDays<T extends { created_at: string }>({
  items,
  children,
}: {
  items: T[];
  children: (items: T[]) => ReactNode;
}) {
  const { relativeDateTime } = useCompanyClock();
  const days = Map.groupBy(items, (item) => relativeDateTime(item.created_at).date);
  return Array.from(days, ([date, rows]) => (
    <section key={date} className="mb-3">
      <h3 className="sticky top-0 z-10 bg-card px-3 py-2 text-xs font-bold tracking-wide text-muted-foreground uppercase">
        {date}
      </h3>
      {children(rows)}
    </section>
  ));
}
