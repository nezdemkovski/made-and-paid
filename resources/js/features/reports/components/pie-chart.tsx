import { useState } from "react";
import type { CSSProperties } from "react";
import { useTranslation } from "react-i18next";

import { ChartTooltip } from "@/components/common/chart-tooltip";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, number } from "@/lib/format";

export type PieSlice = { key: string; label: string; value: string; share: string; color: string };

const point = (a: number, radius: number) => [
  100 + radius * Math.cos(a),
  100 + radius * Math.sin(a),
];

export function PieChart({ slices, label }: { slices: PieSlice[]; label: string }) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("reports");
  const [active, setActive] = useState<{ slice: PieSlice; el: SVGElement } | null>(null);
  const shown = slices.filter((s) => Number(s.value) > 0);
  const sum = shown.reduce((s, x) => s + Number(x.value), 0);
  const hover = (slice: PieSlice) => ({
    "data-testid": "chart-slice",
    onPointerEnter: (e: React.PointerEvent<SVGElement>) =>
      setActive({ slice, el: e.currentTarget }),
    onPointerDown: (e: React.PointerEvent<SVGElement>) => setActive({ slice, el: e.currentTarget }),
  });
  const R = 80;
  const r = 46;
  let angle = -Math.PI / 2;
  return (
    <figure className="flex flex-col items-center gap-3">
      <ChartTooltip
        anchor={active?.el ?? null}
        data={
          active
            ? {
                title: active.slice.label,
                rows: [
                  { label: t("pie.total"), value: money(active.slice.value, localCurrency) },
                  {
                    label: t("pie.share"),
                    value: `${number(active.slice.share, 1)} %`,
                  },
                ],
              }
            : null
        }
      />
      <svg
        viewBox="0 0 200 200"
        className="size-48"
        role="img"
        aria-label={label}
        onPointerLeave={() => setActive(null)}
      >
        {sum === 0 && (
          <circle
            cx="100"
            cy="100"
            r={(R + r) / 2}
            fill="none"
            stroke="var(--chart-grid)"
            strokeWidth={R - r}
          />
        )}
        {shown.length === 1 && (
          <>
            <circle
              cx="100"
              cy="100"
              r={(R + r) / 2}
              fill="none"
              stroke="var(--chart-edge)"
              strokeWidth={R - r + 2}
            />
            <circle
              cx="100"
              cy="100"
              r={(R + r) / 2}
              fill="none"
              stroke={shown[0]!.color}
              strokeWidth={R - r}
              {...hover(shown[0]!)}
            />
          </>
        )}
        {shown.length > 1 &&
          shown.map((s) => {
            const sweep = (Number(s.value) / sum) * Math.PI * 2;
            const radius = active?.slice.key === s.key ? R + 5 : R;
            const [x1, y1] = point(angle, radius);
            const [x2, y2] = point(angle + sweep, radius);
            const [x3, y3] = point(angle + sweep, r);
            const [x4, y4] = point(angle, r);
            const large = sweep > Math.PI ? 1 : 0;
            const d = `M${x1},${y1} A${radius},${radius} 0 ${large} 1 ${x2},${y2} L${x3},${y3} A${r},${r} 0 ${large} 0 ${x4},${y4} Z`;
            angle += sweep;
            return (
              <path
                key={s.key}
                d={d}
                fill={s.color}
                stroke="var(--chart-edge)"
                strokeWidth="1"
                {...hover(s)}
              />
            );
          })}
      </svg>
      <figcaption className="flex flex-wrap justify-center gap-x-4 gap-y-1 text-sm">
        {shown.map((s) => (
          <span key={s.key} className="inline-flex items-center gap-1.5">
            <span
              className="size-2.5 rounded-full border border-chart-edge bg-(--swatch)"
              style={{ "--swatch": s.color } as CSSProperties}
              aria-hidden
            />
            {s.label}
          </span>
        ))}
      </figcaption>
    </figure>
  );
}
