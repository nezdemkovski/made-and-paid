import { useState } from "react";
import { useTranslation } from "react-i18next";
import { cn } from "cn";
import { CheckIcon, PlusIcon } from "@/components/icons";
import { widgetRegistry } from "../lib/registry";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogTitle } from "@/components/ui/dialog";
import { defaultSize, WidgetSize } from "@/features/dashboard/lib/grid";
import { type PanelChoice, widgetValue } from "@/features/dashboard/lib/panels";
import { DashboardPanel, type DashboardProps, type DashboardWidget } from "@/types/dashboard";

function Artwork({ widget }: { widget: DashboardWidget }) {
  const { icon: Stamp, artwork } = widgetRegistry[widget.content];
  return (
    <svg
      viewBox="0 0 168 100"
      className="h-24 w-full text-ink"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinejoin="round"
      strokeLinecap="round"
      aria-hidden="true"
    >
      <g transform="translate(0 3)">
        <rect x="22" y="12" width="124" height="74" rx="12" fill="currentColor" />
      </g>
      <rect x="22" y="12" width="124" height="74" rx="12" className="fill-paper" />
      {artwork?.(widget) ?? (
        <>
          {[28, 49, 70].map((y, i) => (
            <g key={y} transform={`translate(36 ${y})`}>
              <circle
                cx="4"
                cy="0"
                r="5"
                className={["fill-mint", "fill-peach", "fill-lilac"][i]}
              />
              <path strokeWidth="4" d={i === 1 ? "M18 0h26" : "M18 0h39"} />
              <rect
                x="72"
                y="-5"
                width={i === 2 ? 18 : 24}
                height="10"
                rx="5"
                className={i === 1 ? "fill-lilac" : "fill-gold"}
              />
            </g>
          ))}
        </>
      )}
      <Stamp x="119" y="2" width="40" height="40" transform="rotate(10 139 22)" />
    </svg>
  );
}

export function WidgetGallery({
  open,
  onOpenChange,
  choices,
  catalog,
  widgets,
  add,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  choices: PanelChoice[];
  catalog: DashboardProps["widgetSizes"];
  widgets: DashboardWidget[];
  add: (widget: DashboardWidget, size: WidgetSize) => void;
}) {
  const { t } = useTranslation("dashboard");
  const [picked, setPicked] = useState<string>();
  const [choice, setChoice] = useState<{ value: string; size: WidgetSize }>();
  const added = new Set(widgets.map(widgetValue));
  const options = choices.toSorted(
    (a, b) =>
      Number(a.widget.content === DashboardPanel.Chart) -
      Number(b.widget.content === DashboardPanel.Chart),
  );
  const available = options.filter((o) => !added.has(o.value));
  const selected = available.find((o) => o.value === picked) ?? available[0];
  const size =
    selected && choice?.value === selected.value
      ? choice.size
      : selected
        ? defaultSize(selected.widget.content)
        : WidgetSize.Medium;
  const ordered = [...available, ...options.filter((o) => added.has(o.value))];
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent size="drawer">
        <div className="space-y-1 pt-5 pr-14 pb-4 pl-5">
          <DialogTitle variant="setting">{t("gallery.title")}</DialogTitle>
          <DialogDescription>
            {t(selected ? "gallery.intro" : "gallery.complete")}
          </DialogDescription>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 pb-6">
          <div className="grid grid-cols-2 gap-3 p-1">
            {ordered.map((option) => {
              const present = added.has(option.value);
              const active = selected?.value === option.value;
              return (
                <button
                  key={option.value}
                  type="button"
                  disabled={present}
                  aria-label={option.label}
                  aria-pressed={active}
                  onClick={() => setPicked(option.value)}
                  className={cn(
                    "group relative flex min-w-0 flex-col items-center rounded-2xl border px-2 pt-2 pb-3 text-sm leading-tight font-bold transition-colors focus-visible:outline-2 focus-visible:outline-offset-2",
                    active
                      ? "border-ink bg-gold text-ink shadow-key"
                      : "border-transparent bg-wash enabled:hover:border-control disabled:bg-muted/50 disabled:text-muted-foreground",
                  )}
                >
                  <Artwork widget={option.widget} />
                  <span className="text-balance">{option.label}</span>
                  {present && (
                    <span className="mt-1 flex items-center gap-1 text-caption font-medium">
                      <CheckIcon className="size-3" />
                      {t("gallery.added")}
                    </span>
                  )}
                  {active && (
                    <span className="absolute top-2 left-2 grid size-6 place-items-center rounded-full bg-ink text-paper">
                      <CheckIcon className="size-4" />
                    </span>
                  )}
                </button>
              );
            })}
          </div>
        </div>
        {selected && (
          <div className="space-y-3 bg-wash p-panel">
            <div className="text-sm font-bold" aria-live="polite">
              {selected.label}
            </div>
            <div className="flex flex-wrap items-center justify-between gap-2">
              {selected.widget.content !== DashboardPanel.QuickLinks && (
                <div
                  className="flex gap-1 rounded-xl border bg-card p-1"
                  role="group"
                  aria-label={t("gallery.size")}
                >
                  {Object.values(WidgetSize).map((value) => (
                    <button
                      type="button"
                      key={value}
                      aria-pressed={size === value}
                      title={t(`gallery.${value}`)}
                      className="flex h-9 min-w-10 items-center justify-center gap-1.5 rounded-lg px-2 text-sm font-bold hover:bg-muted aria-pressed:bg-gold aria-pressed:text-ink sm:min-w-14"
                      onClick={() => setChoice({ value: selected.value, size: value })}
                    >
                      <span
                        aria-hidden="true"
                        className={cn(
                          "hidden rounded-sm border-2 sm:block",
                          catalog[selected.widget.content][value].w === 2 ? "w-6" : "w-3",
                          catalog[selected.widget.content][value].h === 3 ? "h-2" : "h-4",
                        )}
                      />
                      {value[0]?.toUpperCase()}
                    </button>
                  ))}
                </div>
              )}
              <Button
                variant="secondary"
                onClick={() => {
                  add(selected.widget, size);
                  onOpenChange(false);
                }}
              >
                <PlusIcon />
                {t("gallery.add")}
              </Button>
            </div>
          </div>
        )}
      </DialogContent>
    </Dialog>
  );
}
