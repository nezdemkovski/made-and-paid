package feature_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func dashboardPage(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/dashboard" + query).AssertOK().AssertInertia("Dashboard")
}

func withBalance(t *testing.T, client *laraveltest.Client, name, visibility, amount string) {
	t.Helper()
	a := newBankAccount(client, "CZK")
	onLedger(t, client, http.MethodPatch, a.ID, "", map[string]any{"name": name, "balance_visibility": visibility}, "LEDGER_ACCOUNT_SAVED")
	enterMovement(t, client, a.ID, map[string]any{"paid_on": "2026-11-20", "amount": amount})
}

func TestTheDashboardShowsItsDefaultPanels(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-10-01", "1000", nil)
	partly := sell(t, client, buyer.ID, "2026-12-01", "500", nil)
	onInvoice(t, client, http.MethodPost, partly.ID, "/payments", map[string]any{"paid_on": "2026-12-02", "amount": "200"})
	record(t, client, expenseForm(buyer.ID, map[string]any{"issued_on": "2026-10-20", "due_on": "2026-11-01", "lines": []any{line("Nájem", "1", "300", "0")}}))
	paid := buy(t, client, buyer.ID, "2026-11-20", "50")
	onExpense(t, client, http.MethodPost, paid.ID, "/paid", nil, "EXPENSE_PAID")
	withBalance(t, client, "Běžný", "everyone", "1500.50")
	withBalance(t, client, "Spořicí", "owner", "99")
	withBalance(t, client, "Skrytý", "do_not_record", "7")

	page := dashboardPage(client, "").
		AssertProp("layout.custom", false).
		AssertProp("layout.widgets.3", map[string]any{"content": "chart", "variant": "issued_on"}).
		AssertProp("layout.widgets.1", map[string]any{"content": "unpaid_invoices_and_expenses"}).
		AssertProp("goalYear", 2027).
		AssertDeferred("chart_issued_on", "unpaid", "taxOverview", "bankBalances", "latestInvoices").
		LoadDeferredProps().AssertPropMissing("cashflow").AssertPropMissing("todos")
	page.AssertProp("unpaid.invoices", map[string]any{"unpaid": "1300.00", "unpaid_count": 2, "overdue": "1000.00", "overdue_count": 1}).
		AssertProp("unpaid.expenses", map[string]any{"unpaid": "300.00", "unpaid_count": 1, "overdue": "300.00", "overdue_count": 1}).
		AssertProp("chart_issued_on.variant", "issued_on").AssertProp("chart_issued_on.buckets.0.key", "2026-07").
		AssertProp("chart_issued_on.buckets.3", map[string]any{"key": "2026-10", "income": "1000.00", "expenses": "300.00", "profit": "700.00", "unpaid": "0.00"}).
		AssertProp("chart_issued_on.buckets.5.income", "500.00").
		AssertProp("latestInvoices.0.id", partly.ID).AssertProp("latestInvoices.1.total", "1000.00").
		AssertProp("taxOverview.year", 2026).AssertProp("taxOverview.income", "200.00")
	page.AssertPropCount("bankBalances", 2).
		AssertProp("bankBalances.0.name", "Běžný").AssertProp("bankBalances.0.balance", "1500.50").
		AssertProp("bankBalances.1.name", "Spořicí")

	dashboardPage(client, "?issued_on=quarters").LoadDeferredProps().AssertProp("chart_issued_on.period", "quarters").
		AssertProp("chart_issued_on.buckets.5.key", "2026-Q4").AssertProp("chart_issued_on.buckets.5.income", "1500.00").AssertProp("chart_issued_on.buckets.0.key", "2025-Q3")

	reader := joined(client, account, models.RoleRead)
	dashboardPage(reader, "").LoadDeferredProps().AssertPropCount("bankBalances", 1).AssertProp("bankBalances.0.name", "Běžný")

	dashboardPage(stranger(client), "").LoadDeferredProps().AssertProp("unpaid.invoices.unpaid_count", 0).AssertProp("latestInvoices", []any{}).
		AssertProp("bankBalances", []any{})

	client.TravelTo(time.Date(2026, 12, 31, 23, 30, 0, 0, time.UTC))
	dashboardPage(client, "").AssertProp("goalYear", 2028)
}

