package models

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type DashboardPanel string

const (
	PanelDrafts                    DashboardPanel = "drafts"
	PanelVATTurnover               DashboardPanel = "vat_turnover"
	PanelQuickLinks                DashboardPanel = "quick_links"
	PanelChart                     DashboardPanel = "chart"
	PanelUnpaidInvoicesAndExpenses DashboardPanel = "unpaid_invoices_and_expenses"
	PanelTaxOverview               DashboardPanel = "tax_overview"
	PanelBankAccountBalances       DashboardPanel = "bank_account_balances"
	PanelTodos                     DashboardPanel = "todos"
	PanelLatestInvoices            DashboardPanel = "latest_invoices"
	PanelExpectedCashflow          DashboardPanel = "expected_cashflow"
)

var SharedDashboardPanels = []DashboardPanel{
	PanelChart, PanelUnpaidInvoicesAndExpenses, PanelBankAccountBalances, PanelTodos, PanelLatestInvoices, PanelExpectedCashflow, PanelQuickLinks, PanelDrafts,
}

var DashboardPanels = slices.Concat(SharedDashboardPanels, []DashboardPanel{PanelTaxOverview, PanelVATTurnover})

var panelSections = map[DashboardPanel][]Section{
	PanelVATTurnover:               {SectionReports},
	PanelQuickLinks:                {SectionContacts, SectionInvoices, SectionExpenses},
	PanelChart:                     {SectionReports},
	PanelBankAccountBalances:       {SectionReports},
	PanelExpectedCashflow:          {SectionReports},
	PanelTaxOverview:               {SectionReports},
	PanelDrafts:                    {SectionInvoices},
	PanelLatestInvoices:            {SectionInvoices},
	PanelUnpaidInvoicesAndExpenses: {SectionInvoices, SectionExpenses},
}

type DashboardChart string

const (
	ChartIssuedOn              DashboardChart = "issued_on"
	ChartTaxableFulfillmentDue DashboardChart = "taxable_fulfillment_due"
	ChartPaidOn                DashboardChart = "paid_on"
	ChartCashflow              DashboardChart = "cashflow"
	ChartIssuedOnWithUnpaid    DashboardChart = "issued_on_with_unpaid"
)

var DashboardCharts = []DashboardChart{ChartIssuedOn, ChartTaxableFulfillmentDue, ChartPaidOn, ChartCashflow, ChartIssuedOnWithUnpaid}

type WidgetShape struct {
	W          int `json:"w"`
	H          int `json:"h"`
	MobileRows int `json:"mobileRows"`
}

type WidgetSizes struct {
	Small  WidgetShape `json:"small"`
	Medium WidgetShape `json:"medium"`
	Large  WidgetShape `json:"large"`
}

func (panel DashboardPanel) Sizes() WidgetSizes {
	small := WidgetShape{W: 1, H: 3, MobileRows: 3}
	medium := WidgetShape{W: 1, H: 6, MobileRows: 6}
	switch panel {
	case PanelQuickLinks:
		strip := WidgetShape{W: 2, H: 1, MobileRows: 2}
		return WidgetSizes{Small: strip, Medium: strip, Large: strip}
	case PanelDrafts, PanelUnpaidInvoicesAndExpenses:
		return WidgetSizes{Small: small, Medium: medium, Large: WidgetShape{W: 2, H: 3, MobileRows: 6}}
	default:
		return WidgetSizes{Small: small, Medium: medium, Large: WidgetShape{W: 2, H: 6, MobileRows: 8}}
	}
}

func (sizes WidgetSizes) Allows(cell *DashboardCell) bool {
	if cell == nil {
		return true
	}
	for _, shape := range []WidgetShape{sizes.Small, sizes.Medium, sizes.Large} {
		if shape.W == cell.W && shape.H == cell.H {
			return true
		}
	}
	return false
}

type DashboardCell struct {
	X int `json:"x"`
	Y int `json:"y"`
	W int `json:"w"`
	H int `json:"h"`
}

func (c *DashboardCell) Rules() validation.Rules {
	lastColumn := 1
	if c.W == 2 {
		lastColumn = 0
	}
	return validation.For(c,
		rule.Field(&c.X, rule.Between(0, lastColumn)),
		rule.Field(&c.Y, rule.Between(0, 120)),
		rule.Field(&c.W, rule.Between(1, 2)),
		rule.Field(&c.H, rule.Between(1, 6)),
	)
}

type DashboardLink struct {
	Href  string `json:"href"`
	Label string `json:"label,omitempty"`
}

func (l *DashboardLink) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.Label, rule.Max(80)),
		rule.Field(&l.Href, rule.Required, rule.Max(2048), rule.Func(validDashboardLink)),
	)
}

func validDashboardLink(_ context.Context, field validation.Field) error {
	href := field.String()
	u, err := url.Parse(href)
	if err == nil && !strings.Contains(href, "\\") {
		if strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "//") {
			return nil
		}
		if (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil {
			return nil
		}
	}
	return field.Fail("Use an app path or an HTTP or HTTPS address.")
}
