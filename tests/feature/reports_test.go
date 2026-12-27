package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

type reportRow struct {
	Key      string `json:"key"`
	Income   string `json:"income"`
	Expenses string `json:"expenses"`
	Result   string `json:"result"`
}

type rankingRow struct {
	ContactID *int64 `json:"contact_id"`
	Name      string `json:"name"`
	Amount    string `json:"amount"`
	Count     int    `json:"count"`
}

func reportPage(client *laraveltest.Client, query string) *webtest.Response {
	return client.Get("/reports" + query).AssertOK().AssertInertia("Reports/Index")
}

func reportRows(client *laraveltest.Client, query string) map[string]reportRow {
	page := reportPage(client, query)
	rows := map[string]reportRow{}
	for _, r := range page.Prop[[]reportRow]("report.rows") {
		rows[r.Key] = r
	}
	rows["total"] = page.Prop[reportRow]("report.totals")
	return rows
}

func money(n json.Number) string {
	var f json.Number = n
	return fmt.Sprintf("%.2f", must(f.Float64()))
}

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func rankedFigures(rows []ranked) []string {
	out := []string{}
	for _, r := range rows {
		out = append(out, fmt.Sprintf("%s %s %d", r.Name, money(r.Amount), r.Count))
	}
	return out
}

func rankingFigures(rows []rankingRow) []string {
	out := []string{}
	for _, r := range rows {
		out = append(out, fmt.Sprintf("%s %s %d", r.Name, r.Amount, r.Count))
	}
	return out
}

func mixedRateEuroExpense(t *testing.T, client *laraveltest.Client) expenseView {
	t.Helper()
	return record(t, client, expenseForm(asseco(t, client).ID, map[string]any{"payment_reference": "777", "currency": "EUR", "exchange_rate": "25.03", "lines": []any{
		line("Vývoj", "3", "33.333", "21"), line("Licence", "1", "0.505", "12"), line("Podpora", "2", "10.125", "21"),
	}}))
}

func TestReportsAndChartsDistinguishDocumentTotalsFromConvertedPayments(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-20"))
	expense := mixedRateEuroExpense(t, client)
	onExpense(t, client, http.MethodPost, expense.ID, "/payments", map[string]any{"paid_on": "2026-11-05", "amount": "100", "local_amount": "2503"}, "PAYMENT_RECORDED")
	reportPage(client, "?year=2026&basis=paid").AssertProp("report.totals.expenses", "2503.00")
	onExpense(t, client, http.MethodPost, expense.ID, "/payments", map[string]any{"paid_on": "2026-11-06", "amount": "46.07", "local_amount": "1153.13"}, "PAYMENT_RECORDED").
		AssertProp("expense.status", "paid").AssertProp("expense.total_local", "3656.23")

	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{
		map[string]any{"content": "chart", "variant": "issued_on"},
		map[string]any{"content": "chart", "variant": "paid_on"},
		map[string]any{"content": "chart", "variant": "cashflow"},
	}}).AssertRedirect("/dashboard")
	charts := dashboardPage(client, "").LoadDeferredProps()
	for _, tc := range []struct{ basis, variant, amount string }{
		{"issued", "issued_on", "3656.23"}, {"paid", "paid_on", "3656.13"}, {"cashflow", "cashflow", "3656.13"},
	} {
		reportPage(client, "?year=2026&basis="+tc.basis).AssertProp("report.totals.expenses", tc.amount)
		charts.AssertProp("chart_"+tc.variant+".buckets.5.expenses", tc.amount)
	}
}

func TestTheYearReportsAndRankingsOfANonPayersYear(t *testing.T) {
	f := loadDocumentCases(t)
	client := nonPayerBooks2025(t, f)
	r := f.Reports2025

	for _, tc := range []struct {
		basis   string
		figures monthsFigures
	}{
		{"issued", r.ByIssue}, {"taxable", r.ByTaxable}, {"paid", r.ByPaid}, {"cashflow", r.Cashflow},
	} {
		t.Run(tc.basis, func(t *testing.T) {
			rows := reportRows(client, "?year=2025&basis="+tc.basis)
			for month, cells := range tc.figures.Months {
				row := rows[fmt.Sprintf("2025-%02s", month)]
				expenses := money(cells[1])
				if row.Income != money(cells[0]) || row.Expenses != expenses {
					t.Errorf("month %s: %s %s, want %s %s", month, row.Income, row.Expenses, money(cells[0]), expenses)
				}
			}
			total := rows["total"]
			expenses := money(tc.figures.Totals[1])
			if total.Income != money(tc.figures.Totals[0]) || total.Expenses != expenses {
				t.Errorf("totals %+v, want %s %s", total, money(tc.figures.Totals[0]), expenses)
			}
		})
	}

	t.Run("by quarters", func(t *testing.T) {
		rows := reportRows(client, "?year=2025&period=quarters")
		for q, cells := range r.ByIssueQuarters.Quarters {
			want := cells
			row := rows["2025-Q"+q]
			if row.Income != money(want[0]) || row.Expenses != money(want[1]) {
				t.Errorf("quarter %s: %+v, want %v", q, row, want)
			}
		}
	})

	t.Run("rankings", func(t *testing.T) {
		page := client.Get("/reports/rankings?year=2025").AssertOK().AssertInertia("Reports/Rankings")
		for _, kind := range []string{"customers", "debtors", "suppliers", "creditors"} {
			want := append([]ranked{}, r.Rankings.of(kind)...)

			switch kind {
			case "suppliers":
				want[0].Amount = r.Ours.Suppliers
			case "creditors":
				want[0].Amount = r.Ours.Creditors
			}
			got := rankingFigures(page.Prop[[]rankingRow]("rankings." + kind))
			if fmt.Sprint(got) != fmt.Sprint(rankedFigures(want)) {
				t.Errorf("%s: %v, want %v", kind, got, rankedFigures(want))
			}
		}
	})
}