func TestTheUnpaidChartCountsOpenInvoicesIssuedWithinItsBucketsAndThePanelAlsoCountsProformas(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-06-30", "900", nil)
	sell(t, client, buyer.ID, "2026-07-01", "400", nil)
	sell(t, client, buyer.ID, "2026-07-15", "800", map[string]any{"document_type": "proforma"})
	partly := sell(t, client, buyer.ID, "2026-12-01", "500", nil)
	onInvoice(t, client, http.MethodPost, partly.ID, "/payments", map[string]any{"paid_on": "2026-12-02", "amount": "200"})
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{
		map[string]any{"content": "chart", "variant": "issued_on_with_unpaid"},
		map[string]any{"content": "unpaid_invoices_and_expenses"},
	}}).AssertRedirect("/dashboard")

	dashboardPage(client, "").LoadDeferredProps().
		AssertProp("unpaid.invoices.unpaid", "2400.00").AssertProp("unpaid.invoices.unpaid_count", 4).
		AssertProp("chart_issued_on_with_unpaid.variant", "issued_on_with_unpaid").
		AssertProp("chart_issued_on_with_unpaid.buckets.0", map[string]any{"key": "2026-07", "income": "400.00", "expenses": "0.00", "profit": "400.00", "unpaid": "400.00"}).
		AssertProp("chart_issued_on_with_unpaid.buckets.5.unpaid", "300.00")
}

func TestTheUnpaidChartCountsOnlyTheIncomeBarAndThePanelShowsCreditNotesAsRefunds(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-11-20", "1000", nil)
	refunded := sell(t, client, buyer.ID, "2026-11-02", "300", nil)
	onInvoice(t, client, http.MethodPost, refunded.ID, "/payments", map[string]any{"paid_on": "2026-11-03", "amount": "300"})
	sell(t, client, buyer.ID, "2026-11-25", "-300", map[string]any{"document_type": "correction", "corrected_invoice_id": refunded.ID, "note": "Refund", "due": 1})
	sell(t, client, buyer.ID, "2026-11-26", "200", map[string]any{"document_type": "proforma"})
	vat := sell(t, client, buyer.ID, "2026-10-05", "1000", map[string]any{"lines": []any{line("Práce", "1", "1000", "21")}, "due": 90})
	onInvoice(t, client, http.MethodPost, vat.ID, "/payments", map[string]any{"paid_on": "2026-10-06", "amount": "121"})
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{
		map[string]any{"content": "chart", "variant": "issued_on_with_unpaid"},
		map[string]any{"content": "unpaid_invoices_and_expenses"},
	}}).AssertValid()

	page := dashboardPage(client, "").LoadDeferredProps().
		AssertProp("unpaid.invoices", map[string]any{"unpaid": "2289.00", "unpaid_count": 3, "overdue": "0.00", "overdue_count": 0}).
		AssertProp("unpaid.refunds", map[string]any{"unpaid": "300.00", "unpaid_count": 1, "overdue": "300.00", "overdue_count": 1}).
		AssertProp("chart_issued_on_with_unpaid.buckets.3", map[string]any{"key": "2026-10", "income": "1000.00", "expenses": "0.00", "profit": "1000.00", "unpaid": "900.00"}).
		AssertProp("chart_issued_on_with_unpaid.buckets.4", map[string]any{"key": "2026-11", "income": "1000.00", "expenses": "0.00", "profit": "1000.00", "unpaid": "1000.00"})
	page.AssertProp("unpaid.expenses.unpaid_count", 0)
}

func TestABankBalanceIsAsOfItsLastChange(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-01"))
	quiet := newBankAccount(client, "EUR")
	busy := newBankAccount(client, "CZK")
	for _, a := range []ledgerAccount{quiet, busy} {
		onLedger(t, client, http.MethodPatch, a.ID, "", map[string]any{"balance_visibility": "everyone"}, "LEDGER_ACCOUNT_SAVED")
	}
	client.TravelTo(day(t, "2026-12-02"))
	enterMovement(t, client, busy.ID, map[string]any{"paid_on": "2026-12-02", "amount": "10"})
	client.TravelTo(day(t, "2026-12-05"))

	asOf := map[int64]string{}
	for _, b := range dashboardPage(client, "").LoadDeferredProps().Prop[[]map[string]any]("bankBalances") {
		asOf[int64(b["id"].(float64))] = b["updated_at"].(string)
	}
	if asOf[quiet.ID] != "2026-12-01T12:00:00Z" || asOf[busy.ID] != "2026-12-02T12:00:00Z" {
		t.Fatalf("as of %v", asOf)
	}
}

