import { widgetRegistry } from "../lib/registry";
import { useLayoutEffect, useState, type CSSProperties, type ReactNode } from "react";
import { GridLayout, useContainerWidth, type Layout } from "react-grid-layout";
import { cn } from "cn";
import { DashboardPanel, type WidgetCatalog } from "@/types/dashboard";
import {
  calcGridItemPosition,
  defaultConstraints,
  transformStrategy,
  type LayoutConstraint,
  type PositionStrategy,
} from "react-grid-layout/core";
import { arrange, flow, dimensions, sizeOf, WidgetSize, type Slot } from "../lib/grid";

const resizeStrategy: PositionStrategy = {
  ...transformStrategy,
  calcStyle: ({ top, left, width, height }) => ({
    position: "absolute",
    transform: `translate(var(--widget-left, ${left}px), ${top}px)`,
    width: `var(--widget-width, ${width}px)`,
    height: `var(--widget-height, ${height}px)`,
  }),
};

export function DashboardGrid({
  slots,
  catalog,
  update,
  controls,
  children,
}: {
  slots: Slot[];
  catalog: WidgetCatalog;
  update?: (slots: Slot[]) => void;
  controls?: (slot: Slot, index: number) => ReactNode;
  children: (slot: Slot, index: number, size: WidgetSize) => ReactNode;
}) {
  const { width, containerRef, mounted, measureWidth } = useContainerWidth({
    measureBeforeMount: true,
  });
  useLayoutEffect(measureWidth, [measureWidth]);
  const mobile = width < 820;
  const editing = !!update;
  const [preview, setPreview] = useState<{ id: string; size: WidgetSize }>();
  const grid = {
    cols: mobile ? 1 : 2,
    rowHeight: 64,
    margin: [16, 16],
    containerPadding: [0, 0],
    maxRows: Infinity,
  } as const;
  const profile = (id: string) =>
    catalog[slots.find((slot) => String(slot.id) === id)!.widget.content];
  const presets: LayoutConstraint[] = [
    ...defaultConstraints,
    {
      name: "widget sizes",
      constrainSize: (item, w, h) => {
        const sizes = profile(item.i);
        return dimensions(sizes[sizeOf(sizes, { w, h })]);
      },
    },
  ];
  let mobileY = 0;
  const layout: Layout = slots.map(({ id, widget: { cell, content } }) => {
    const links = content === DashboardPanel.QuickLinks;
    const sizes = catalog[content];
    const phoneHeight = sizes[sizeOf(sizes, cell)].mobileRows;
    const y = mobileY;
    mobileY += phoneHeight;
    return {
      i: String(id),
      ...cell,
      ...(mobile ? { x: 0, y, w: 1, h: phoneHeight } : {}),
      isResizable: editing && !mobile && !links,
      resizeHandles: cell.x === 1 ? ["sw"] : ["se"],
    };
  });
  const finish = (cells: Layout) => {
    setPreview(undefined);
    if (!mobile) return update?.(arrange(slots, cells));
    const ordered = cells
      .toSorted((a, b) => a.y - b.y)
      .map(({ i }) => slots.find((slot) => String(slot.id) === i)!);
    if (ordered.some((slot, index) => slot !== slots[index])) update?.(flow(ordered));
  };
  return (
    <div
      ref={containerRef}
      className={cn("min-w-0", editing ? "dashboard-canvas" : "dashboard-view")}
    >
      {mounted && (
        <GridLayout
          width={width}
          constraints={presets}
          layout={layout}
          gridConfig={grid}
          positionStrategy={preview ? resizeStrategy : undefined}
          onResize={(_, __, item) => {
            if (!item) return;
            const size = sizeOf(profile(item.i), item);
            setPreview((prev) =>
              prev?.id === item.i && prev.size === size ? prev : { id: item.i, size },
            );
          }}
          dragConfig={{
            enabled: editing,
            handle: "[data-dashboard-grip]",
            allowMobileScroll: true,
          }}
          resizeConfig={{ enabled: editing && !mobile }}
          onDragStop={finish}
          onResizeStop={finish}
        >
          {slots.map((slot, index) => {
            const { content, cell } = slot.widget;
            const { frameless } = widgetRegistry[content];
            const active = preview?.id === String(slot.id);
            const sizes = catalog[content];
            const size = active ? preview.size : sizeOf(sizes, cell);

            const shape = active ? dimensions(sizes[size]) : cell;
            const position =
              active &&
              calcGridItemPosition(
                { ...grid, containerWidth: width },
                shape.w === 2 ? 0 : cell.x,
                cell.y,
                shape.w,
                shape.h,
              );
            const shown = active
              ? { ...slot, widget: { ...slot.widget, cell: { ...cell, ...shape } } }
              : slot;
            return (
              <div
                key={String(slot.id)}
                style={
                  position
                    ? ({
                        "--widget-left": `${position.left}px`,
                        "--widget-width": `${position.width}px`,
                        "--widget-height": `${position.height}px`,
                      } as CSSProperties)
                    : undefined
                }
                id={editing ? `dashboard-slot-${slot.id}` : undefined}
                className={cn(
                  "@container/slot min-w-0 scroll-mt-20 scroll-mb-24 rounded-2xl",
                  !frameless && "border bg-card shadow-sheet",
                  editing &&
                    "ring-1 ring-control hover:ring-foreground focus-within:ring-foreground",
                )}
              >
                {controls?.(shown, index)}
                <div
                  data-dashboard-body={content}
                  data-size={size}
                  inert={editing}
                  className="h-full overflow-auto rounded-2xl"
                >
                  {children(shown, index, size)}
                </div>
              </div>
            );
          })}
        </GridLayout>
      )}
    </div>
  );
}