func TestTheOctoberReportsAndRankingsOfAVatPayer(t *testing.T) {
	f := loadDocumentCases(t)
	client := vatPayerBooks2024(t, f)
	r := f.VatPayer.Reports

	reportPage(client, "?year=2024").AssertProp("report.vat", "without_vat").AssertProp("report.vat_payer", true)
	for _, basis := range []string{"issued", "taxable", "paid", "cashflow"} {
		october := reportRows(client, "?year=2024&basis="+basis)["2024-10"]
		want := r.October[basis]
		income := money(want[0])

		if basis == "issued" || basis == "taxable" {
			income = money(r.Ours.OctoberIncome)
		}
		if october.Income != income || october.Expenses != money(want[1]) {
			t.Errorf("%s: %+v, want %s %s", basis, october, income, money(want[1]))
		}
	}

	page := client.Get("/reports/rankings?year=2024").AssertOK()
	for _, kind := range []string{"customers", "debtors", "suppliers", "creditors"} {
		want := append([]ranked{}, r.Rankings.of(kind)...)
		switch kind {
		case "customers":
			want[0].Amount = r.Ours.CustomersAsseco
		case "debtors":
			want[0].Amount = r.Ours.DebtorsAsseco
		case "creditors":

			want = append(want, r.OursCreditors.Extra...)
		}
		if got := rankingFigures(page.Prop[[]rankingRow]("rankings." + kind)); fmt.Sprint(got) != fmt.Sprint(rankedFigures(want)) {
			t.Errorf("%s: %v, want %v", kind, got, rankedFigures(want))
		}
	}
}

func sell(t *testing.T, client *laraveltest.Client, buyer int64, on, price string, overrides map[string]any) invoiceView {
	t.Helper()
	form := invoiceForm(buyer, map[string]any{"issued_on": on, "lines": []any{line("Práce", "1", price, "0")}})
	for k, v := range overrides {
		form[k] = v
	}
	return issue(t, client, form)
}

func buy(t *testing.T, client *laraveltest.Client, supplier int64, on, price string) expenseView {
	t.Helper()
	return record(t, client, expenseForm(supplier, map[string]any{"issued_on": on, "lines": []any{line("Nájem", "1", price, "0")}}))
}

func TestTheYearReportComparesEachMonthWithTheYearBefore(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-03-02", "1000.10", nil)
	sell(t, client, buyer.ID, "2026-03-20", "0.20", nil)
	sell(t, client, buyer.ID, "2025-03-01", "800", nil)
	buy(t, client, buyer.ID, "2026-03-05", "400.05")

	for _, period := range []string{"quarters", "years"} {
		reportPage(client, "?year=2026&period="+period).AssertProp("report.headline.income", "1000.30").AssertProp("report.headline.expenses", "400.05").AssertProp("report.headline.result", "600.25").AssertProp("report.totals.income", "1800.30")
	}
	page := reportPage(client, "").
		AssertProp("filters", map[string]any{"year": 2026, "period": "months", "basis": "issued", "vat": "with_vat"}).
		AssertProp("report.vat_payer", false).
		AssertProp("report.rows.2.key", "2026-03").
		AssertProp("report.rows.2.income", "1000.30").AssertProp("report.rows.2.expenses", "400.05").
		AssertProp("report.rows.2.result", "600.25").AssertProp("report.rows.2.prev_income", "800.00").
		AssertProp("report.rows.2.income_yoy", "25.04").
		AssertProp("report.rows.0.income_yoy", nil).
		AssertProp("report.totals.key", "total").AssertProp("report.totals.income", "1000.30")
	if rows := page.Prop[[]reportRow]("report.rows"); len(rows) != 12 {
		t.Fatalf("rows %d", len(rows))
	}
	reportPage(client, "?period=years").AssertProp("report.rows.11.key", "2026").AssertProp("report.rows.10.income", "800.00")
	reportPage(client, "?vat=vat_only").AssertProp("report.rows.2.income", "0.00")
	reportPage(client, "?period=weeks&year=1700").AssertProp("filters.period", "months").AssertProp("filters.year", 2026)

	reportPage(stranger(client), "").AssertProp("report.totals.income", "0.00")
}

func TestAPeriodReportHasItsSpanTotalsAndFiveYearsOfHistory(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-03-02", "1000.10", nil)
	sell(t, client, buyer.ID, "2023-03-01", "800", nil)
	buy(t, client, buyer.ID, "2026-02-01", "5")

	page := client.Get("/reports/period?year=2026&period=quarters&no=1").AssertOK().AssertInertia("Reports/Period").
		AssertProp("period.key", "2026-Q1").AssertProp("period.no", 1).
		AssertProp("period.from", "2026-01-01").AssertProp("period.to", "2026-03-31").
		AssertProp("period.totals", map[string]any{"income": "1000.10", "expenses": "5.00", "result": "995.10"}).
		AssertProp("period.tags.0.tag_id", nil).
		AssertProp("period.history.1.key", "2023-Q1").AssertProp("period.history.1.income", "800.00")
	if history := page.Prop[[]any]("period.history"); len(history) != 5 {
		t.Fatalf("history %d", len(history))
	}
	client.Get("/reports/period?no=13").AssertOK().AssertProp("period.key", "2026-12")
}

