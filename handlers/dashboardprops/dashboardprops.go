package dashboardprops

import (
	"context"
	"net/url"
	"slices"

	"go.laravel.com/inertia"

	"app/actions"
	"app/events"
	"app/models"
)

type panelProp struct {
	name string
	load func(ctx context.Context, accountID int64) (any, error)
}

var panelProps = map[models.DashboardPanel]panelProp{
	models.PanelVATTurnover:               {"vatTurnover", func(ctx context.Context, id int64) (any, error) { return actions.DashboardTurnoverOf(ctx, id) }},
	models.PanelUnpaidInvoicesAndExpenses: {"unpaid", func(ctx context.Context, id int64) (any, error) { return actions.UnpaidOverviewOf(ctx, id) }},
	models.PanelTaxOverview:               {"taxOverview", func(ctx context.Context, id int64) (any, error) { return actions.TaxOverviewOf(ctx, id) }},
	models.PanelBankAccountBalances:       {"bankBalances", func(ctx context.Context, id int64) (any, error) { return actions.BankBalancesOf(ctx, id) }},
	models.PanelDrafts:                    {"recentDrafts", func(ctx context.Context, id int64) (any, error) { return actions.RecentDraftsOf(ctx, id) }},
	models.PanelLatestInvoices:            {"latestInvoices", func(ctx context.Context, id int64) (any, error) { return actions.LatestInvoicesOf(ctx, id) }},
	models.PanelExpectedCashflow:          {"cashflow", func(ctx context.Context, id int64) (any, error) { return actions.CashflowForecastOf(ctx, id) }},
	models.PanelTodos:                     {"todoCounts", func(ctx context.Context, id int64) (any, error) { return actions.TodoCountsOf(ctx, id) }},
}

func Snapshot(ctx context.Context) (inertia.Props, error) {
	props, err := propsOf(ctx, nil, func(load inertia.Func) *inertia.Prop {
		return inertia.Defer(load, "workspace")
	})
	delete(props, "panelPreview")
	return props, err
}

func Live(ctx context.Context, query url.Values) (inertia.Props, error) {
	changed := events.AccountChanged{AccountID: models.CurrentAccountID(ctx)}
	return propsOf(ctx, query, func(load inertia.Func) *inertia.Prop {
		return inertia.Defer(load).Live(changed)
	})
}

func propsOf(ctx context.Context, query url.Values, panelData func(inertia.Func) *inertia.Prop) (inertia.Props, error) {
	accountID := models.CurrentAccountID(ctx)
	stored, err := actions.DashboardLayoutOf(ctx)
	if err != nil {
		return nil, err
	}
	capabilities := actions.CurrentCapabilities(ctx)
	panels := actions.DashboardPanelsOf(ctx)
	sizes := make(map[models.DashboardPanel]models.WidgetSizes, len(panels))
	for _, panel := range panels {
		sizes[panel] = panel.Sizes()
	}
	layout := stored.Visible(panels)
	defaults := actions.DashboardLayout{Widgets: actions.DefaultDashboardLayout}.Visible(panels)
	if len(layout.Widgets) == 0 {
		layout = defaults
	}
	props := inertia.Props{
		"layout": layout, "periods": models.ReportPeriods,
		"widgetSizes": sizes, "panelOptions": panels, "chartVariants": models.DashboardCharts, "goalYear": models.Today(ctx).Year + 1,
	}

	variants := layout.ChartVariants()
	props["defaultWidgets"] = defaults.Widgets
	preview := inertia.Props{}
	props["panelPreview"] = preview
	register := func(name string, visible bool, load inertia.Func) {
		if visible {
			props[name] = panelData(load)
		} else {
			preview[name] = inertia.Optional(load)
		}
	}
	if slices.Contains(panels, models.PanelChart) {
		for _, variant := range models.DashboardCharts {
			period := models.ReportPeriod(query.Get(string(variant)))
			register("chart_"+string(variant), slices.Contains(variants, variant), func(ctx context.Context) (any, error) {
				return actions.DashboardChartOf(ctx, accountID, variant, period)
			})
		}
	}
	for _, panel := range panels {
		p, ok := panelProps[panel]
		if !ok {
			continue
		}
		load := func(ctx context.Context) (any, error) { return p.load(ctx, accountID) }
		if panel == models.PanelDrafts && !layout.Custom {
			props[p.name] = inertia.Lazy(load).Live(events.AccountChanged{AccountID: accountID})
			continue
		}
		register(p.name, layout.Has(panel), load)
	}
	if member, ok := models.CurrentMembership(ctx); ok && member.CanView(models.SectionReports) && actions.SupportsAnnualTurnover(ctx) {
		props["annualTurnover"] = inertia.Lazy(func(ctx context.Context) (any, error) {
			return actions.AnnualTurnover(ctx, accountID, models.Today(ctx).Year)
		}).Live(events.AccountChanged{AccountID: accountID})
	}
	if capabilities.Fiscalization == actions.FiscalizationEET {
		props["eetCertificate"] = func(ctx context.Context) (*actions.EetCertificateWarning, error) {
			return actions.EetCertificateWarningOf(ctx, accountID)
		}
	}
	return props, nil
}
