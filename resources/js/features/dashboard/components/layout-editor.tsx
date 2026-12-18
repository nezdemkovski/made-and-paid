import { useRef, useState, type ReactNode } from "react";
import { useForm } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { widgetRegistry, previewPath } from "../lib/registry";
import { QuickLinkEditor } from "./quick-link-editor";
import { WidgetGallery } from "./widget-gallery";
import {
  appendWidget,
  pack,
  flow,
  defaultSize,
  slotsOf,
  WidgetSize,
  dimensions,
  sizeOf,
  type Slot,
} from "../lib/grid";
import {
  CheckIcon,
  ChevronDownIcon,
  GripVerticalIcon,
  PlusIcon,
  RotateCcwIcon,
  Trash2Icon,
} from "@/components/icons";
import { Button } from "@/components/ui/button";
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu";
import { panelChoices, type PanelChoice, widgetValue } from "@/features/dashboard/lib/panels";
import { reloadLookup } from "@/lib/lookups";
import {
  DashboardPanel,
  type DashboardProps,
  type DashboardWidget,
  type PanelData,
} from "@/types/dashboard";
import { DashboardGrid } from "./dashboard-grid";

function PanelControls({
  slot,
  index,
  slots,
  update,
  choices,
  catalog,
}: {
  slot: Slot;
  index: number;
  slots: Slot[];
  update: (next: Slot[], focus?: number) => void;
  catalog: DashboardProps["widgetSizes"];
  choices: PanelChoice[];
}) {
  const { t } = useTranslation("dashboard");
  const n = index + 1;
  const { widget } = slot;
  const sizes = catalog[widget.content];
  const currentSize = sizeOf(sizes, widget.cell);
  const strip = widget.content === DashboardPanel.QuickLinks;
  const Stamp = widgetRegistry[widget.content].icon;
  const current = choices.find((o) => o.value === widgetValue(widget));
  const shift = (by: number) => {
    if (index + by < 0 || index + by >= slots.length) return;
    const next = slots.slice();
    next.splice(index, 1);
    next.splice(index + by, 0, slot);
    update(flow(next), slot.id);
  };
  const change = (next: Slot["widget"]) =>
    update(pack(slots.map((s) => (s === slot ? { ...slot, widget: next } : s))), slot.id);
  return (
    <div className="absolute -top-4 left-1/2 z-10 flex w-max max-w-11/12 -translate-x-1/2 items-center gap-1 rounded-xl border border-control bg-card p-1 text-foreground shadow-lip focus-within:border-foreground hover:border-foreground">
      <button
        type="button"
        data-dashboard-grip=""
        className="grid size-7 shrink-0 cursor-grab touch-none place-items-center rounded-lg hover:bg-gold hover:text-ink active:cursor-grabbing"
        aria-label={t("layout.drag", { n })}
        onKeyDown={(e) => {
          if (e.key === "ArrowUp" || e.key === "ArrowDown") {
            e.preventDefault();
            shift(e.key === "ArrowUp" ? -1 : 1);
          }
        }}
      >
        <GripVerticalIcon className="size-5" />
      </button>
      <DropdownMenu>
        <DropdownMenuTrigger
          render={
            <Button
              variant="ghost"
              size="widget"
              aria-label={current?.label}
              title={current?.label}
            />
          }
        >
          <Stamp className="size-4" />
          <ChevronDownIcon className="size-4 shrink-0" />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" className="w-80 max-w-(--available-width)">
          {choices
            .filter(
              (o) =>
                o.value === current?.value || !slots.some((s) => widgetValue(s.widget) === o.value),
            )
            .map((o) => {
              const option = o.widget;
              const Icon = widgetRegistry[option.content].icon;
              return (
                <DropdownMenuItem
                  key={o.value}
                  disabled={o === current}
                  onClick={() =>
                    change({
                      ...option,
                      cell: {
                        ...widget.cell,
                        ...dimensions(
                          catalog[option.content][
                            strip ? defaultSize(option.content) : currentSize
                          ],
                        ),
                        x: option.content === DashboardPanel.QuickLinks ? 0 : widget.cell.x,
                      },
                    })
                  }
                >
                  <Icon />
                  {o.label}
                  {o.value === current?.value && <CheckIcon className="ml-auto" />}
                </DropdownMenuItem>
              );
            })}
        </DropdownMenuContent>
      </DropdownMenu>
      {strip && (
        <QuickLinkEditor links={widget.links} change={(links) => change({ ...widget, links })} />
      )}
      {!strip && (
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                size="widget"
                variant="outline-muted"
                aria-label={t("gallery.size") + " " + n}
              />
            }
          >
            {currentSize[0]?.toUpperCase()}
            <ChevronDownIcon />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end">
            {Object.values(WidgetSize).map((size) => (
              <DropdownMenuItem
                key={size}
                onClick={() =>
                  change({
                    ...widget,
                    cell: {
                      ...widget.cell,
                      ...dimensions(sizes[size]),
                      x: sizes[size].w === 2 ? 0 : widget.cell.x,
                    },
                  })
                }
              >
                {t(`gallery.${size}`)}
                {currentSize === size && <CheckIcon className="ml-auto" />}
              </DropdownMenuItem>
            ))}
          </DropdownMenuContent>
        </DropdownMenu>
      )}
      <Button
        size="widget-icon"
        variant="ghost-muted"
        aria-label={t("layout.remove", { n })}
        disabled={slots.length === 1}
        onClick={() => update(pack(slots.filter((s) => s !== slot)))}
      >
        <Trash2Icon />
      </Button>
    </div>
  );
}