func TestAPeriodReportOpensOnTheAccountsCurrentPeriod(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(time.Date(2026, 7, 31, 22, 30, 0, 0, time.UTC))
	client.Get("/reports/period").AssertOK().AssertProp("period.key", "2026-08").AssertProp("period.no", 8)
	client.Get("/reports/period?period=quarters").AssertOK().AssertProp("period.key", "2026-Q3").AssertProp("period.no", 3)
	client.Get("/reports/period?period=years&year=2024").AssertOK().AssertProp("period.key", "2024").AssertProp("period.no", 1)
	client.Get("/reports/period?year=2025").AssertOK().AssertProp("period.key", "2025-08")
	client.Get("/reports/period?period=quarters&no=1").AssertOK().AssertProp("period.key", "2026-Q1")
	years := client.Get("/reports/period").Prop[[]int]("years")
	if len(years) != 2027-2009+1 || years[0] != 2009 || years[len(years)-1] != 2027 {
		t.Fatalf("years %v", years)
	}
}

func TestTheTurnoverCountsTowardsTheVatRegistrationLimit(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	german := addContact(t, client, map[string]any{"name": "Parita Software GmbH", "country": "DE", "vat_no": "DE123456788"})
	domestic := sell(t, client, buyer.ID, "2026-03-02", "1500000", nil)
	sell(t, client, buyer.ID, "2026-04-02", "700000", map[string]any{"transferred_tax_liability": true})
	abroad := sell(t, client, german.ID, "2026-05-02", "600000", nil)
	sell(t, client, buyer.ID, "2025-05-02", "999", nil)

	turnover := map[string]any{
		"adjustment_available": true, "confirmed": "0.00", "provisional": "2100000.00", "unreviewed": "2800000.00", "unreviewed_count": 3,
		"amount": "2100000.00", "exceeded": true, "share": "100.00", "total": "2800000.00",
		"reverse_charge": "700000.00", "abroad": "600000.00", "limit": "2000000.00", "hard_limit": "2536500.00",
	}
	reportPage(client, "").AssertProp("report.turnover", turnover)
	dashboardPage(client, "").AssertPropMissing("vatTurnover").ReloadOnly("panelPreview").AssertProp("panelPreview.vatTurnover", turnover)
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{map[string]any{"content": "vat_turnover"}}}).AssertRedirect("/dashboard")
	dashboardPage(client, "").LoadDeferredProps().AssertProp("vatTurnover", turnover)

	current := client.Get("/reports/vat-threshold?year=2026").AssertOK().AssertInertia("Reports/VatThreshold").
		AssertProp("threshold.adjustment_available", true).AssertProp("threshold.list", "current_period").AssertProp("threshold.total", "2100000.00")
	if ids := []int64{current.Prop[int64]("threshold.invoices.data.0.id"), current.Prop[int64]("threshold.invoices.data.1.id")}; ids[0] != abroad.ID || ids[1] != domestic.ID {
		t.Fatalf("items %v", ids)
	}
	client.Get("/reports/vat-threshold?year=2024").AssertOK().AssertProp("threshold.adjustment_available", false)
	all := client.Get("/reports/vat-threshold?year=2026&list=total_invoices").AssertOK().AssertProp("threshold.adjustment_available", false).AssertProp("threshold.total", "2800000.00")
	if items := all.Prop[[]any]("threshold.invoices.data"); len(items) != 3 {
		t.Fatalf("items %d", len(items))
	}
}

func TestTurnoverPagesKeepTheYearListAndFullTotal(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	oldest := sell(t, client, buyer.ID, "2025-03-02", "25.50", map[string]any{"transferred_tax_liability": true})
	for range 40 {
		sell(t, client, buyer.ID, "2025-03-02", "10.10", nil)
	}

	first := client.Get("/reports/vat-threshold?year=2025&list=total_invoices").AssertOK().
		AssertProp("threshold.total", "429.50").AssertProp("threshold.invoices.total", 41).
		AssertProp("threshold.invoices.last_page", 2).AssertPropCount("threshold.invoices.data", 40)
	client.Get(first.Prop[string]("threshold.invoices.next_page_url")).AssertOK().
		AssertProp("threshold.total", "429.50").AssertProp("threshold.invoices.current_page", 2).
		AssertProp("threshold.invoices.data.0.id", oldest.ID).AssertPropCount("threshold.invoices.data", 1)
}

func TestRankingsGroupByContactAndLeaveOutNothing(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	a := asseco(t, client)
	b := addContact(t, client, map[string]any{"name": "B s.r.o."})
	c := addContact(t, client, map[string]any{"name": "C s.r.o."})
	sell(t, client, a.ID, "2026-01-10", "10", nil)
	sell(t, client, b.ID, "2026-01-10", "30", nil)
	sell(t, client, a.ID, "2026-02-10", "25.50", nil)
	sell(t, client, c.ID, "2026-02-10", "1", nil)
	paid := sell(t, client, c.ID, "2026-03-10", "2", nil)
	onInvoice(t, client, http.MethodPost, paid.ID, "/paid", nil)
	sell(t, client, a.ID, "2025-02-10", "1000", nil)

	page := client.Get("/reports/rankings").AssertOK().AssertProp("rankings.year", 2026).
		AssertProp("rankings.customers.0", map[string]any{"contact_id": a.ID, "name": a.Name, "amount": "35.50", "count": 2})
	if got := rankingFigures(page.Prop[[]rankingRow]("rankings.customers")); fmt.Sprint(got) != "[Asseco Central Europe, a.s. 35.50 2 B s.r.o. 30.00 1 C s.r.o. 3.00 2]" {
		t.Fatalf("customers %v", got)
	}
	client.Get("/reports/rankings?customers=1").AssertOK().AssertProp("rankings.customers", []any{
		map[string]any{"contact_id": c.ID, "name": "C s.r.o.", "amount": "2.00", "count": 1},
	})
	client.Get("/reports/rankings/debtors?year=2026&only=1").AssertOK().AssertInertia("Reports/Ranking").
		AssertProp("ranking.kind", "debtors").AssertProp("ranking.only", true).AssertProp("ranking.rows.0.amount", "35.50")
	client.Get("/reports/rankings/strangers").AssertNotFound()
}

