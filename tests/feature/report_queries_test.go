package feature_test

import (
	"net/http"
	"testing"
)

func rankedContact(c contact, amount string, count int) []any {
	return []any{map[string]any{"contact_id": c.ID, "name": c.Name, "amount": amount, "count": count}}
}

func TestRankingFiltersSeparatePaidSuppliersFromOverdueCreditors(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := asseco(t, client)
	record(t, client, expenseForm(supplier.ID, map[string]any{"due_on": "2026-12-02"}))
	record(t, client, expenseForm(supplier.ID, map[string]any{"due_on": "2026-12-03"}))
	buy(t, client, supplier.ID, "2026-11-02", "40")
	record(t, client, expenseForm(supplier.ID, map[string]any{"due_on": "2026-12-02", "tax_deductible": false}))
	paid := buy(t, client, supplier.ID, "2026-11-02", "50")
	onExpense(t, client, http.MethodPost, paid.ID, "/paid", nil, "EXPENSE_PAID")

	other := stranger(client.NewBrowser())
	record(t, other, expenseForm(asseco(t, other).ID, map[string]any{"due_on": "2026-12-02"}))

	client.Get("/reports/rankings?year=2026").AssertOK().
		AssertProp("rankings.suppliers", rankedContact(supplier, "2090.00", 4)).
		AssertProp("rankings.creditors", rankedContact(supplier, "2040.00", 3))
	client.Get("/reports/rankings?year=2026&suppliers=1&creditors=1").AssertOK().
		AssertProp("rankings.suppliers", rankedContact(supplier, "50.00", 1)).
		AssertProp("rankings.creditors", rankedContact(supplier, "1000.00", 1))
}

func TestCustomerRankingsCountEachAdvanceOnceAndExcludeDebtDueToday(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	advance := sell(t, client, buyer.ID, "2026-11-01", "500", map[string]any{"document_type": "proforma", "proforma_followup": "final_invoice_paid"})
	onInvoice(t, client, http.MethodPost, advance.ID, "/payments", map[string]any{"paid_on": "2026-11-02", "amount": "500"}).
		AssertProp("invoice.status", "paid")
	sell(t, client, buyer.ID, "2026-11-01", "100", map[string]any{"due_on": "2026-12-02"})
	deposit := sell(t, client, buyer.ID, "2026-11-01", "100", map[string]any{"document_type": "proforma", "proforma_followup": "final_invoice"})
	onInvoice(t, client, http.MethodPost, deposit.ID, "/payments", map[string]any{"paid_on": "2026-11-02", "amount": "100"}).AssertProp("invoice.status", "paid")
	final := sell(t, client, buyer.ID, "2026-11-03", "300", map[string]any{"due_on": "2026-12-03", "proforma_id": deposit.ID})
	invoicePage(client, final.ID).AssertProp("invoice.payable", "200.00")

	other := stranger(client.NewBrowser())
	sell(t, other, asseco(t, other).ID, "2026-11-01", "900", map[string]any{"due_on": "2026-12-02"})

	client.Get("/reports/rankings?year=2026").AssertOK().
		AssertProp("rankings.customers", rankedContact(buyer, "900.00", 4)).
		AssertProp("rankings.debtors", rankedContact(buyer, "300.00", 2))
	client.Get("/reports/rankings?year=2026&customers=1&debtors=1").AssertOK().
		AssertProp("rankings.customers", rankedContact(buyer, "500.00", 1)).
		AssertProp("rankings.debtors", rankedContact(buyer, "100.00", 1))
}