func TestDashboardKeepsOnlyTheMembersSelectedPanels(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	layout := map[string]any{"widgets": []any{
		map[string]any{"content": "chart", "variant": "cashflow"},
		map[string]any{"content": "expected_cashflow"},
		map[string]any{"content": "chart"},
		map[string]any{"content": "latest_invoices", "variant": "paid_on"},
	}}
	submit(t, client, http.MethodPut, "/dashboard/layout", layout).AssertRedirect("/dashboard").AssertFlash("toast.code", "DASHBOARD_SAVED").
		AssertProp("layout", map[string]any{"custom": true, "widgets": []any{
			map[string]any{"content": "chart", "variant": "cashflow"},
			map[string]any{"content": "expected_cashflow"},
			map[string]any{"content": "chart", "variant": "issued_on"},
			map[string]any{"content": "latest_invoices"},
		}}).
		AssertDeferred("chart_cashflow", "cashflow", "latestInvoices").
		LoadDeferredProps().AssertPropMissing("unpaid").AssertPropMissing("taxOverview").AssertProp("chart_cashflow.variant", "cashflow").AssertProp("chart_issued_on.variant", "issued_on")

	for _, tc := range []struct {
		widget, errors map[string]any
	}{
		{map[string]any{"content": "weather"}, map[string]any{"widgets.0.content": "The selected widgets.0.content is invalid."}},
		{map[string]any{"content": "chart", "variant": "rain"}, map[string]any{"widgets.0.variant": "The selected widgets.0.variant is invalid."}},
	} {
		submit(t, client.From("/dashboard"), http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{tc.widget}}).AssertRedirectBack().AssertProp("errors", tc.errors)
	}

	foreign := stranger(client)
	submit(t, foreign, http.MethodDelete, "/dashboard/layout", nil).AssertRedirect("/dashboard")
	submit(t, foreign, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "todos"}}}).AssertRedirect("/dashboard")
	dashboardPage(foreign, "").AssertProp("layout", map[string]any{"custom": true, "widgets": []any{map[string]any{"content": "todos"}}})
	dashboardPage(client, "").AssertProp("layout.custom", true).AssertProp("layout.widgets.1.content", "expected_cashflow")

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	member := client.ActingAs(&user)
	submit(t, client, http.MethodDelete, "/dashboard/layout", nil).AssertRedirect("/dashboard").AssertFlash("toast.code", "DASHBOARD_RESET").
		AssertProp("layout.custom", false)
	dashboardPage(member, "").
		AssertProp("access.panels", []string{"unpaid_invoices_and_expenses", "todos", "latest_invoices", "quick_links", "drafts"}).
		AssertProp("layout.widgets.1.content", "unpaid_invoices_and_expenses").AssertPropMissing("chart_issued_on").
		LoadDeferredProps().AssertPropMissing("taxOverview").AssertPropMissing("bankBalances").AssertPropMissing("cashflow").
		AssertProp("unpaid.expenses", nil).AssertProp("unpaid.invoices.unpaid_count", 0)
	dashboardPage(client, "").AssertProp("layout.widgets.5.content", "tax_overview")
}

func TestTheCashflowForecastLooksThirtyDaysAhead(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-10-01", "1000", nil)
	soon := sell(t, client, buyer.ID, "2026-12-01", "500", nil)
	onInvoice(t, client, http.MethodPost, soon.ID, "/payments", map[string]any{"paid_on": "2026-12-02", "amount": "200"})
	sell(t, client, buyer.ID, "2026-12-05", "80", map[string]any{"document_type": "proforma"})
	record(t, client, expenseForm(buyer.ID, map[string]any{"issued_on": "2026-12-01", "due_on": "2026-12-20", "lines": []any{line("Nájem", "1", "300", "0")}}))
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2026-12-10", "due": 14}))
	saveExpenseGenerator(t, client, expenseGeneratorForm(buyer.ID, map[string]any{"start_on": "2026-12-13", "due": 0, "lines": []any{line("Nájem", "1", "400", "0")}}))
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "expected_cashflow"}}})

	page := dashboardPage(client, "").LoadDeferredProps().
		AssertProp("cashflow.from", "2026-12-03").AssertProp("cashflow.to", "2027-01-01").AssertProp("cashflow.recurring_count", 1).
		AssertProp("cashflow.recurring_expense_count", 1).AssertProp("cashflow.recurring_foreign", false).
		AssertProp("cashflow.overdue", map[string]any{"income": "1000.00", "expenses": "0.00", "net": "1000.00"}).
		AssertProp("cashflow.weeks.0", map[string]any{"from": "2026-12-03", "to": "2026-12-09", "income": "0.00", "expenses": "0.00", "net": "0.00"}).
		AssertProp("cashflow.weeks.1", map[string]any{"from": "2026-12-10", "to": "2026-12-16", "income": "300.00", "expenses": "400.00", "net": "-100.00"}).
		AssertProp("cashflow.weeks.2", map[string]any{"from": "2026-12-17", "to": "2026-12-23", "income": "80.00", "expenses": "300.00", "net": "-220.00"}).
		AssertProp("cashflow.weeks.3", map[string]any{"from": "2026-12-24", "to": "2027-01-01", "income": "500.00", "expenses": "0.00", "net": "500.00"}).
		AssertProp("cashflow.totals", map[string]any{"income": "880.00", "expenses": "700.00", "net": "180.00"})
	if weeks := page.Prop[[]any]("cashflow.weeks"); len(weeks) != 4 {
		t.Fatalf("weeks %d", len(weeks))
	}
}