func TestGoalsCompareThePlanWithWhatHappened(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-01-10", "750", nil)
	sell(t, client, buyer.ID, "2026-02-10", "5", nil)
	buy(t, client, buyer.ID, "2026-01-12", "400")
	sell(t, client, buyer.ID, "2025-01-10", "1000.40", nil)
	buy(t, client, buyer.ID, "2025-02-10", "10")

	client.Get("/reports/goals").AssertOK().AssertInertia("Reports/Goals").AssertProp("goals.planned", false).
		AssertProp("goals.months.0.actual_income", "750.00").AssertPropMissing("plans")
	submit(t, client, http.MethodPut, "/reports/goals/2026", map[string]any{"basis": "taxable", "months": []any{
		map[string]any{"month": 1, "incomes": "1000", "expenses": "300", "note": "  Leden  "},
		map[string]any{"month": 2, "incomes": "0", "expenses": "0", "note": " "},
	}}).AssertRedirect("/reports/goals?year=2026").AssertFlash("toast.code", "GOALS_SAVED").
		AssertProp("goals.basis", "taxable").AssertProp("goals.planned", true).
		AssertProp("goals.months.0.note", "Leden").AssertProp("goals.months.1.note", nil).
		AssertProp("goals.series.invoices.months.0", map[string]any{"plan": "1000.00", "actual": "750.00", "difference": "-250.00", "fulfilment": "75.00", "behind": true}).
		AssertProp("goals.series.expenses.months.0.behind", true).
		AssertProp("goals.series.invoices.months.1.fulfilment", nil).AssertProp("goals.series.invoices.months.1.behind", false).
		AssertProp("goals.series.profits.total.plan", "700.00")

	client.Get("/reports/goals?income_pct=10&expense_pct=-150").AssertOK().ReloadOnly("plans").
		AssertProp("plans.0", map[string]any{"month": 1, "incomes": "1100.00", "expenses": "0.00"}).
		AssertProp("plans.1.expenses", "0.00")
	client.Get("/reports/goals").AssertOK().ReloadOnly("plans").AssertProp("plans.0.incomes", "1050.00").AssertProp("plans.1.expenses", "10.00")

	submit(t, client.From("/reports/goals"), http.MethodPut, "/reports/goals/2026", map[string]any{"basis": "x", "months": []any{map[string]any{"month": 13}}}).
		AssertRedirectBackWithErrors("basis", "months.0.month")
	january := map[string]any{"month": 1, "incomes": "5", "expenses": "0"}
	submit(t, client.From("/reports/goals"), http.MethodPut, "/reports/goals/2026", map[string]any{"basis": "taxable", "months": []any{january, january}}).
		AssertInvalidMessage("months", "The months field has a duplicate value.")
	submit(t, client.From("/reports/goals"), http.MethodPut, "/reports/goals/2026", map[string]any{"basis": "taxable", "months": []any{january, map[string]any{"month": "x"}}}).
		AssertRedirectBackWithErrors("months.1.month")
	client.Get("/reports/goals?year=2026").AssertProp("goals.series.profits.total.plan", "700.00")

	for _, year := range []string{"invalid", "1989", "2101", "9223372036854775808"} {
		assertErrorPage(submit(t, client, http.MethodPut, "/reports/goals/"+year, map[string]any{"basis": "paid", "months": []any{}}), http.StatusNotFound)
	}

	foreign := stranger(client)
	submit(t, foreign, http.MethodPut, "/reports/goals/2026", map[string]any{"basis": "paid", "months": []any{}}).AssertRedirect("/reports/goals?year=2026")
	client.Get("/reports/goals?year=2026").AssertProp("goals.basis", "taxable").AssertProp("goals.planned", true)

	for _, role := range []models.Role{models.RoleRead, models.RoleAccountant} {
		member := joined(client.NewBrowser(), account, role)
		member.Get("/reports/goals").AssertOK()
		submit(t, member, http.MethodPut, "/reports/goals/2026", map[string]any{"basis": "paid", "months": []any{}}).AssertForbidden()
	}
	client.Get("/reports/goals?year=2026").AssertOK().AssertProp("goals.basis", "taxable").AssertProp("goals.planned", true)
}

