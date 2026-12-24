import { isZero } from "@/lib/amount";
import { useEffect, useId, useState } from "react";
import { useTranslation } from "react-i18next";

import { ChartTooltip } from "@/components/common/chart-tooltip";
import type { ChartTooltipRow } from "@/components/common/chart-tooltip";
import { useLocalCurrency } from "@/features/navigation/lib/shell-props";
import { money, number } from "@/lib/format";

type Amount = number | string;

type Bucket = {
  label: string;
  title?: string;
  disabled?: boolean;
  income: Amount;
  expenses?: Amount;
  profit?: Amount;
  unpaid?: Amount;
};

type Plotted = {
  income: number;
  expenses: number;
  profit: number;
  unpaid: number;
};

const plotted = (d: Bucket): Plotted => ({
  income: Number(d.income),
  expenses: Number(d.expenses ?? 0),
  profit: Number(d.profit ?? 0),
  unpaid: Number(d.unpaid ?? 0),
});

const niceMax = (v: number) => {
  if (v <= 0) return 200_000;
  const pow = 10 ** Math.floor(Math.log10(v));
  const step = [0.25, 0.5, 1, 2, 2.5, 5, 10].find((s) => s * pow * 4 >= v) ?? 10;
  return step * pow * 4;
};

type SeriesNames = { income?: string | null; expenses?: string | null; profit?: string };