func TestTheCashflowForecastPaysOutPendingRefunds(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-12-03", "1000", map[string]any{"due": 17})
	refunded := sell(t, client, buyer.ID, "2026-11-02", "300", nil)
	onInvoice(t, client, http.MethodPost, refunded.ID, "/payments", map[string]any{"paid_on": "2026-11-03", "amount": "300"})
	sell(t, client, buyer.ID, "2026-11-25", "-300", map[string]any{"document_type": "correction", "corrected_invoice_id": refunded.ID, "note": "Refund", "due": 1})
	sell(t, client, buyer.ID, "2026-12-03", "200", map[string]any{"document_type": "proforma", "due": 7})
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "expected_cashflow"}}})

	dashboardPage(client, "").LoadDeferredProps().
		AssertProp("cashflow.overdue", map[string]any{"income": "0.00", "expenses": "300.00", "net": "-300.00"}).
		AssertProp("cashflow.weeks.1", map[string]any{"from": "2026-12-10", "to": "2026-12-16", "income": "200.00", "expenses": "0.00", "net": "200.00"}).
		AssertProp("cashflow.weeks.2.income", "1000.00").
		AssertProp("cashflow.totals", map[string]any{"income": "1200.00", "expenses": "0.00", "net": "1200.00"})
}

func TestTheTaxOverviewIsUnavailableWithoutIncomeTaxRules(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	page := dashboardPage(client, "").AssertPropMissing("eetCertificate")
	for _, key := range []string{"panelOptions", "access.panels"} {
		for _, panel := range page.Prop[[]string](key) {
			if panel == "tax_overview" || panel == "vat_turnover" {
				t.Fatalf("%s included the tax overview", key)
			}
		}
	}
	page.LoadDeferredProps().AssertPropMissing("taxOverview").AssertPropMissing("vatTurnover")
	page.ReloadOnly("panelPreview").AssertPropMissing("panelPreview.taxOverview").AssertPropMissing("panelPreview.vatTurnover")
	assertFlashedError(submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "vat_turnover"}}}), "COUNTRY_UNSUPPORTED")
	assertFlashedError(submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "tax_overview"}}}), "COUNTRY_UNSUPPORTED")
}

func TestCzechTaxOverviewStaysAvailableInAYearWithoutVerifiedRates(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2028-02-29"))
	page := dashboardPage(client, "")
	for _, key := range []string{"panelOptions", "access.panels"} {
		if panels := page.Prop[[]string](key); !slices.Contains(panels, "tax_overview") || !slices.Contains(panels, "vat_turnover") {
			t.Fatalf("%s for a year without verified rates: %v", key, panels)
		}
	}
	widgets := []any{map[string]any{"content": "tax_overview"}}
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": widgets}).AssertRedirect("/dashboard").AssertProp("layout.widgets.0.content", "tax_overview")
}

func TestDashboardStartsWithQuickLinksAndBelongsToEachMemberEvenWithReadOnlyAccess(t *testing.T) {
	client, account := ownerClient(t)
	dashboardPage(client, "").AssertProp("layout.custom", false).AssertProp("layout.widgets.0.content", "quick_links").AssertProp("layout.widgets.1.content", "unpaid_invoices_and_expenses")
	links := map[string]any{"content": "quick_links", "cell": map[string]any{"x": 0, "y": 0, "w": 2, "h": 1}}
	ownerWidgets := []any{links}
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": ownerWidgets}).AssertRedirect("/dashboard").AssertProp("layout.widgets", ownerWidgets)
	reader := joined(client, account, models.RoleRead)
	dashboardPage(reader, "").AssertProp("layout.custom", false).AssertProp("layout.widgets.0.content", "unpaid_invoices_and_expenses").AssertProp("defaultWidgets.0.content", "unpaid_invoices_and_expenses")
	layout := map[string]any{"widgets": []any{map[string]any{"content": "todos"}}}
	submit(t, reader, http.MethodPut, "/dashboard/layout", layout).AssertRedirect("/dashboard").AssertProp("layout.custom", true)
	dashboardPage(reader, "").AssertProp("layout.widgets", layout["widgets"])
	dashboardPage(client, "").AssertProp("layout.widgets", ownerWidgets)
	submit(t, reader, http.MethodDelete, "/dashboard/layout", nil).AssertRedirect("/dashboard").AssertProp("layout.custom", false)
	dashboardPage(client, "").AssertProp("layout.widgets", ownerWidgets)
	submit(t, client, http.MethodDelete, "/dashboard/layout", nil).AssertRedirect("/dashboard").AssertProp("layout.custom", false).AssertProp("layout.widgets.0.content", "quick_links")
}