func TestTheReportSettingsKeepTheSecondLimitAboveTheFirst(t *testing.T) {
	client, account := ownerClient(t)
	client.Get("/settings/reports").AssertOK().AssertInertia("Reports/Settings").
		AssertProp("settings", map[string]any{"goal_basis": "issued", "vat_turnover_limit": "2000000.00", "vat_turnover_hard_limit": "2536500.00"})

	submit(t, client, http.MethodPut, "/settings/reports", map[string]any{"goal_basis": "paid", "vat_turnover_limit": "1000000", "vat_turnover_hard_limit": "1500000"}).
		AssertRedirect("/settings/reports").AssertFlash("toast.code", "REPORT_SETTINGS_SAVED").
		AssertProp("settings", map[string]any{"goal_basis": "paid", "vat_turnover_limit": "1000000.00", "vat_turnover_hard_limit": "1500000.00"})
	submit(t, client.From("/settings/reports"), http.MethodPut, "/settings/reports", map[string]any{"goal_basis": "paid", "vat_turnover_limit": "2000000", "vat_turnover_hard_limit": "1500000"}).
		AssertRedirectBackWithErrors("vat_turnover_hard_limit")
	for _, tc := range []struct{ field, value, message string }{
		{"goal_basis", "x", "The selected goal basis is invalid."},
		{"vat_turnover_limit", "-1", "The vat turnover limit field must be at least 0."},
	} {
		form := map[string]any{"goal_basis": "issued", "vat_turnover_limit": "1100000", "vat_turnover_hard_limit": "1600000"}
		form[tc.field] = tc.value
		submit(t, client.From("/settings/reports"), http.MethodPut, "/settings/reports", form).
			AssertRedirectBackWithErrors(tc.field).AssertInvalidMessage(tc.field, tc.message)
	}
	client.Get("/settings/reports").AssertProp("settings", map[string]any{"goal_basis": "paid", "vat_turnover_limit": "1000000.00", "vat_turnover_hard_limit": "1500000.00"})

	submit(t, client.From("/reports?year=2026"), http.MethodPut, "/settings/reports", map[string]any{"vat_turnover_limit": "1200000", "vat_turnover_hard_limit": "1600000"}).
		AssertRedirect("/reports?year=2026").AssertFlash("toast.code", "REPORT_SETTINGS_SAVED")
	client.Get("/settings/reports").AssertProp("settings", map[string]any{"goal_basis": "paid", "vat_turnover_limit": "1200000.00", "vat_turnover_hard_limit": "1600000.00"})
	submit(t, client.From("/reports"), http.MethodPut, "/settings/reports", map[string]any{"vat_turnover_limit": "1700000"}).
		AssertRedirectBackWithErrors("vat_turnover_hard_limit")
	submit(t, client.From("/reports"), http.MethodPut, "/settings/reports", map[string]any{"vat_turnover_limit": "1500000"}).AssertRedirect("/reports").
		AssertFlash("toast.code", "REPORT_SETTINGS_SAVED")
	client.Get("/settings/reports").AssertProp("settings.vat_turnover_limit", "1500000.00")
	submit(t, client.From("/reports"), http.MethodPut, "/settings/reports", map[string]any{"vat_turnover_limit": "1200000"}).AssertRedirect("/reports")
	for field, message := range map[string]string{"goal_basis": "The goal basis field is required.", "vat_turnover_limit": "The vat turnover limit field is required."} {
		form := map[string]any{"goal_basis": "issued", "vat_turnover_limit": "1300000"}
		form[field] = nil
		submit(t, client.From("/reports"), http.MethodPut, "/settings/reports", form).
			AssertRedirectBackWithErrors(field).AssertInvalidMessage(field, message)
	}
	client.Get("/settings/reports").AssertProp("settings", map[string]any{"goal_basis": "paid", "vat_turnover_limit": "1200000.00", "vat_turnover_hard_limit": "1600000.00"})
	submit(t, client.From("/settings/reports"), http.MethodPut, "/settings/reports", map[string]any{"goal_basis": "issued"}).AssertRedirect("/settings/reports")
	client.Get("/settings/reports").AssertProp("settings", map[string]any{"goal_basis": "issued", "vat_turnover_limit": "1200000.00", "vat_turnover_hard_limit": "1600000.00"})

	foreign := stranger(client)
	foreign.Get("/settings/reports").AssertProp("settings.goal_basis", "issued")
	submit(t, foreign.From("/settings/reports"), http.MethodPut, "/settings/reports", map[string]any{"goal_basis": "taxable", "vat_turnover_limit": "1", "vat_turnover_hard_limit": "2"}).AssertRedirect("/settings/reports")
	client.Get("/settings/reports").AssertProp("settings.goal_basis", "issued").AssertProp("settings.vat_turnover_limit", "1200000.00")

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	for _, path := range []string{"/reports", "/reports/period", "/reports/rankings", "/reports/goals", "/settings/reports", "/reports/vat-threshold"} {
		client.ActingAs(&user).Get(path).AssertForbidden()
	}
}

func TestPaidExpenseReportsUseTheLocalBankDebit(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-20"))
	becomeVatPayer(t, client)
	withBankAccount(client)
	expense := mixedRateEuroExpense(t, client)
	accounts := expensePage(client, expense.ID).Prop[[]paymentAccount]("expense.payment_accounts")
	bank := accountByName(accounts, "Fio")
	pay := func(amount, debit string) {
		t.Helper()
		onExpense(t, client, http.MethodPost, expense.ID, "/payments", map[string]any{
			"paid_on": "2026-11-05", "amount": amount, "bank_account_id": bank, "account_amount": debit,
		}, "PAYMENT_RECORDED")
	}
	check := func(gross, net string) {
		t.Helper()
		for _, tc := range []struct{ query, want string }{
			{"issued&vat=with_vat", "3656.23"},
			{"cashflow", gross},
			{"paid&vat=with_vat", gross},
			{"paid&vat=without_vat", net},
			{"paid&vat=vat_only", "633.60"},
		} {
			reportPage(client, "?year=2026&basis="+tc.query).AssertProp("report.totals.expenses", tc.want)
		}
	}
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{
		map[string]any{"content": "chart", "variant": "paid_on"},
		map[string]any{"content": "chart", "variant": "cashflow"},
	}})
	pay("100", "2503")
	check("2503.00", "1869.40")
	pay("46.07", "1128.48")
	check("3631.48", "2997.88")
	client.Get("/reports/period?year=2026&no=11&basis=paid&vat=without_vat").AssertOK().
		AssertProp("period.totals.expenses", "2997.88")
	dashboardPage(client, "").LoadDeferredProps().
		AssertProp("chart_paid_on.buckets.5.expenses", "2997.88").
		AssertProp("chart_cashflow.buckets.5.expenses", "3631.48")
}

