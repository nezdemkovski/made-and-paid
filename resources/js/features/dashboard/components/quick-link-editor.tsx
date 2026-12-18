import { useState } from "react";
import { useTranslation } from "react-i18next";
import { GridLayout, useContainerWidth } from "react-grid-layout";
import { GripVerticalIcon, PencilIcon, PlusIcon, XIcon } from "@/components/icons";
import { Button } from "@/components/ui/button";
import { Dialog, DialogTitle, DialogDescription, DialogContent } from "@/components/ui/dialog";
import { Input } from "@/components/ui/input";
import { NativeSelect } from "@/components/ui/native-select";
import type { DashboardLink } from "@/types/dashboard";
import { defaultLinks, useLinkCatalog } from "../lib/use-link-catalog";

function normalize(value: string) {
  const href = value.trim();
  if (!href || href.includes("\\") || href.startsWith("//")) return;
  if (href.startsWith("/")) return href;
  if (!/^https?:\/\//i.test(href) || !URL.canParse(href)) return;
  const url = new URL(href);
  if (url.username || url.password) return;
  return url.origin === location.origin ? url.pathname + url.search + url.hash : url.href;
}

type Props = { links?: DashboardLink[]; change: (links: DashboardLink[]) => void };

export function QuickLinkEditor({ links = defaultLinks, change }: Props) {
  const { t } = useTranslation("dashboard");
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button size="widget" variant="outline-muted" onClick={() => setOpen(true)}>
        <PencilIcon />
        {t("links.edit")} · {links.length}
      </Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent size="drawer">
          <div className="space-y-2 pt-5 pr-14 pb-4 pl-5">
            <DialogTitle variant="setting">{t("links.edit")}</DialogTitle>
            <DialogDescription>{t("links.hint")}</DialogDescription>
          </div>
          {open && <LinkList links={links} change={change} close={() => setOpen(false)} />}
        </DialogContent>
      </Dialog>
    </>
  );
}