export default function LayoutEditor({
  dashboard,
  defaults,
  onClose,
  children,
}: {
  dashboard: DashboardProps;
  defaults: DashboardWidget[];
  onClose: () => void;
  children: (
    widget: DashboardWidget,
    data: DashboardProps,
    first: boolean,
    size: WidgetSize,
  ) => ReactNode;
}) {
  const { t } = useTranslation("dashboard");
  const { t: tc } = useTranslation();
  const { layout, panelOptions, chartVariants, widgetSizes } = dashboard;
  const [gallery, setGallery] = useState(false);
  const form = useForm({ slots: slotsOf(layout.widgets, widgetSizes) });
  const nextId = useRef(Math.max(defaults.length, layout.widgets.length));
  const slots = form.data.slots;
  const widgets = slots.map((s) => s.widget);
  const [preview, setPreview] = useState<PanelData>({});
  const data = { ...dashboard, ...preview };
  const same = (other: DashboardWidget[]) =>
    other.length === widgets.length &&
    slotsOf(other, widgetSizes).every(
      ({ widget: w }, i) =>
        widgetValue(w) === widgetValue(widgets[i]!) &&
        JSON.stringify(w.links) === JSON.stringify(widgets[i]!.links) &&
        JSON.stringify(w.cell) === JSON.stringify(widgets[i]!.cell),
    );
  const dirty = !same(layout.widgets);
  const original = same(defaults);
  const update = (next: Slot[], focus?: number) => {
    form.setData("slots", next);
    const known = new Set([...layout.widgets, ...widgets].map(widgetValue));
    const paths = next
      .filter(({ widget }) => !known.has(widgetValue(widget)))
      .map(({ widget }) => previewPath(widget, data))
      .filter((path) => path !== undefined);
    if (paths.length) {
      reloadLookup(paths, {}, (props) => {
        const loaded = props.panelPreview as PanelData;
        setPreview((previous) => ({
          ...previous,
          ...loaded,
        }));
      });
    }
    if (focus !== undefined)
      requestAnimationFrame(() =>
        document.getElementById(`dashboard-slot-${focus}`)?.scrollIntoView({ block: "nearest" }),
      );
  };
  const options = panelChoices(panelOptions, chartVariants);

  const save = () => {
    const visit = { preserveScroll: true, onSuccess: onClose };
    if (original) form.delete("/dashboard/layout", visit);
    else {
      form.transform(() => ({ widgets }));
      form.put("/dashboard/layout", visit);
    }
  };
  const first = widgets.findIndex((w) => w.content === DashboardPanel.Chart);
  return (
    <>
      <div inert={form.processing}>
        <DashboardGrid
          catalog={widgetSizes}
          slots={slots}
          update={update}
          controls={(slot, index) => (
            <PanelControls
              slot={slot}
              index={index}
              slots={slots}
              catalog={widgetSizes}
              choices={options}
              update={update}
            />
          )}
        >
          {(slot, index, size) => children(slot.widget, data, index === first, size)}
        </DashboardGrid>
      </div>
      <div className="sticky bottom-dock z-20 flex max-w-full flex-col items-center gap-2 self-center">
        {form.hasErrors && (
          <p role="alert" className="rounded-xl border bg-card px-4 py-2 text-sm text-destructive">
            {Object.values(form.errors)[0]}
          </p>
        )}
        <div
          role="group"
          aria-label={t("layout.title")}
          aria-description={t("layout.intro")}
          className="flex items-center gap-1 rounded-full border border-paper/20 bg-ink p-1.5 text-paper shadow-xl sm:gap-2"
        >
          <Button
            variant="directory"
            size="dock"
            aria-label={t("layout.add")}
            disabled={form.processing || slots.length >= options.length}
            onClick={() => setGallery(true)}
          >
            <PlusIcon />
            <span className="hidden sm:inline">{t("layout.add")}</span>
          </Button>
          <Button
            variant="inverse"
            size="icon-round"
            title={t("layout.reset")}
            aria-label={t("layout.reset")}
            disabled={original || form.processing}
            onClick={() => update(slotsOf(defaults, widgetSizes))}
          >
            <RotateCcwIcon />
          </Button>
          <span className="mx-0.5 h-5 w-px bg-paper/25" />
          <Button variant="inverse" size="dock" disabled={form.processing} onClick={onClose}>
            {tc("actions.cancel")}
          </Button>
          <Button
            variant="dockSave"
            size="dock"
            disabled={!dirty || form.processing}
            onClick={save}
          >
            <CheckIcon />
            {tc("actions.save")}
          </Button>
        </div>
      </div>
      <WidgetGallery
        open={gallery}
        onOpenChange={setGallery}
        catalog={widgetSizes}
        choices={options}
        widgets={widgets}
        add={(widget, size) => {
          const id = nextId.current++;
          const shape = dimensions(widgetSizes[widget.content][size]);
          update(appendWidget(slots, id, widget, shape), id);
        }}
      />
    </>
  );
}