func TestDashboardKeepsSeparateLayoutsWhenSwitchingCompanies(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	first := memberOf(client, user, models.RoleOwner, "First company")
	second := memberOf(client, user, models.RoleOwner, "Second company")
	client = client.ActingAs(&user)
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "todos"}}}).AssertRedirect("/dashboard")
	submit(t, client, http.MethodPut, "/settings/current-account", map[string]any{"account_id": second.ID}).AssertRedirect("/dashboard").AssertProp("layout.custom", false)
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "latest_invoices"}}}).AssertRedirect("/dashboard")
	submit(t, client, http.MethodPut, "/settings/current-account", map[string]any{"account_id": first.ID}).AssertRedirect("/dashboard").AssertProp("layout.widgets.0.content", "todos")
	submit(t, client, http.MethodDelete, "/dashboard/layout", nil).AssertRedirect("/dashboard")
	submit(t, client, http.MethodPut, "/settings/current-account", map[string]any{"account_id": second.ID}).AssertRedirect("/dashboard").AssertProp("layout.widgets.0.content", "latest_invoices")
}

func TestDashboardRefusesHiddenPanelsWithoutLosingThePersonalLayout(t *testing.T) {
	client, account := ownerClient(t)
	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	writer := client.ActingAs(&user)
	layout := map[string]any{"widgets": []any{map[string]any{"content": "todos"}}}
	submit(t, writer, http.MethodPut, "/dashboard/layout", layout).AssertRedirect("/dashboard")
	for _, panel := range []string{"chart", "bank_account_balances", "expected_cashflow"} {
		assertErrorPage(submit(t, writer, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": panel}}}), http.StatusForbidden)
		dashboardPage(writer, "").AssertProp("layout.widgets", layout["widgets"])
	}
	dashboardPage(client, "").AssertProp("layout.custom", false)
}

func TestAnOpenProformaAndItsFinalInvoiceEachContributeTheirRemainingBalance(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2024-10-10"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	p := proforma(t, client, buyer, "tax_document", []any{line("Advance", "1", "1000", "0")})
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-10", "amount": "400", "mark_as_paid": false})
	advance := related(t, client, p.ID, "tax_document")[0]
	dashboardPage(client, "").LoadDeferredProps().AssertProp("unpaid.invoices.unpaid", "600.00")
	issued(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2024-10-10", "due": 1, "lines": []any{line("Fee", "1", "1000", "0")}, "tax_document_ids": []int64{advance},
	})).AssertProp("invoice.remaining", "600.00")
	dashboardPage(client, "").LoadDeferredProps().AssertProp("unpaid.invoices.unpaid", "1200.00")
}

func TestDashboardUsesOutstandingBalancesAfterAdvancesAndPartialPayments(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2024-10-25"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	p := proforma(t, client, buyer, "tax_document", []any{line("Advance", "1", "400", "0")})
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "400"})
	advance := related(t, client, p.ID, "tax_document")[0]
	issued(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2024-10-25", "due": 1, "lines": []any{line("Fee", "1", "1000", "0")}, "tax_document_ids": []int64{advance},
	})).AssertProp("invoice.remaining", "600.00")
	e := record(t, client, expenseForm(buyer.ID, map[string]any{
		"issued_on": "2024-10-23", "due_on": "2024-10-26", "lines": []any{line("Rent", "1", "500", "0")},
	}))
	onExpense(t, client, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2024-10-24", "amount": "200"}, "PAYMENT_RECORDED").
		AssertProp("expense.remaining", "300.00")

	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{
		map[string]any{"content": "chart", "variant": "issued_on_with_unpaid"},
		map[string]any{"content": "unpaid_invoices_and_expenses"},
		map[string]any{"content": "expected_cashflow"},
	}}).AssertValid()
	dashboardPage(client, "").LoadDeferredProps().
		AssertProp("unpaid.invoices.unpaid", "600.00").AssertProp("unpaid.expenses.unpaid", "300.00").
		AssertProp("chart_issued_on_with_unpaid.buckets.5.unpaid", "600.00").
		AssertProp("cashflow.totals", map[string]any{"income": "600.00", "expenses": "300.00", "net": "300.00"})
	client.TravelTo(day(t, "2024-10-27"))
	dashboardPage(client, "").LoadDeferredProps().
		AssertProp("unpaid.invoices.overdue", "600.00").AssertProp("unpaid.expenses.overdue", "300.00").
		AssertProp("cashflow.overdue", map[string]any{"income": "600.00", "expenses": "300.00", "net": "300.00"})
}

