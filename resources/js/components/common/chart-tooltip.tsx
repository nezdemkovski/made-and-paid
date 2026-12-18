import { useRef } from "react";

import { Tooltip, TooltipContent } from "@/components/ui/tooltip";
import { cn } from "cn";

export type ChartTooltipRow = { label: string; value: string; color?: string; total?: boolean };
export type ChartTooltipData = { title: string; rows: ChartTooltipRow[] };

export function ChartTooltip({
  anchor,
  data,
}: {
  anchor: Element | null;
  data: ChartTooltipData | null;
}) {
  const last = useRef(data);
  if (data) last.current = data;
  const shown = last.current;
  return (
    <Tooltip open={!!anchor && !!data}>
      <TooltipContent
        anchor={anchor}
        side="right"
        sideOffset={6}
        arrow={false}
        className="pointer-events-none block max-w-none"
      >
        {shown && (
          <>
            <div className="mb-1 text-sm font-bold">{shown.title}</div>
            <table className="text-xs md:text-sm">
              <tbody>
                {shown.rows.map((row) => (
                  <tr key={row.label} className={cn(row.total && "border-t")}>
                    <th
                      scope="row"
                      className={cn(
                        "pr-4 text-left whitespace-nowrap",
                        row.total ? "pt-1 font-bold" : "pb-1 font-normal",
                      )}
                    >
                      {row.color && (
                        <span
                          className="mr-1.5 inline-block size-2.5 rounded-sm bg-(--swatch)"
                          style={{ "--swatch": row.color } as React.CSSProperties}
                          aria-hidden
                        />
                      )}
                      {row.label}
                    </th>
                    <td
                      className={cn(
                        "text-right whitespace-nowrap tabular-nums",
                        row.total ? "pt-1 font-bold" : "pb-1",
                      )}
                    >
                      {row.value}
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </>
        )}
      </TooltipContent>
    </Tooltip>
  );
}