func TestOneExpenseCannotReportVATTwiceAcrossBankCurrencies(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-10"))
	becomeVatPayer(t, client)
	withBankAccount(client)
	addCashRegister(t, client, map[string]any{"name": "Kasa EUR", "currency": "EUR"})
	expense := mixedRateEuroExpense(t, client)
	accounts := expensePage(client, expense.ID).Prop[[]paymentAccount]("expense.payment_accounts")
	onExpense(t, client, http.MethodPost, expense.ID, "/payments", map[string]any{
		"paid_on": "2026-11-05", "amount": "100", "account_amount": "2503", "bank_account_id": accountByName(accounts, "Fio"),
	}, "PAYMENT_RECORDED")
	onExpense(t, client, http.MethodPost, expense.ID, "/payments", map[string]any{
		"paid_on": "2026-12-05", "amount": "46.07", "local_amount": "1128.48", "bank_account_id": accountByName(accounts, "Kasa EUR"),
	}, "PAYMENT_RECORDED")
	reportPage(client, "?year=2026&basis=paid&vat=vat_only").AssertProp("report.totals.expenses", "633.60")
	reportPage(client, "?year=2026&basis=paid&vat=without_vat").AssertProp("report.totals.expenses", "2997.88")
}

func TestPaidInvoiceAllocatesVATInPaymentDateOrder(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-20"))
	becomeVatPayer(t, client)
	withBankAccount(client)
	addCashRegister(t, client, map[string]any{"name": "Kasa EUR", "currency": "EUR"})
	invoice := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{
		"currency": "EUR", "exchange_rate": "25.03", "lines": []any{
			line("Vývoj", "3", "33.333", "21"), line("Licence", "1", "0.505", "12"), line("Podpora", "2", "10.125", "21"),
		},
	}))
	accounts := invoicePage(client, invoice.ID).Prop[[]paymentAccount]("paymentAccounts")
	onInvoice(t, client, http.MethodPost, invoice.ID, "/payments", map[string]any{
		"paid_on": "2026-11-06", "amount": "46.07", "local_amount": "1128.48", "bank_account_id": accountByName(accounts, "Kasa EUR"),
	})
	reportPage(client, "?year=2026&basis=paid&vat=without_vat").AssertProp("report.totals.income", "494.88")
	onInvoice(t, client, http.MethodPost, invoice.ID, "/payments", map[string]any{
		"paid_on": "2026-10-31", "amount": "100", "account_amount": "2503", "bank_account_id": accountByName(accounts, "Fio"),
	})
	reportPage(client, "?year=2026&basis=paid&vat=without_vat").AssertProp("report.totals.income", "2997.88")
	reportPage(client, "?year=2026&basis=paid&vat=vat_only").AssertProp("report.totals.income", "633.60")
	client.Get("/reports/period?year=2026&no=11&basis=paid&vat=without_vat").AssertOK().AssertProp("period.totals.income", "1128.48")
}

func TestPaidInvoiceReportsUseLocalBankReceipts(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-11-20"))
	becomeVatPayer(t, client)
	withBankAccount(client)
	invoice := issue(t, client, invoiceForm(asseco(t, client).ID, map[string]any{
		"currency": "EUR", "exchange_rate": "25.03", "lines": []any{
			line("Vývoj", "3", "33.333", "21"), line("Licence", "1", "0.505", "12"), line("Podpora", "2", "10.125", "21"),
		},
	}))
	bank := accountByName(invoicePage(client, invoice.ID).Prop[[]paymentAccount]("paymentAccounts"), "Fio")
	for _, tc := range []struct{ eur, czk, gross, net string }{
		{"100", "2503", "2503.00", "1869.40"},
		{"46.07", "1128.48", "3631.48", "2997.88"},
	} {
		onInvoice(t, client, http.MethodPost, invoice.ID, "/payments", map[string]any{
			"paid_on": "2026-11-05", "amount": tc.eur, "account_amount": tc.czk, "bank_account_id": bank,
		})
		taxesPage(client, "?year=2026").LoadDeferredProps().AssertProp("estimate.income", tc.net)
		for _, col := range []struct{ query, want string }{
			{"issued&vat=with_vat", "3656.23"}, {"paid&vat=without_vat", tc.net}, {"paid&vat=vat_only", "633.60"},
			{"paid&vat=with_vat", tc.gross}, {"cashflow", tc.gross},
		} {
			reportPage(client, "?year=2026&basis="+col.query).AssertProp("report.totals.income", col.want)
		}
	}
}

func TestPaidReportsReconcileSplitPaymentsAcrossYears(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	client.TravelTo(day(t, "2026-01-03"))
	party := asseco(t, client)
	values := map[string]any{"issued_on": "2025-12-29", "tags": []string{"Retail", "Winter"}, "lines": []any{line("Product", "1", "100.05", "21")}}
	inv := issue(t, client, invoiceForm(party.ID, values))
	expense := record(t, client, expenseForm(party.ID, values))
	for _, date := range []string{"2025-12-31", "2026-01-02"} {
		payment := map[string]any{"amount": "60.53", "paid_on": date}
		onInvoice(t, client, http.MethodPost, inv.ID, "/payments", payment)
		onExpense(t, client, http.MethodPost, expense.ID, "/payments", payment, "PAYMENT_RECORDED")
	}
	winter := tagsPage(client).Prop[[]tagRef]("tags")[1]
	client.Get("/reports/tags?year=2026&basis=paid&vat=without_vat&tag="+itoa(winter.ID)).AssertOK().
		AssertProp("report.totals.income", "60.53").AssertProp("report.totals.expenses", "60.53").
		AssertProp("report.invoices.0.id", inv.ID).AssertProp("report.expenses.0.id", expense.ID).
		AssertProp("report.documents.0.date", "2026-01-02").AssertProp("report.documents.1.date", "2026-01-02")
	for _, tc := range []struct{ year, net, vat string }{{"2025", "39.52", "21.01"}, {"2026", "60.53", "0.00"}} {
		for view, want := range map[string]string{"without_vat": tc.net, "vat_only": tc.vat, "with_vat": "60.53"} {
			reportPage(client, "?year="+tc.year+"&basis=paid&vat="+view).AssertProp("report.totals.income", want).AssertProp("report.totals.expenses", want)
		}
	}
}

