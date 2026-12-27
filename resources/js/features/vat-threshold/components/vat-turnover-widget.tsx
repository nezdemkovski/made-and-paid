import { Link } from "@inertiajs/react";
import { useTranslation } from "react-i18next";
import { WidgetFrame } from "@/features/dashboard/components/widget-frame";
import { WidgetSize } from "@/types/dashboard";
import { ArrowUpRightIcon, ReceiptIcon } from "@/components/icons";
import { useToday } from "@/features/navigation/lib/shell-props";
import { money, number } from "@/lib/format";
import type { Turnover } from "@/types/reports";
import { cn } from "cn";

export function Gauge({ share, exceeded }: Pick<Turnover, "share" | "exceeded">) {
  const angle = Math.max(0, Math.min(100, Number(share))) * 1.8;
  return (
    <div className="relative w-full max-w-48 text-ink in-data-[size=small]:w-24 in-data-[size=small]:shrink-0 @md/slot:max-w-64 @3xl/slot:max-w-88">
      <svg
        viewBox="0 0 240 145"
        aria-hidden
        fill="none"
        stroke="currentColor"
        strokeWidth="3"
        strokeLinejoin="round"
      >
        <path d="M10 116a110 110 0 0 1 220 0Z" fill="currentColor" transform="translate(0 4)" />
        <path d="M10 116a110 110 0 0 1 220 0Z" className="fill-paper" />
        <path d="M19 116a101 101 0 0 1 202 0H19Z" className="fill-gold" />
        <path
          d="M31.5 116a88.5 88.5 0 0 1 177 0"
          pathLength="180"
          strokeDasharray={`${angle} 180`}
          strokeWidth="22"
          className={exceeded ? "stroke-vermilion" : "stroke-mint"}
        />
        <path d="M44 116a76 76 0 0 1 152 0Z" className="fill-paper" />
        {Array.from({ length: 19 }, (_, i) => (
          <path
            key={i}
            d={i % 3 ? "M23 116h6" : "M23 116h12"}
            strokeLinecap="round"
            transform={`rotate(${i * 10} 120 116)`}
          />
        ))}
        <path
          d="M120 105 27 116 120 127Z"
          className="fill-vermilion"
          transform={`rotate(${angle} 120 116)`}
        />
        <circle cx="120" cy="116" r="13" className="fill-gold" />
        <circle cx="120" cy="116" r="4" fill="currentColor" />
      </svg>
      <strong
        className={cn(
          "absolute left-1/2 top-full -translate-x-1/2 -translate-y-1/2 whitespace-nowrap rounded-full border-2 border-ink px-3 py-0.5 font-heading text-base tabular-nums in-data-[size=small]:px-2 in-data-[size=small]:text-caption @3xl/slot:text-xl",
          exceeded ? "bg-peach" : "bg-gold",
        )}
      >
        {exceeded ? "> " : ""}
        {number(share)}%
      </strong>
    </div>
  );
}

export function VatTurnoverWidget({
  data,
  currency,
  size,
}: {
  data: Turnover;
  currency: string;
  size: WidgetSize;
}) {
  const { t } = useTranslation("dashboard");
  const { t: reports } = useTranslation("reports");
  const year = useToday().slice(0, 4);
  const small = size === WidgetSize.Small;
  const href = `/reports/vat-threshold?year=${year}`;
  const title =
    (data.unreviewed_count > 0 ? reports("vat.estimateTitle") : t("panels.vat_turnover")) +
    " ·\u00a0" +
    year;
  const amount = (
    <Link
      href={href}
      className="font-heading text-2xl font-bold leading-tight tracking-tight tabular-nums text-foreground wrap-anywhere in-data-[size=medium]:text-3xl in-data-[size=large]:text-hero"
    >
      {money(data.amount, currency)}
      {data.adjustment && (
        <span className="block text-caption font-normal text-muted-foreground">
          {reports("vat.adjustment")} · {money(data.adjustment.amount, currency)}
        </span>
      )}
    </Link>
  );
  const gauge = <Gauge share={data.share} exceeded={data.exceeded} />;
  return (
    <WidgetFrame
      title={title}
      size={size}
      icon={ReceiptIcon}
      action={
        <Link href={href} aria-label={title} className="shrink-0">
          <ArrowUpRightIcon className="size-6" />
        </Link>
      }
    >
      {small ? (
        <div className="flex flex-1 items-center justify-between gap-3">
          <div className="grid gap-1">
            {amount}
            <span className="text-body text-muted-foreground">
              {reports("vat.limitLabel")}{" "}
              <b className="whitespace-nowrap">{money(data.limit, currency)}</b>
            </span>
          </div>
          {gauge}
        </div>
      ) : (
        <div className="grid flex-1 content-center items-center gap-6 @3xl/slot:grid-cols-2 @3xl/slot:gap-10">
          <div className="flex flex-col items-center gap-6">
            {gauge}
            {amount}
          </div>
          <dl className="grid gap-3 @3xl/slot:gap-6">
            {(
              [
                ["limitLabel", data.limit, "bg-gold"],
                ["hardLimitLabel", data.hard_limit, "bg-vermilion"],
              ] as const
            ).map(([label, value, color]) => (
              <div
                key={label}
                className="flex flex-col items-start gap-x-4 gap-y-0.5 @md/slot:flex-row @md/slot:items-center @md/slot:justify-between @3xl/slot:flex-col @3xl/slot:items-start"
              >
                <dt className="flex items-center gap-2 text-body @3xl/slot:text-base">
                  <span className={cn("size-3 rounded-full border border-ink", color)} />
                  {reports(`vat.${label}`)}
                </dt>
                <dd className="pl-5 text-base font-bold tabular-nums @md/slot:pl-0 @3xl/slot:pl-5 @3xl/slot:font-heading @3xl/slot:text-2xl">
                  {money(value, currency)}
                </dd>
              </div>
            ))}
            {size === WidgetSize.Large && (
              <div className="flex flex-wrap justify-between gap-1 border-t border-dashed pt-4 text-body">
                <dt>{reports("vat.total")}</dt>
                <dd className="font-bold tabular-nums">{money(data.total, currency)}</dd>
              </div>
            )}
          </dl>
        </div>
      )}
    </WidgetFrame>
  );
}
VatTurnoverWidget.field = "vatTurnover" as const;
VatTurnoverWidget.icon = ReceiptIcon;
VatTurnoverWidget.artwork = () => (
  <>
    <path d="M48 62a36 36 0 0 1 72 0Z" className="fill-mint" />
    <path d="M60 62a24 24 0 0 1 48 0Z" className="fill-paper" />
    <path d="M80 61 104 39 88 64Z" className="fill-vermilion" />
    <circle cx="84" cy="62" r="5" className="fill-gold" />
    <path d="M63 74h42" strokeWidth="4" />
  </>
);
