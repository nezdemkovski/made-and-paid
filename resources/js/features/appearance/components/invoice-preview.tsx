import { FormMethod } from "@/types/shared";
import { useEffect, useLayoutEffect, useRef, useState } from "react";
import type { CSSProperties } from "react";
import { http } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import {
  Maximize2Icon,
  Minimize2Icon,
  ZoomInIcon,
  ZoomOutIcon,
  ScanIcon,
} from "@/components/icons";
import { Button } from "@/components/ui/button";
import { Spinner } from "@/components/ui/spinner";
import { useDebounced } from "@/lib/use-debounced";

const paperWidth = 794;
const paperHeight = 1123;

export function InvoicePreview({
  input,
  images,
  theme,
}: {
  input: object;
  images: string;
  theme: string;
}) {
  const { t } = useTranslation("settings");
  const { t: common } = useTranslation();
  const body = useDebounced(JSON.stringify(input), 180);
  const [html, setHtml] = useState("");
  const [failed, setFailed] = useState(false);
  const [busy, setBusy] = useState(true);
  const [attempt, setAttempt] = useState(0);
  const [expanded, setExpanded] = useState(false);
  const [zoom, setZoom] = useState<number | null>(null);
  const [height, setHeight] = useState(paperHeight);
  const [size, setSize] = useState({ width: 0, height: 0 });
  const viewport = useRef<HTMLDivElement>(null);
  const expandButton = useRef<HTMLButtonElement>(null);

  useLayoutEffect(() => {
    const node = viewport.current;
    if (!node) return;
    const observer = new ResizeObserver(([entry]) => {
      if (entry) setSize({ width: entry.contentRect.width, height: entry.contentRect.height });
    });
    observer.observe(node);
    return () => observer.disconnect();
  }, []);

  useEffect(() => {
    const controller = new AbortController();
    setFailed(false);
    setBusy(true);
    http
      .getClient()
      .request({
        method: FormMethod.Post,
        url: "/settings/appearance/preview",
        data: body,
        headers: { "Content-Type": "application/json", Accept: "text/html" },
        signal: controller.signal,
      })
      .then((result) => {
        if (!controller.signal.aborted) setHtml(result.data);
      })
      .catch(() => {
        if (!controller.signal.aborted) setFailed(true);
      })
      .finally(() => {
        if (!controller.signal.aborted) setBusy(false);
      });
    return () => controller.abort();
  }, [body, images, attempt]);

  const compact = size.height < 280 && !expanded;
  const fit = Math.min(size.width / paperWidth, compact ? 1 : size.height / height, 1);
  const scale = Math.max(zoom ?? fit, fit);
  const toggle = () => {
    setExpanded((open) => !open);
    setZoom(null);
    viewport.current?.scrollTo(0, 0);
    expandButton.current?.focus();
  };
  return (
    <section
      aria-label={t("appearance.preview")}
      className="invoice-proof"
      data-expanded={expanded}
      onKeyDown={(e) => {
        if (expanded && e.key === "Escape") {
          e.preventDefault();
          e.stopPropagation();
          toggle();
        }
      }}
    >
      <div className="flex items-center justify-between gap-1 px-3 pt-2 md:px-5 md:pt-4">
        <span className="flex min-w-0 items-center gap-2 font-semibold">
          {busy ? (
            <Spinner />
          ) : (
            <span className="size-2.5 shrink-0 rounded-full border border-ink bg-mint" />
          )}
          <span className="truncate">{theme}</span>
          <span className="hidden text-sm font-medium text-muted-foreground lg:inline">· A4</span>
        </span>
        <div className="flex items-center gap-0.5 rounded-xl border border-control bg-card p-0.5 shadow-lip">
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            aria-label={t("proof.shrink")}
            disabled={scale <= fit}
            onClick={() => setZoom(Math.max(fit, scale - 0.2))}
          >
            <ZoomOutIcon />
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            title={t("proof.fit")}
            aria-label={t("proof.fit")}
            onClick={() => {
              setZoom(null);
              viewport.current?.scrollTo(0, 0);
            }}
          >
            <ScanIcon />
            <span className="hidden font-mono tabular-nums sm:inline">
              {Math.round(scale * 100)}%
            </span>
          </Button>
          <Button
            type="button"
            variant="ghost"
            size="icon-sm"
            aria-label={t("proof.grow")}
            disabled={scale >= 1.6}
            onClick={() => setZoom(Math.min(1.6, scale + 0.2))}
          >
            <ZoomInIcon />
          </Button>
          <Button
            ref={expandButton}
            type="button"
            variant="ghost"
            size="icon-sm"
            aria-label={expanded ? t("proof.edit") : t("proof.expand")}
            aria-pressed={expanded}
            onClick={toggle}
          >
            {expanded ? <Minimize2Icon /> : <Maximize2Icon />}
          </Button>
        </div>
      </div>
      <div
        ref={viewport}
        className="relative min-h-0 flex-1 overflow-auto overscroll-contain p-3 md:p-5"
        aria-busy={busy}
      >
        {failed ? (
          <div
            role="alert"
            className="mx-auto flex max-w-sm flex-col items-center gap-3 rounded-xl border bg-card p-4 text-center text-sm"
          >
            {t("proof.error")}
            <Button type="button" variant="outline" onClick={() => setAttempt((a) => a + 1)}>
              {common("actions.retry")}
            </Button>
          </div>
        ) : (
          <div
            className="relative mx-auto h-(--scaled-height) w-(--scaled-width) overflow-hidden bg-white shadow-lg ring-1 ring-ink/20"
            style={
              {
                "--scaled-width": `${paperWidth * scale}px`,
                "--scaled-height": `${height * scale}px`,
                "--zoom": scale,
              } as CSSProperties
            }
          >
            {html && (
              <iframe
                title={t("appearance.preview")}
                srcDoc={html}
                sandbox="allow-same-origin"
                tabIndex={-1}
                onLoad={async (e) => {
                  const frame = e.currentTarget;
                  const doc = frame.contentDocument;
                  if (!doc) return;
                  await doc.fonts.ready;
                  if (frame.contentDocument !== doc) return;
                  frame.height = String(paperHeight);
                  const nextHeight = Math.max(paperHeight, doc.body.scrollHeight);
                  frame.height = String(nextHeight);
                  setHeight(nextHeight);
                }}
                width={paperWidth}
                height={height}
                className="pointer-events-none absolute top-0 left-0 max-w-none origin-top-left scale-(--zoom) border-0 bg-white"
              />
            )}
          </div>
        )}
      </div>
    </section>
  );
}
