import { isZero } from "@/lib/amount";
import { DashboardChart } from "@/types/dashboard";
import { t } from "@/i18n";
import type { DashboardWidget } from "@/types/dashboard";
import { DashboardPanel } from "@/types/dashboard";

export const widgetValue = (w: DashboardWidget) =>
  w.content === DashboardPanel.Chart
    ? `${w.content}#${w.variant ?? DashboardChart.IssuedOn}`
    : w.content;

export type PanelChoice = { value: string; label: string; widget: DashboardWidget };

export const panelChoices = (panels: DashboardPanel[], variants: DashboardChart[]): PanelChoice[] =>
  panels.flatMap<PanelChoice>((content) =>
    content === DashboardPanel.Chart
      ? variants.map((variant) => {
          const widget = { content, variant };
          return {
            value: widgetValue(widget),
            label: t(`dashboard:panels.chart.${variant}`),
            widget,
          };
        })
      : [{ value: content, label: t(`dashboard:panels.${content}`), widget: { content } }],
  );

export const isNegative = (amount: string) => amount.startsWith("-") && !isZero(amount);

export { isZero } from "@/lib/amount";