func TestPaidReportsCountBothRatesAfterAnAdvance(t *testing.T) {
	client, _ := ownerClient(t)
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	p := proforma(t, client, buyer, "tax_document", proformaLines)
	onInvoice(t, client, http.MethodPost, p.ID, "/payments", map[string]any{"paid_on": "2024-10-15", "amount": "6050"})
	doc := related(t, client, p.ID, "tax_document")[0]
	settlement := issue(t, client, invoiceForm(buyer.ID, map[string]any{
		"issued_on": "2024-10-31", "lines": proformaLines, "tax_document_ids": []int64{doc},
	}))
	onInvoice(t, client, http.MethodPost, settlement.ID, "/payments", map[string]any{"paid_on": "2024-11-01", "amount": "8290"})
	reportPage(client, "?year=2024&basis=paid&vat=vat_only").AssertProp("report.totals.income", "2340.00")
	reportPage(client, "?year=2024&basis=paid&vat=without_vat").AssertProp("report.totals.income", "12000.00")
}

func TestReportsRankingsAndDashboardSumInTheIssuersCurrency(t *testing.T) {
	for _, tc := range []struct {
		country, language, customer, foreign, rate, local string
		vatRules                                          bool
	}{
		{"CZ", "cs", "DE", "EUR", "25", "3734.56", true},
		{"DE", "en", "US", "USD", "0.9", "1324.56", false},
		{"US", "de", "CZ", "EUR", "1.2", "1354.56", false},
	} {
		t.Run(tc.country, func(t *testing.T) {
			client, account := ownerClient(t)
			client.TravelTo(day(t, "2026-12-03"))
			companyIn(t, client, account, tc.country)
			saveCompany(t, client, map[string]any{"country": tc.country, "vat_no": nil, "identities": []any{}})
			submit(t, client.From("/settings/interface"), http.MethodPut, "/settings/interface", map[string]any{"app_theme": "auto", "language": tc.language}).AssertRedirect("/settings/interface")
			buyer := addContact(t, client, map[string]any{"name": "Partner", "country": tc.customer})
			sell(t, client, buyer.ID, "2026-11-10", "1234.56", nil)
			sell(t, client, buyer.ID, "2026-11-12", "100", map[string]any{"currency": tc.foreign, "exchange_rate": tc.rate})
			submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{
				map[string]any{"content": "unpaid_invoices_and_expenses"}, map[string]any{"content": "expected_cashflow"},
			}}).AssertValid()

			record(t, client, expenseForm(buyer.ID, map[string]any{"issued_on": "2026-11-05", "tax_deductible": false, "lines": []any{line("Trip", "1", "17.25", "0")}}))
			report := reportPage(client, "?year=2026&basis=issued&vat=with_vat").AssertProp("report.totals.income", tc.local).AssertProp("report.rows.10.income", tc.local)
			rankings := client.Get("/reports/rankings?year=2026").AssertOK()
			if tc.vatRules {
				report.AssertProp("report.totals.expenses", "0.00")
				rankings.AssertProp("rankings.suppliers", []any{})
			} else {
				report.AssertProp("report.totals.expenses", "17.25")
				rankings.AssertProp("rankings.suppliers.0.amount", "17.25")
			}
			if tc.vatRules {
				report.AssertProp("report.turnover.total", tc.local)
			} else {
				report.AssertPropMissing("report.turnover")
			}
			client.Get("/reports/rankings?year=2026").AssertOK().AssertProp("rankings.customers.0", map[string]any{"contact_id": buyer.ID, "name": "Partner", "amount": tc.local, "count": 2})
			dashboardPage(client, "").LoadDeferredProps().
				AssertProp("unpaid.invoices", map[string]any{"unpaid": tc.local, "unpaid_count": 2, "overdue": tc.local, "overdue_count": 2}).
				AssertProp("cashflow.overdue.income", tc.local)

			submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"country": tc.country, "name": "Second"}).AssertRedirect("/dashboard")
			reportPage(client, "?year=2026&basis=issued&vat=with_vat").AssertProp("report.totals.income", "0.00")
			dashboardPage(client, "").LoadDeferredProps().AssertProp("unpaid.invoices.unpaid_count", 0)
		})
	}
}

