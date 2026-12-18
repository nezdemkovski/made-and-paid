import { createElement, type ReactNode } from "react";
import type { IconComponent } from "@/components/icons";
import type { DashboardWidget, DashboardProps, PanelData, WidgetSize } from "@/types/dashboard";

export type WidgetProps = {
  dashboard: DashboardProps;
  widget: DashboardWidget;
  size: WidgetSize;
  first: boolean;
  currency: string;
};

type Metadata = {
  icon: IconComponent;
  artwork?: (widget: DashboardWidget) => ReactNode;
  frameless?: boolean;
  hideWhenEmpty?: boolean;
};

export type Definition = Metadata & {
  field: (widget: DashboardWidget) => keyof PanelData | undefined;
  render: (props: WidgetProps) => ReactNode;
};

export function panel<K extends keyof PanelData>(
  View: Metadata & {
    (props: { data: NonNullable<PanelData[K]>; size: WidgetSize; currency: string }): ReactNode;
    field: K;
  },
): Definition {
  return {
    icon: View.icon,
    artwork: View.artwork,
    frameless: View.frameless,
    hideWhenEmpty: View.hideWhenEmpty,
    field: () => View.field,
    render({ dashboard, size, currency }) {
      const data = dashboard[View.field];
      return data == null ? null : createElement(View, { data, size, currency });
    },
  };
}