export function IncomeChart({
  data,
  showProfit = true,
  height = 220,
  series,
  selected,
  onSelect,
  currency,
}: {
  data: Bucket[];
  showProfit?: boolean;
  height?: number | "auto";
  series?: SeriesNames;
  selected?: number;
  onSelect?: (index: number) => void;
  currency?: string;
}) {
  const localCurrency = useLocalCurrency();
  const { t } = useTranslation("dashboard");
  const [active, setActive] = useState<number | null>(null);
  const [band, setBand] = useState<SVGRectElement | null>(null);
  const [box, setBox] = useState<HTMLDivElement | null>(null);
  const [availableHeight, setAvailableHeight] = useState(160);
  const [width, setWidth] = useState(1000);
  useEffect(() => {
    if (!box) return;
    const observer = new ResizeObserver(([entry]) => {
      if (!entry) return;
      if (height === "auto") setAvailableHeight(Math.round(entry.contentRect.height));
      if (entry.contentRect.width) setWidth(Math.round(entry.contentRect.width));
    });
    observer.observe(box);
    return () => observer.disconnect();
  }, [box, height]);

  const pattern = useId();
  const narrow = width < 500 && data.length > 7 && (height !== "auto" || availableHeight >= 160);
  const W = width;
  const H = height === "auto" ? availableHeight : narrow ? Math.max(height, 300) : height;

  const bottom = narrow ? 62 : 34;
  const top = 10;
  const plotH = H - top - bottom;
  const points = data.map(plotted);
  const hasExpenses = points.some((d) => d.expenses !== 0);
  const values = points.flatMap((d) => [d.income, d.expenses, ...(showProfit ? [d.profit] : [])]);
  const lowest = Math.min(0, ...values);
  const step = niceMax(Math.max(0, ...values) - lowest) / 4;
  const min = Math.floor(lowest / step) * step;
  const max = Math.max(min + step * 4, Math.ceil(Math.max(0, ...values) / step) * step);
  const ticks = Array.from(
    { length: Math.round((max - min) / step) + 1 },
    (_, i) => min + step * i,
  );
  const left = Math.max(44, ...ticks.map((tick) => number(tick, 4).length * 8 + 10));
  const slot = Math.max(1, W - left) / Math.max(data.length, 1);
  const labelStep = Math.ceil((narrow ? 24 : 40) / slot);
  const labelLength = narrow ? 6 : Math.max(4, Math.floor((slot - 4) / 9));
  const label = (value: string) =>
    value.length > labelLength ? value.slice(0, labelLength - 1) + "…" : value;
  const tickStep = Math.ceil((18 * (ticks.length - 1)) / Math.max(1, plotH));
  const barW = Math.min(48, slot * (hasExpenses ? 0.29 : 0.48));
  const y = (v: number) => top + ((max - v) / (max - min)) * plotH;
  const cx = (i: number) => left + slot * (i + 0.5);
  const profitPath = points
    .map((point, i) => {
      const prev = points[i - 1];
      if (!prev) return `M${cx(i)} ${y(point.profit)}`;
      const mid = cx(i) - slot / 2;
      return `C${mid} ${y(prev.profit)} ${mid} ${y(point.profit)} ${cx(i)} ${y(point.profit)}`;
    })
    .join(" ");
  const bar = (x: number, value: number) => {
    const base = y(0);
    const end = y(value);
    const r = Math.min(6, barW / 2, Math.abs(end - base));
    const corner = end + Math.sign(value) * r;
    return `M${x} ${base}V${corner}Q${x} ${end} ${x + r} ${end}H${x + barW - r}Q${x + barW} ${end} ${x + barW} ${corner}V${base}Z`;
  };

  const names = {
    income: series?.income === undefined ? t("chart.invoices") : series.income,
    expenses:
      series?.expenses === undefined
        ? data.some((d) => d.expenses !== undefined)
          ? t("chart.expenses")
          : null
        : series.expenses,
    profit: showProfit ? (series?.profit ?? t("chart.total")) : null,
  };
  const hovered = active === null ? undefined : data[active];
  const rows: ChartTooltipRow[] = hovered
    ? [
        ...(names.income !== null
          ? [
              {
                label: names.income,
                value: money(hovered.income, currency ?? localCurrency),
                color: "var(--chart-1)",
              },
            ]
          : []),
        ...(hovered.unpaid !== undefined && !isZero(String(hovered.unpaid))
          ? [
              {
                label: t("chart.unpaidRow"),
                value: money(hovered.unpaid, currency ?? localCurrency),
              },
            ]
          : []),
        ...(names.expenses !== null
          ? [
              {
                label: names.expenses,
                value: money(hovered.expenses ?? 0, currency ?? localCurrency),
                color: "var(--chart-2)",
              },
            ]
          : []),
        ...(names.profit !== null
          ? [
              {
                label: names.profit,
                value: money(hovered.profit ?? 0, currency ?? localCurrency),
                color: "var(--chart-3)",
                total: true,
              },
            ]
          : []),
      ]
    : [];

  return (
    <div ref={setBox} className={height === "auto" ? "w-full min-h-24 flex-1" : "w-full"}>
      <ChartTooltip
        anchor={band}
        data={hovered ? { title: hovered.title ?? hovered.label, rows } : null}
      />
      <svg
        onPointerLeave={() => setActive(null)}
        viewBox={`0 0 ${W} ${H}`}
        width={W}
        height={height === "auto" ? "100%" : H}
        className="block max-w-full"
        role={onSelect ? "group" : "img"}
        aria-label={t("chart.ariaLabel")}
      >
        <defs>
          <pattern
            id={pattern}
            patternUnits="userSpaceOnUse"
            width="6"
            height="6"
            patternTransform="rotate(35)"
          >
            <path d="M1 0v6" stroke="var(--card)" strokeWidth="2" />
          </pattern>
        </defs>
        {ticks.map((tick, i) => (
          <g key={tick}>
            <line
              x1={left}
              x2={W}
              y1={y(tick)}
              y2={y(tick)}
              stroke="var(--chart-grid)"
              strokeDasharray={tick === 0 ? undefined : "4 4"}
            />
            {i % tickStep === 0 && (
              <text
                x={left - 8}
                y={y(tick) + 4}
                textAnchor="end"
                fontSize="var(--text-caption)"
                fill="var(--muted-foreground)"
              >
                {number(tick, 4)}
              </text>
            )}
          </g>
        ))}
        {active !== null && (
          <rect
            ref={setBand}
            data-testid="chart-crosshair"
            x={left + slot * active}
            y={top}
            width={slot}
            height={plotH}
            fill="var(--chart-band)"
            rx="6"
          />
        )}
        {points.map((d, i) => (
          <g key={data[i]!.label + i}>
            <path
              d={bar(cx(i) - (hasExpenses ? barW + 2 : barW / 2), d.income)}
              fill={
                selected === undefined || selected === i ? "var(--chart-1)" : "var(--chart-1-muted)"
              }
              stroke={d.income !== 0 ? "var(--chart-3)" : "none"}
              strokeWidth="1.25"
            />
            {!!d.unpaid && (
              <rect
                x={cx(i) - (hasExpenses ? barW + 2 : barW / 2)}
                y={Math.min(y(d.income), y(d.income - d.unpaid))}
                width={barW}
                height={Math.abs(y(d.income - d.unpaid) - y(d.income))}
                fill={`url(#${pattern})`}
              />
            )}
            {hasExpenses && (
              <path
                d={bar(cx(i) + 2, d.expenses)}
                fill="var(--chart-2)"
                stroke={d.expenses !== 0 ? "var(--chart-3)" : "none"}
                strokeWidth="1.25"
              />
            )}
            {(i - (selected ?? 0)) % labelStep === 0 && (
              <text
                x={cx(i)}
                y={narrow ? top + plotH + 14 : H - 8}
                textAnchor={narrow || labelStep > 1 ? "end" : "middle"}
                transform={narrow ? `rotate(-40 ${cx(i)} ${top + plotH + 14})` : undefined}
                fontSize="var(--text-caption)"
                fontWeight={selected === i ? 700 : 500}
                fill={selected === i ? "var(--primary)" : "var(--muted-foreground)"}
              >
                {label(data[i]!.label)}
              </text>
            )}
          </g>
        ))}
        {showProfit && (
          <g>
            <path d={profitPath} fill="none" stroke="var(--chart-3)" strokeWidth="2.5" />
            {points.map((d, i) => (
              <circle
                key={i}
                cx={cx(i)}
                cy={y(d.profit)}
                r={selected === i ? 5 : 3.5}
                fill="var(--chart-profit-fill)"
                stroke="var(--chart-3)"
                strokeWidth="2.5"
              />
            ))}
          </g>
        )}
        {data.map((d, i) => (
          <rect
            key={`hover-${d.label}-${i}`}
            data-testid="chart-period"
            x={left + slot * i}
            y={top}
            width={slot}
            height={plotH}
            fill="transparent"
            onPointerEnter={() => setActive(i)}
            role={onSelect ? "button" : undefined}
            aria-disabled={d.disabled}
            aria-label={onSelect ? (d.title ?? d.label) : undefined}
            aria-pressed={onSelect && selected !== undefined ? i === selected : undefined}
            tabIndex={onSelect && !d.disabled ? 0 : undefined}
            onFocus={() => setActive(i)}
            onBlur={() => setActive(null)}
            onKeyDown={(event) => {
              if (onSelect && !d.disabled && (event.key === "Enter" || event.key === " ")) {
                event.preventDefault();
                onSelect(i);
              }
            }}
            className={
              onSelect && !d.disabled ? "cursor-pointer focus-visible:outline-2" : undefined
            }
            onClick={() => {
              setActive(i);
              if (!d.disabled) onSelect?.(i);
            }}
          />
        ))}
      </svg>
    </div>
  );
}