func TestTurnoverListsUseTheReviewedPlaceAndEligibilityEvenForReverseCharge(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	german := addContact(t, client, map[string]any{"name": "Kunde GmbH", "country": "DE", "vat_no": "DE123456788"})
	sale := sell(t, client, buyer.ID, "2026-03-02", "600", map[string]any{"vat_turnover_class": "domestic_included", "transferred_tax_liability": true})
	sell(t, client, buyer.ID, "2026-03-03", "200000", map[string]any{"vat_turnover_class": "domestic_excluded"})
	hotel := sell(t, client, german.ID, "2026-03-04", "250", map[string]any{"vat_turnover_class": "domestic_included"})
	sell(t, client, german.ID, "2026-03-05", "10000", map[string]any{"vat_turnover_class": "outside_cz"})
	pending := sell(t, client, buyer.ID, "2026-03-06", "125", nil)
	rc := sell(t, client, buyer.ID, "2026-03-07", "70", map[string]any{"transferred_tax_liability": true})
	reportPage(client, "").AssertProp("report.turnover.amount", "975.00").AssertProp("report.turnover.confirmed", "850.00").
		AssertProp("report.turnover.provisional", "125.00").AssertProp("report.turnover.unreviewed_count", 2).AssertProp("report.turnover.total", "211045.00")
	client.Get("/reports/vat-threshold?year=2026").AssertOK().AssertProp("threshold.total", "975.00").
		AssertPropCount("threshold.invoices.data", 3).AssertProp("threshold.invoices.data.0.id", pending.ID).
		AssertProp("threshold.invoices.data.1.id", hotel.ID).AssertProp("threshold.invoices.data.2.id", sale.ID)
	client.Get("/reports/vat-threshold?year=2026&list=unreviewed").AssertOK().AssertProp("threshold.total", "195.00").
		AssertPropCount("threshold.invoices.data", 2).AssertProp("threshold.invoices.data.0.id", rc.ID).AssertProp("threshold.invoices.data.1.id", pending.ID)
}

func TestTurnoverCountsOnlyTheDomesticPartOfMixedInvoicesAndCorrections(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	sale := sell(t, client, buyer.ID, "2026-03-02", "1000", map[string]any{"vat_turnover_class": "domestic_included", "vat_turnover_amount": "350.01"})
	sell(t, client, buyer.ID, "2026-04-04", "-200", map[string]any{"document_type": "correction", "corrected_invoice_id": sale.ID, "note": "Rebate", "vat_turnover_class": "domestic_included", "vat_turnover_amount": "-50.02"})
	reportPage(client, "").AssertProp("report.turnover.amount", "299.99").AssertProp("report.turnover.confirmed", "299.99").AssertProp("report.turnover.total", "800.00")
	client.Get("/reports/vat-threshold?year=2026").AssertOK().AssertProp("threshold.total", "299.99").AssertProp("threshold.invoices.data.0.vat_turnover_amount", "-50.02")
}

func TestTurnoverIncludesAnnualUninvoicedSuppliesOnlyInTheChosenCompanyAndYear(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	sell(t, client, asseco(t, client).ID, "2026-03-01", "1999999.99", nil)
	path := "/reports/vat-threshold"
	save := func(amount, note string) *webtest.Response {
		return submit(t, client.From(path+"?year=2026"), http.MethodPut, path, map[string]any{"year": 2026, "amount": amount, "note": note})
	}
	save("0.02", "Deemed supply register 7").AssertRedirect(path + "?year=2026")
	save("51.123", "Register 8").AssertRedirectBackWithErrors("amount")
	save("51", "   ").AssertRedirectBackWithErrors("note")
	reportPage(client, "?year=2026").AssertProp("report.turnover.amount", "2000000.01").AssertProp("report.turnover.total", "1999999.99").AssertProp("report.turnover.confirmed", "0.02").AssertProp("report.turnover.unreviewed_count", 1).AssertProp("report.turnover.exceeded", true)
	dashboardPage(client, "").ReloadOnly("panelPreview").AssertProp("panelPreview.vatTurnover.adjustment.amount", "0.02").AssertProp("panelPreview.vatTurnover.amount", "2000000.01")
	client.Get(path+"?year=2026").AssertProp("threshold.total", "2000000.01").AssertProp("threshold.adjustment.note", "Deemed supply register 7")
	client.Get(path+"?year=2026&list=total_invoices").AssertProp("threshold.total", "1999999.99").AssertPropMissing("threshold.adjustment")
	client.Get(path+"?year=2025").AssertProp("threshold.total", "0.00").AssertPropMissing("threshold.adjustment")
	other := stranger(client)
	other.Get(path + "?year=2026").AssertPropMissing("threshold.adjustment")
	save("-0.01", "Correction").AssertValid()
	client.Get(path+"?year=2026").AssertProp("threshold.total", "1999999.98")
	save("0", "").AssertValid()
	client.Get(path+"?year=2026").AssertProp("threshold.total", "1999999.99").AssertPropMissing("threshold.adjustment")
	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionInvoices)))
	submit(t, client.ActingAs(&user), http.MethodPut, path, map[string]any{"year": 2026, "amount": "1", "note": "No permission"}).AssertForbidden()
	client.AssertDatabaseCount("vat_turnover_adjustments", 0)
}

func TestEuroCreditRefundReversesOnlyTheOriginalLocalVAT(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	bank := newBankAccount(s.web, "EUR")
	sale := s.create(t, map[string]any{
		"currency": "EUR", "exchange_rate": "25",
		"lines": []any{line("Service", "2", "50", "21")},
	})
	credit := s.create(t, map[string]any{
		"currency": "EUR", "exchange_rate": "25",
		"document_type": "correction", "corrected_invoice_id": sale.ID, "note": "Rebate",
		"lines": []any{line("Discount", "1", "-20", "21")},
	})
	for _, tc := range []struct{ amount, local, remaining, vat, net string }{
		{"-4", "-100", "-20.20", "-100.00", "0.00"},
		{"-20.20", "-507.02", "0.00", "-105.00", "-502.02"},
	} {
		s.api.PostJSON(s.on(credit.ID, "/payments"), map[string]any{
			"amount": tc.amount, "paid_on": "2026-11-05", "bank_account_id": bank.ID, "local_amount": tc.local,
		}).AssertCreated().AssertJSONPath("remaining", tc.remaining)
		reportPage(s.web, "?year=2026&basis=paid&vat=vat_only").AssertProp("report.totals.income", tc.vat)
		reportPage(s.web, "?year=2026&basis=paid&vat=without_vat").AssertProp("report.totals.income", tc.net)
	}
}
