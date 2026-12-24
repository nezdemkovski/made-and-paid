import { useCallback, useState } from "react";
import type { CSSProperties } from "react";
import { useTranslation } from "react-i18next";

import { ChartTooltip } from "@/components/common/chart-tooltip";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, monthName } from "@/lib/format";

type Point = { month: number; plan: string; actual: string };

const niceMax = (v: number) => {
  if (v <= 0) return 100_000;
  const pow = 10 ** Math.floor(Math.log10(v));
  const step = [0.25, 0.5, 1, 2, 2.5, 5, 10].find((s) => s * pow * 4 >= v) ?? 10;
  return step * pow * 4;
};

export function PlanChart({ data, color }: { data: Point[]; color: string }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("reports");
  const [active, setActive] = useState<number | null>(null);
  const [band, setBand] = useState<SVGRectElement | null>(null);
  const hovered = active === null ? undefined : data[active];
  const [W, setWidth] = useState(1000);
  const measure = useCallback((figure: HTMLElement | null) => {
    if (!figure) return;
    const observer = new ResizeObserver(([entry]) => {
      if (entry?.contentRect.width) setWidth(Math.round(entry.contentRect.width));
    });
    observer.observe(figure);
    return () => observer.disconnect();
  }, []);
  const H = 240;
  const top = 10;
  const bottom = 26;
  const plotH = H - top - bottom;
  const plotted = data.map((d) => ({
    month: d.month,
    plan: Number(d.plan),
    actual: Number(d.actual),
  }));
  const max = niceMax(Math.max(...plotted.flatMap((d) => [Math.abs(d.plan), Math.abs(d.actual)])));
  const hasNegative = plotted.some((d) => d.plan < 0 || d.actual < 0);
  const lo = hasNegative ? -max : 0;
  const y = (v: number) => top + plotH - ((v - lo) / (max - lo)) * plotH;
  const ticks = [0, 1, 2, 3, 4].map((i) => lo + ((max - lo) / 4) * i);
  const left = Math.max(80, ...ticks.map((tick) => money(tick, localCurrency).length * 8 + 10));
  const slot = Math.max(1, W - left) / Math.max(data.length, 1);
  const labelStep = Math.ceil(40 / slot);
  const barW = Math.min(30, slot * 0.3);
  const cx = (i: number) => left + slot * i + slot / 2;
  const bar = (v: number) => ({ y: Math.min(y(v), y(0)), height: Math.abs(y(v) - y(0)) });

  return (
    <figure ref={measure} className="min-w-0">
      <ChartTooltip
        anchor={band}
        data={
          hovered
            ? {
                title: monthName(hovered.month),
                rows: [
                  { label: t("goals.actual"), value: money(hovered.actual, localCurrency), color },
                  {
                    label: t("goals.plan"),
                    value: money(hovered.plan, localCurrency),
                    color: "var(--muted-foreground)",
                  },
                ],
              }
            : null
        }
      />
      <svg
        onPointerLeave={() => setActive(null)}
        viewBox={`0 0 ${W} ${H}`}
        className="w-full"
        role="img"
        aria-label={t("goals.chartLabel")}
      >
        {ticks.map((tick) => (
          <g key={tick}>
            <line
              x1={left}
              x2={W}
              y1={y(tick)}
              y2={y(tick)}
              stroke="var(--chart-grid)"
              strokeDasharray="3 3"
            />
            <text
              x={left - 8}
              y={y(tick) + 4}
              textAnchor="end"
              fontSize="var(--text-caption)"
              fill="var(--muted-foreground)"
            >
              {money(tick, localCurrency)}
            </text>
          </g>
        ))}
        {active !== null && (
          <rect
            ref={setBand}
            x={left + slot * active}
            y={top}
            width={slot}
            height={plotH}
            fill="var(--chart-band)"
          />
        )}
        {plotted.map((d, i) => (
          <g key={d.month}>
            <rect x={cx(i) - barW - 2} width={barW} {...bar(d.actual)} fill={color} />
            <rect
              x={cx(i) + 2}
              width={barW}
              {...bar(d.plan)}
              fill="none"
              stroke="var(--muted-foreground)"
              strokeDasharray="4 2"
              strokeWidth="1.5"
            />
            {i % labelStep === 0 && (
              <text
                x={cx(i)}
                y={H - 6}
                textAnchor={labelStep > 1 ? "end" : "middle"}
                fontSize="var(--text-caption)"
                fill="var(--muted-foreground)"
              >
                {monthName(d.month, "short")}
              </text>
            )}
          </g>
        ))}
        {plotted.map((d, i) => (
          <rect
            key={`hover-${d.month}`}
            data-testid="chart-period"
            x={left + slot * i}
            y={top}
            width={slot}
            height={plotH}
            fill="transparent"
            onPointerEnter={() => setActive(i)}
            onPointerDown={() => setActive(i)}
          />
        ))}
      </svg>
      <figcaption className="mt-1 flex justify-center gap-6 text-sm">
        <span className="inline-flex items-center gap-1.5">
          <span
            className="size-3 rounded-sm bg-(--swatch)"
            style={{ "--swatch": color } as CSSProperties}
            aria-hidden
          />
          {t("goals.actual")}
        </span>
        <span className="inline-flex items-center gap-1.5">
          <span
            className="size-3 rounded-sm border border-dashed border-muted-foreground"
            aria-hidden
          />
          {t("goals.plan")}
        </span>
      </figcaption>
    </figure>
  );
}