func TestRecurringInvoiceForecastUsesTheConvertedVATBands(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-13"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{
		"start_on": "2027-01-01", "currency": "EUR", "exchange_rate": "24.495", "due": 7,
		"vat_price_mode": "from_total_with_vat", "lines": mixedRateLines()[:2],
	}))
	generatorList(client, "").AssertProp("stats.next_30_days.net", "71690.98").AssertProp("stats.next_30_days.gross", "85759.73").AssertProp("stats.year.net", "860291.76")
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2027-01-11", "due": 0}))
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2027-01-12", "due": 0}))
	saveExpenseGenerator(t, client, expenseGeneratorForm(buyer.ID, map[string]any{
		"start_on": "2027-01-05", "due": 0, "currency": "EUR", "exchange_rate": "24.495", "lines": []any{line("Hosting", "1", "100", "0")},
	}))
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "25"}).AssertRedirect("/settings/exchange-rates")
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "expected_cashflow"}}})
	dashboardPage(client, "").LoadDeferredProps().AssertProp("cashflow.to", "2027-01-11").AssertProp("cashflow.recurring_count", 2).AssertProp("cashflow.totals.income", "86259.73").
		AssertProp("cashflow.recurring_expense_count", 1).AssertProp("cashflow.recurring_foreign", true).AssertProp("cashflow.totals.expenses", "2449.50")
}

func TestDirectOverlaysLoadTheVisibleDashboardOnlyOnEntry(t *testing.T) {
	client, account := ownerClient(t)
	withBalance(t, client, "Private", "owner", "99")
	withBalance(t, client, "Shared", "everyone", "50")
	client.Get("/settings").AssertOK().
		AssertProp("workspaceDashboard.layout.custom", false).
		AssertPropMissing("workspaceDashboard.bankBalances").
		AssertDeferred("workspaceDashboard.bankBalances", "workspaceDashboard.chart_issued_on").
		LoadDeferredGroups("workspace").
		AssertPropMissing("workspaceDashboard.panelPreview").
		AssertProp("workspaceDashboard.bankBalances.0.name", "Private").
		AssertProp("workspaceDashboard.bankBalances.1.name", "Shared").
		AssertProp("workspaceDashboard.chart_issued_on.period", "months").
		AssertPropMissing("workspaceDashboard.cashflow")
	reader := joined(client, account, models.RoleRead)
	for _, path := range []string{"/settings/user", "/todos", "/events"} {
		reader.Get(path).AssertOK().
			AssertDeferred("workspaceDashboard.bankBalances").
			LoadDeferredGroups("workspace").
			AssertPropCount("workspaceDashboard.bankBalances", 1).AssertProp("workspaceDashboard.bankBalances.0.name", "Shared")
		asInertia(client).Get(path).AssertOK().AssertPropMissing("workspaceDashboard")
	}
}

func TestDashboardPreviewsOnlyRequestedMissingPanels(t *testing.T) {
	client, account := ownerClient(t)
	page := dashboardPage(client, "?paid_on=quarters").AssertPropMissing("panelPreview.cashflow")
	page.ReloadOnly("panelPreview.chart_paid_on").
		AssertProp("panelPreview.chart_paid_on.period", "quarters").AssertPropMissing("panelPreview.chart_cashflow").
		AssertPropMissing("panelPreview.cashflow")
	page.ReloadOnly("panelPreview.cashflow").AssertProp("panelPreview.cashflow.recurring_count", 0).AssertPropMissing("panelPreview.chart_paid_on")
	page.ReloadOnly("panelPreview.latestInvoices").AssertPropMissing("panelPreview.latestInvoices")
	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleRead)).State(onlySections(models.SectionInvoices)))
	dashboardPage(client.ActingAs(&user), "").ReloadOnly("panelPreview").AssertPropMissing("panelPreview.chart_paid_on").AssertPropMissing("panelPreview.cashflow")
}

