package feature_test

import (
	"net/http"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDashboardChartsShareFiguresByReportingBasis(t *testing.T) {
	var reads tests.QueryCounter
	client := tests.New(t, &reads)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	partly := sell(t, client, buyer.ID, "2026-12-01", "500.71", map[string]any{"taxable_fulfillment_due": "2026-11-30"})
	onInvoice(t, client, http.MethodPost, partly.ID, "/payments", map[string]any{"paid_on": "2026-12-02", "amount": "200.23"})
	paid := sell(t, client, buyer.ID, "2026-12-01", "100", map[string]any{"lines": []any{line("Práce", "1", "100", "21")}})
	onInvoice(t, client, http.MethodPost, paid.ID, "/payments", map[string]any{"paid_on": "2026-12-02", "amount": "121"})
	buy(t, client, buyer.ID, "2026-12-01", "20.17")

	charts := func(variants ...string) int {
		t.Helper()
		widgets := make([]any, 0, len(variants))
		for _, variant := range variants {
			widgets = append(widgets, map[string]any{"content": "chart", "variant": variant})
		}
		submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": widgets}).AssertRedirect("/dashboard")
		page := dashboardPage(client, "").AssertDeferred("chart_issued_on_with_unpaid")
		before := reads.Count()
		result := page.LoadDeferredProps().AssertProp("chart_issued_on_with_unpaid.variant", "issued_on_with_unpaid").
			AssertProp("chart_issued_on_with_unpaid.buckets.5", map[string]any{"key": "2026-12", "income": "600.71", "expenses": "20.17", "profit": "580.54", "unpaid": "300.48"})
		if len(variants) > 1 {
			result.AssertProp("chart_issued_on.variant", "issued_on").
				AssertProp("chart_issued_on.buckets.5", map[string]any{"key": "2026-12", "income": "600.71", "expenses": "20.17", "profit": "580.54", "unpaid": "0.00"})
		}
		if len(variants) == 5 {
			result.AssertProp("chart_paid_on.variant", "paid_on").AssertProp("chart_paid_on.buckets.5.income", "300.23").
				AssertProp("chart_taxable_fulfillment_due.variant", "taxable_fulfillment_due").AssertProp("chart_taxable_fulfillment_due.buckets.4.income", "500.71").
				AssertProp("chart_taxable_fulfillment_due.buckets.5.income", "100.00").
				AssertProp("chart_cashflow.variant", "cashflow").AssertProp("chart_cashflow.buckets.5.income", "321.23")
		}
		return reads.Count() - before
	}
	one := charts("issued_on_with_unpaid")
	both := charts("issued_on_with_unpaid", "issued_on")
	dashboardPage(client, "?issued_on_with_unpaid=years&issued_on=quarters").LoadDeferredProps().
		AssertProp("chart_issued_on_with_unpaid.period", "years").AssertProp("chart_issued_on.buckets.5.key", "2026-Q4")
	dashboardPage(client, "?issued_on=bad").ReloadOnly("chart_issued_on").
		AssertProp("chart_issued_on.period", "months").AssertPropMissing("chart_issued_on_with_unpaid")
	if both > one {
		t.Fatalf("adding a second chart on the same ledger raised reads from %d to %d", one, both)
	}
	charts("issued_on_with_unpaid", "issued_on", "paid_on", "taxable_fulfillment_due", "cashflow")
}

func TestTheDashboardLoadsOpenDocumentsOnceForVisiblePanels(t *testing.T) {
	var reads tests.QueryCounter
	client := tests.New(t, &reads)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")
	client = client.ActingAs(&user)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	sell(t, client, buyer.ID, "2026-12-01", "500", nil)
	buy(t, client, buyer.ID, "2026-12-01", "20.17")
	submit(t, client, http.MethodPut, "/dashboard/layout", map[string]any{"widgets": []any{
		map[string]any{"content": "unpaid_invoices_and_expenses"}, map[string]any{"content": "expected_cashflow"},
	}}).AssertRedirect("/dashboard")

	page := dashboardPage(client, "").AssertDeferred("unpaid", "cashflow")
	invoices, expenses := reads.CountFrom("invoices"), reads.CountFrom("expenses")
	page.LoadDeferredProps().AssertProp("unpaid.expenses.unpaid", "20.17").AssertProp("cashflow.totals.income", "500.00")
	if i, e := reads.CountFrom("invoices")-invoices, reads.CountFrom("expenses")-expenses; i != 1 || e != 1 {
		t.Errorf("loading unpaid and cashflow took %d invoice and %d expense reads", i, e)
	}

	reader := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(reader, models.RoleRead)).State(onlySections(models.SectionInvoices)))
	page = dashboardPage(client.ActingAs(&reader), "").AssertDeferred("unpaid")
	expenses = reads.CountFrom("expenses")
	page.LoadDeferredProps().AssertPropMissing("cashflow").AssertProp("unpaid.expenses", nil).AssertProp("unpaid.invoices.unpaid", "500.00")
	if reads.CountFrom("expenses") != expenses {
		t.Error("an invoices-only dashboard read expenses")
	}
}
