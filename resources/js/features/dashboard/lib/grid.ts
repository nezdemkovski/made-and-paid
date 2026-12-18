import { verticalCompactor, type Layout } from "react-grid-layout";
import {
  DashboardPanel,
  WidgetSize,
  type WidgetSizes,
  type WidgetCatalog,
  type DashboardCell,
  type DashboardWidget,
} from "@/types/dashboard";

export { WidgetSize };
export type Slot = { id: number; widget: DashboardWidget & { cell: DashboardCell } };
export function sizeOf(sizes: WidgetSizes, { w, h }: Pick<DashboardCell, "w" | "h">) {
  return Object.values(WidgetSize).reduce((best, size) => {
    const gap = Math.abs(sizes[size].w - w) - Math.abs(sizes[best].w - w);
    if (gap !== 0) return gap < 0 ? size : best;
    return Math.abs(sizes[size].h - h) < Math.abs(sizes[best].h - h) ? size : best;
  });
}

export function defaultSize(content: DashboardPanel) {
  if (content === DashboardPanel.UnpaidInvoicesAndExpenses || content === DashboardPanel.Drafts)
    return WidgetSize.Large;
  if (content === DashboardPanel.Todos || content === DashboardPanel.BankAccountBalances)
    return WidgetSize.Small;
  return WidgetSize.Medium;
}

export function dimensions({ w, h }: WidgetSizes[WidgetSize]) {
  return { w, h };
}

export function pack(slots: Slot[]): Slot[] {
  const cells = verticalCompactor.compact(
    slots.map(({ id, widget }) => ({ i: String(id), ...widget.cell })),
    2,
  );
  return arrange(slots, cells);
}

export function arrange(slots: Slot[], cells: Layout): Slot[] {
  return cells
    .toSorted((a, b) => a.y - b.y || a.x - b.x)
    .map(({ i, x, y, w, h }) => {
      const slot = slots.find((s) => String(s.id) === i)!;
      return {
        id: slot.id,
        widget: {
          ...slot.widget,
          cell: { x, y, w, h },
        },
      };
    });
}

type Shape = Pick<DashboardCell, "w" | "h">;

function nextCell([left, right]: [number, number], { w, h }: Shape) {
  const x = w === 1 && right < left ? 1 : 0;
  const y = w === 2 ? Math.max(left, right) : Math.min(left, right);
  return { x, y, w, h };
}

export function appendWidget(slots: Slot[], id: number, widget: DashboardWidget, shape: Shape) {
  const bottom = (column: number) =>
    Math.max(
      0,
      ...slots
        .map((s) => s.widget.cell)
        .filter((cell) => cell.w === 2 || cell.x === column)
        .map((cell) => cell.y + cell.h),
    );
  const cell = nextCell([bottom(0), bottom(1)], shape);
  return pack([...slots, { id, widget: { ...widget, cell } }]);
}

export function flow(slots: Slot[]) {
  const heights: [number, number] = [0, 0];
  return slots.map(({ id, widget }) => {
    const cell = nextCell(heights, widget.cell);
    heights[cell.x] = cell.y + cell.h;
    if (cell.w === 2) heights[1] = cell.y + cell.h;
    return { id, widget: { ...widget, cell } };
  });
}

export function slotsOf(widgets: DashboardWidget[], catalog: WidgetCatalog): Slot[] {
  const slots = widgets.map((widget, id) => {
    const sizes = catalog[widget.content];
    const size = widget.cell ? sizeOf(sizes, widget.cell) : defaultSize(widget.content);
    const shape = dimensions(sizes[size]);
    const cell = { x: shape.w === 2 ? 0 : (widget.cell?.x ?? 0), y: widget.cell?.y ?? 0, ...shape };
    return { id, widget: { ...widget, cell } };
  });
  return widgets.every((w) => w.cell) ? pack(slots) : flow(slots);
}