func TestDashboardStoresBoundedGridPositions(t *testing.T) {
	client, _ := ownerClient(t)
	layout := func(cell map[string]any) map[string]any {
		return map[string]any{"widgets": []any{map[string]any{"content": "todos", "cell": cell}}}
	}
	wide := map[string]any{"x": 0, "y": 3, "w": 2, "h": 6}
	narrow := map[string]any{"x": 1, "y": 3, "w": 1, "h": 6}
	for _, cell := range []map[string]any{wide, narrow} {
		submit(t, client, http.MethodPut, "/dashboard/layout", layout(cell)).AssertRedirect("/dashboard")
		dashboardPage(client, "").AssertProp("layout.widgets.0.cell", cell)
	}
	shape := "The widgets.0.cell field is prohibited."
	for _, tc := range []struct {
		base, change, errors map[string]any
	}{
		{narrow, map[string]any{"h": 2}, map[string]any{"widgets.0.cell": shape}},
		{narrow, map[string]any{"h": 4}, map[string]any{"widgets.0.cell": shape}},
		{narrow, map[string]any{"h": 5}, map[string]any{"widgets.0.cell": shape}},
		{wide, map[string]any{"h": 3}, map[string]any{"widgets.0.cell": shape}},
		{wide, map[string]any{"h": 1}, map[string]any{"widgets.0.cell": shape}},
		{narrow, map[string]any{"w": 2}, map[string]any{"widgets.0.cell.x": "The widgets.0.cell.x field must be between 0 and 0."}},
		{narrow, map[string]any{"x": 2}, map[string]any{"widgets.0.cell.x": "The widgets.0.cell.x field must be between 0 and 1."}},
		{narrow, map[string]any{"y": -1}, map[string]any{"widgets.0.cell.y": "The widgets.0.cell.y field must be between 0 and 120."}},
		{narrow, map[string]any{"w": 4}, map[string]any{"widgets.0.cell": shape, "widgets.0.cell.w": "The widgets.0.cell.w field must be between 1 and 2."}},
		{narrow, map[string]any{"h": 50}, map[string]any{"widgets.0.cell": shape, "widgets.0.cell.h": "The widgets.0.cell.h field must be between 1 and 6."}},
	} {
		cell := maps.Clone(tc.base)
		maps.Copy(cell, tc.change)
		submit(t, client.From("/dashboard"), http.MethodPut, "/dashboard/layout", layout(cell)).AssertRedirectBack().AssertProp("errors", tc.errors)
		dashboardPage(client, "").AssertProp("layout.widgets.0.cell", narrow)
	}
}

func TestDashboardStoresOrderedPersonalLinks(t *testing.T) {
	client, _ := ownerClient(t)
	links := []any{map[string]any{"href": "https://example.org/help?q=1", "label": "Handbook"}, map[string]any{"href": "/invoices?filter=unpaid", "label": "Collect"}, map[string]any{"href": "/contacts/create"}}
	widget := map[string]any{"content": "quick_links", "links": links}
	body := map[string]any{"widgets": []any{widget}}
	submit(t, client, http.MethodPut, "/dashboard/layout", body).AssertRedirect("/dashboard")
	dashboardPage(client, "").AssertProp("layout.widgets.0.links", links)
	for _, href := range []string{"javascript:alert(1)", "//example.org", "/\\example.org", "https://user:pass@example.org", "https://", "data:text/plain,foo", "relative"} {
		widget["links"] = []any{map[string]any{"href": href, "label": "Invalid"}}
		submit(t, client.From("/dashboard"), http.MethodPut, "/dashboard/layout", body).AssertRedirectBackWithErrors("widgets.0.links.0.href")
	}
	widget["content"] = "todos"
	widget["links"] = links
	submit(t, client.From("/dashboard"), http.MethodPut, "/dashboard/layout", body).AssertRedirectBackWithErrors("widgets.0.links")
	dashboardPage(client, "").AssertProp("layout.widgets.0.links", links)
	submit(t, client, http.MethodDelete, "/dashboard/layout", nil).AssertRedirect("/dashboard")
	dashboardPage(client, "").AssertPropMissing("layout.widgets.0.links")
}

func TestDashboardUsesEachPanelsOwnSizes(t *testing.T) {
	client, _ := ownerClient(t)
	dashboardPage(client, "").AssertProp("widgetSizes.unpaid_invoices_and_expenses.large.h", 3).AssertProp("widgetSizes.chart.large.h", 6)
	cell := map[string]any{"x": 0, "y": 0, "w": 2, "h": 3}
	widget := map[string]any{"content": "unpaid_invoices_and_expenses", "cell": cell}
	body := map[string]any{"widgets": []any{widget}}
	submit(t, client, http.MethodPut, "/dashboard/layout", body).AssertRedirect("/dashboard")
	dashboardPage(client, "").AssertProp("layout.widgets.0.cell", cell)
	widget["content"] = "chart"
	submit(t, client.From("/dashboard"), http.MethodPut, "/dashboard/layout", body).AssertRedirectBackWithErrors("widgets.0.cell")
	widget["content"] = "unpaid_invoices_and_expenses"
	cell["h"] = 6
	submit(t, client.From("/dashboard"), http.MethodPut, "/dashboard/layout", body).AssertRedirectBackWithErrors("widgets.0.cell")
	dashboardPage(client, "").AssertProp("layout.widgets.0.cell.h", 3)
}