function LinkList({ links, change, close }: Required<Props> & { close: () => void }) {
  const { t } = useTranslation("dashboard");
  const { t: tc } = useTranslation();
  const { targets, describe } = useLinkCatalog();
  const { width, mounted, containerRef } = useContainerWidth({ measureBeforeMount: true });
  const [editing, setEditing] = useState<string>();
  const [custom, setCustom] = useState(false);
  const [href, setHref] = useState("");
  const [label, setLabel] = useState("");
  const [error, setError] = useState(false);
  const [ids, setIds] = useState(() => links.map((_, i) => String(i)));
  const edit = (id?: string) => {
    const link = links[ids.indexOf(id ?? "")];
    setEditing(id);
    setCustom(!targets.some((target) => target.href === link?.href && describe(target).allowed));
    setHref(link?.href ?? "");
    setLabel(link?.label ?? "");
    setError(false);
  };
  const selected = ids.indexOf(editing ?? "");
  const reorder = (order: string[]) => {
    const next = order.map((id) => links[ids.indexOf(id)]!);
    setIds(order);
    change(next);
  };
  const address = normalize(href);

  return (
    <>
      <div className="min-h-0 flex-1 overflow-y-auto overscroll-contain px-4 pb-4">
        <div ref={containerRef}>
          {mounted && (
            <GridLayout
              width={width}
              gridConfig={{ cols: 1, rowHeight: 62, margin: [0, 8], containerPadding: [0, 0] }}
              layout={ids.map((i, y) => ({ i, x: 0, y, w: 1, h: 1 }))}
              resizeConfig={{ enabled: false }}
              dragConfig={{ handle: "[data-link-grip]", allowMobileScroll: true }}
              onDragStop={(cells) => reorder(cells.toSorted((a, b) => a.y - b.y).map((c) => c.i))}
            >
              {links.map((link, index) => {
                const { title, icon } = describe(link);
                return (
                  <div
                    key={ids[index]}
                    className="flex items-center gap-1 rounded-xl border bg-card px-2 has-aria-pressed:border-control has-aria-pressed:bg-highlight"
                  >
                    <button
                      type="button"
                      className="grid size-9 shrink-0 cursor-grab touch-none place-items-center rounded-lg hover:bg-wash active:cursor-grabbing"
                      data-link-grip=""
                      aria-label={t("links.move", { name: title })}
                      onKeyDown={(e) => {
                        if (e.key !== "ArrowUp" && e.key !== "ArrowDown") return;
                        e.preventDefault();
                        const target = index + (e.key === "ArrowUp" ? -1 : 1);
                        if (!ids[target]) return;
                        const order = ids.slice();
                        order.splice(target, 0, ...order.splice(index, 1));
                        reorder(order);
                      }}
                    >
                      <GripVerticalIcon className="size-5" />
                    </button>
                    <button
                      type="button"
                      className="flex min-w-0 flex-1 items-center gap-3 text-left"
                      aria-pressed={selected === index}
                      onClick={() => edit(ids[index])}
                    >
                      {icon}
                      <span className="min-w-0 flex-1">
                        <strong className="block truncate">{title}</strong>
                        <span className="block truncate text-caption text-muted-foreground">
                          {link.href}
                        </span>
                      </span>
                      <PencilIcon className="size-4 shrink-0" />
                    </button>
                    <Button
                      size="icon-sm"
                      variant="ghost-muted"
                      disabled={links.length === 1}
                      aria-label={t("links.remove", { name: title })}
                      onClick={() => {
                        if (index === selected) edit();
                        reorder(ids.filter((id) => id !== ids[index]));
                      }}
                    >
                      <XIcon />
                    </Button>
                  </div>
                );
              })}
            </GridLayout>
          )}
        </div>
        {!editing && links.length < 20 && (
          <div className="mt-4">
            <Button variant="outline" size="sm" onClick={() => edit("new")}>
              <PlusIcon />
              {t("links.add")}
            </Button>
          </div>
        )}
      </div>
      {editing ? (
        <form
          className="max-h-2/3 space-y-3 overflow-y-auto bg-wash p-panel"
          onSubmit={(event) => {
            event.preventDefault();
            if (!address) {
              setError(true);
              return;
            }
            const next: DashboardLink = {
              href: address,
              ...(label.trim() ? { label: label.trim() } : {}),
            };
            if (selected < 0) {
              setIds([...ids, String(Math.max(...ids.map(Number)) + 1)]);
              change([...links, next]);
            } else change(links.map((link, i) => (i === selected ? next : link)));
            edit();
          }}
        >
          <label className="grid gap-1 text-sm font-bold">
            {t("links.destination")}
            <NativeSelect
              value={custom ? "" : href}
              onChange={(event) => {
                setCustom(!event.target.value);
                setHref(event.target.value);
                setError(false);
              }}
            >
              <option value="">{t("links.custom")}</option>
              {targets.map((target) => {
                const option = describe(target);
                return (
                  option.allowed && (
                    <option key={target.href} value={target.href}>
                      {option.title}
                    </option>
                  )
                );
              })}
            </NativeSelect>
          </label>
          {custom && (
            <label className="grid gap-1 text-sm font-bold">
              {t("links.url")}
              <Input
                value={href}
                maxLength={2048}
                placeholder="https://example.com"
                onChange={(e) => {
                  setHref(e.target.value);
                  setError(false);
                }}
              />
            </label>
          )}
          {error && (
            <p role="alert" className="text-sm text-destructive">
              {t("links.invalid")}
            </p>
          )}
          <label className="grid gap-1 text-sm font-bold">
            {t("links.name")}
            <Input
              value={label}
              maxLength={80}
              placeholder={address ? describe({ href: address }).title : t("links.optional")}
              onChange={(e) => setLabel(e.target.value)}
            />
          </label>
          <div className="flex justify-end gap-2">
            <Button type="button" variant="ghost" onClick={() => edit()}>
              {tc("actions.cancel")}
            </Button>
            <Button type="submit" variant="secondary">
              {selected < 0 ? t("links.add") : t("links.apply")}
            </Button>
          </div>
        </form>
      ) : (
        <div className="flex justify-end bg-wash p-panel">
          <Button variant="secondary" onClick={close}>
            {t("links.done")}
          </Button>
        </div>
      )}
    </>
  );
}
