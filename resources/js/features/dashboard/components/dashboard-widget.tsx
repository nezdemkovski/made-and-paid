import { Skeleton } from "@/components/ui/skeleton";
import type { WidgetProps } from "../lib/widget";
import { widgetRegistry } from "../lib/registry";

export function Widget(slot: WidgetProps) {
  const definition = widgetRegistry[slot.widget.content];
  const field = definition.field(slot.widget);
  if (field && slot.dashboard[field] === undefined) return <Skeleton className="size-full" />;
  return definition.render(slot);
}