func TestDashboardRequiresDistinctWidgetsAndReservesResetForDelete(t *testing.T) {
	client, _ := ownerClient(t)
	layout := map[string]any{"widgets": []any{map[string]any{"content": "todos"}}}
	submit(t, client, http.MethodPut, "/dashboard/layout", layout).AssertRedirect("/dashboard")
	for _, widgets := range [][]map[string]string{
		{},
		{{"content": "todos"}, {"content": "todos"}},
		{{"content": "chart"}, {"content": "chart", "variant": "issued_on"}},
		{{"content": "chart", "variant": "paid_on"}, {"content": "chart", "variant": "paid_on"}},
	} {
		submit(t, client.From("/dashboard"), http.MethodPut, "/dashboard/layout", map[string]any{"widgets": widgets}).AssertRedirectBackWithErrors("widgets")
		dashboardPage(client, "").AssertProp("layout.widgets", layout["widgets"])
	}
	submit(t, client.From("/dashboard"), http.MethodPut, "/dashboard/layout", map[string]any{}).AssertRedirectBackWithErrors("widgets")
	dashboardPage(client, "").AssertProp("layout.widgets", layout["widgets"])
}

func TestDashboardFollowsMembershipChanges(t *testing.T) {
	owner, account := ownerClient(t)
	user := owner.Create(factories.User)
	member := owner.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)))
	writer := owner.ActingAs(&user)
	submit(t, writer, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "chart"}, map[string]any{"content": "quick_links"}}}).AssertRedirect("/dashboard")
	owner.AssertDatabaseHas("dashboard_layouts", db.Values{"membership_id": member.ID})
	path := "/settings/members/" + itoa(member.ID)
	submit(t, owner, http.MethodPut, path, map[string]any{"role": "read", "sections": []string{"invoices"}}).AssertRedirect("/settings/members")
	page := dashboardPage(writer, "").AssertProp("layout.custom", false).AssertProp("layout.widgets.0.content", "unpaid_invoices_and_expenses")
	page.LoadDeferredProps().AssertPropMissing("chart_issued_on").AssertProp("unpaid.expenses", nil)
	page.ReloadOnly("panelPreview").AssertPropMissing("panelPreview.chart_paid_on").AssertPropMissing("panelPreview.cashflow")
	submit(t, owner, http.MethodDelete, path, nil).AssertRedirect("/settings/members")
	owner.AssertDatabaseMissing("dashboard_layouts", db.Values{"membership_id": member.ID})
}

func TestDashboardResumesRecentDraftsOnlyForInvoiceWriters(t *testing.T) {
	client, account := ownerClient(t)
	buyer := asseco(t, client)
	dashboardPage(client, "").AssertPropCount("recentDrafts", 0)
	for i := range 5 {
		client.TravelTo(day(t, "2026-12-0"+itoa(int64(i+1))))
		kind := draftKinds[i%2]
		draftSaved(t, client, kind, kind.form(buyer.ID, map[string]any{"draft": true, "autosave": i == 4, "lines": []any{line("Design "+itoa(int64(i)), "1", "100", "0")}}))
	}
	dashboardPage(client, "").AssertPropCount("recentDrafts", 4).AssertProp("recentDrafts.0.kind", "invoice").AssertProp("recentDrafts.0.description", "Design 4").AssertProp("recentDrafts.0.autosaved", true).AssertProp("recentDrafts.1.kind", "estimate").AssertProp("recentDrafts.1.description", "Design 3")
	dashboardPage(stranger(client), "").AssertPropCount("recentDrafts", 0)
	reader := joined(client, account, models.RoleRead)
	dashboardPage(reader, "").AssertPropMissing("recentDrafts").ReloadOnly("panelPreview").AssertPropMissing("panelPreview.recentDrafts")
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "todos"}}}).AssertValid()
	dashboardPage(client, "").AssertPropMissing("recentDrafts").ReloadOnly("panelPreview.recentDrafts").AssertPropCount("panelPreview.recentDrafts", 4)
}
