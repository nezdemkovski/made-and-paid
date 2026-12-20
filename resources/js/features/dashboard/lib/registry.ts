import { createElement } from "react";
import { DashboardPanel, type DashboardProps, type DashboardWidget } from "@/types/dashboard";
import { DraftsWidget } from "../components/drafts-widget";
import { panel, type Definition } from "./widget";
import { QuickLinksWidget } from "../components/quick-actions";
import { ChartWidget } from "../components/chart-panel";
import { TaxOverviewWidget } from "@/features/income-tax/components/tax-overview-widget";
import { VatTurnoverWidget } from "@/features/vat-threshold/components/vat-turnover-widget";
import { BankAccountBalancesWidget } from "../components/bank-balances-panel";
import { UnpaidInvoicesAndExpensesWidget } from "../components/unpaid-panel";
import { ExpectedCashflowWidget } from "../components/cashflow-panel";
import { TodosWidget } from "../components/todos-panel";
import { LatestInvoicesWidget } from "../components/latest-invoices-panel";

export const widgetRegistry: Record<DashboardPanel, Definition> = {
  [DashboardPanel.QuickLinks]: {
    ...QuickLinksWidget,
    render: (props) => createElement(QuickLinksWidget, props),
  },
  [DashboardPanel.Chart]: { ...ChartWidget, render: (props) => createElement(ChartWidget, props) },
  [DashboardPanel.TaxOverview]: panel(TaxOverviewWidget),
  [DashboardPanel.VatTurnover]: panel(VatTurnoverWidget),
  [DashboardPanel.BankAccountBalances]: panel(BankAccountBalancesWidget),
  [DashboardPanel.UnpaidInvoicesAndExpenses]: panel(UnpaidInvoicesAndExpensesWidget),
  [DashboardPanel.ExpectedCashflow]: panel(ExpectedCashflowWidget),
  [DashboardPanel.Todos]: panel(TodosWidget),
  [DashboardPanel.Drafts]: panel(DraftsWidget),
  [DashboardPanel.LatestInvoices]: panel(LatestInvoicesWidget),
};

export function visibleDashboard(page: DashboardProps): DashboardProps {
  if (page.layout.custom) return page;
  const widgets = page.layout.widgets.filter((widget) => {
    const definition = widgetRegistry[widget.content];
    if (!definition.hideWhenEmpty) return true;
    const key = definition.field(widget);
    const data = key && page[key];
    return !Array.isArray(data) || data.length > 0;
  });
  if (widgets.length === page.layout.widgets.length) return page;
  return { ...page, layout: { ...page.layout, widgets }, defaultWidgets: widgets };
}

export function previewPath(widget: DashboardWidget, page: DashboardProps) {
  const field = widgetRegistry[widget.content].field(widget);
  return field && page[field] === undefined ? `panelPreview.${field}` : undefined;
}
