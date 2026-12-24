package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
)

func contactDetail(client *laraveltest.Client, id int64, query string) *webtest.Response {
	return client.Get("/contacts/" + itoa(id) + query).AssertOK().AssertInertia("Contacts/Show")
}

func TestAContactsPageSummarisesTheYearAndListsItsDocuments(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	other := addContact(t, client, map[string]any{"name": "Jiný s.r.o."})
	paid := sell(t, client, buyer.ID, "2026-01-10", "1000", nil)
	onInvoice(t, client, http.MethodPost, paid.ID, "/payments", map[string]any{"paid_on": "2026-01-30", "amount": "1000"})
	unpaid := sell(t, client, buyer.ID, "2026-03-05", "500", nil)
	inEur := sell(t, client, buyer.ID, "2026-03-20", "100", map[string]any{"currency": "EUR", "exchange_rate": "25"})
	cancelled := sell(t, client, buyer.ID, "2026-04-01", "70", nil)
	onInvoice(t, client, http.MethodPost, cancelled.ID, "/cancellation", nil)
	sell(t, client, buyer.ID, "2025-06-01", "300", nil)
	sell(t, client, other.ID, "2026-03-05", "999", nil)
	offer(t, client, estimateForm(buyer.ID, nil))
	saveGenerator(t, client, recurringForm(buyer.ID, map[string]any{"start_on": "2027-01-10"}))
	saveGenerator(t, client, generatorForm(buyer.ID, map[string]any{"name": "Šablona"}))
	flowID := newDealFlow(t, client, "Obchody")
	openDeal(t, client, map[string]any{"contact_id": buyer.ID, "name": "Nový web", "deal_flow_id": flowID, "amount": "50000"})

	page := contactDetail(client, buyer.ID, "").
		AssertDeferred("overview", "deals", "invoiceSections", "estimateSection", "generators", "expenseSections").
		AssertPropMissing("invoices").
		LoadDeferredProps().
		AssertProp("overview.year", 2026).AssertProp("overview.basis", "invoices").AssertProp("overview.with_vat", false).
		AssertProp("overview.chart.0", map[string]any{"month": 1, "amount": "1000.00"}).AssertProp("overview.chart.2.amount", "3000.00").
		AssertProp("overview.year_subtotal", "4000.00").AssertProp("overview.year_total", "4000.00").
		AssertProp("overview.document_count", 4).AssertProp("overview.documents_total", "4300.00").
		AssertProp("overview.average_payment_delay", 6).
		AssertProp("invoiceSections.0.scope", "unpaid").AssertProp("invoiceSections.0.count", 3).AssertProp("invoiceSections.0.total", "3300.00").
		AssertProp("invoiceSections.1.scope", "paid").AssertProp("invoiceSections.1.count", 1).AssertProp("invoiceSections.1.total", "1000.00").
		AssertProp("invoiceSections.2.scope", "cancelled").AssertProp("invoiceSections.2.total", nil).
		AssertProp("estimateSection.count", 1).AssertProp("deals.0.name", "Nový web").
		AssertProp("generators.recurring.0.name", "Hosting").AssertProp("generators.templates.0.name", "Šablona").
		AssertProp("expenseSections", []any{})
	if sections := page.Prop[[]any]("invoiceSections"); len(sections) != 3 {
		t.Fatalf("sections %d", len(sections))
	}
	contactDetail(client, buyer.ID, "?year=2025").LoadDeferredProps().AssertProp("overview.year_total", "300.00").AssertProp("overview.chart.5.amount", "300.00")

	contactDetail(client, buyer.ID, "").ReloadOnly("invoices").AssertProp("invoices.scope", "unpaid").AssertProp("invoices.count", 3).
		AssertProp("invoices.items.0.id", inEur.ID).AssertProp("invoices.items.1.id", unpaid.ID)
	contactDetail(client, buyer.ID, "?invoice_scope=paid").ReloadOnly("invoices").AssertProp("invoices.items.0.id", paid.ID)
	contactDetail(client, buyer.ID, "").ReloadOnly("estimates").AssertProp("estimates.count", 1)

	assertErrorPage(stranger(client).Get("/contacts/"+itoa(buyer.ID)), http.StatusNotFound)
}

func TestASuppliersPageCountsExpenses(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	supplier := addContact(t, client, map[string]any{"name": "Dodavatel s.r.o.", "type": "supplier"})
	partial := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-02-01", "due_on": "2026-02-15", "lines": []any{line("Nájem", "1", "400", "0")}}))
	onExpense(t, client, http.MethodPost, partial.ID, "/payments", map[string]any{"paid_on": "2026-02-03", "amount": "150"}, "PAYMENT_RECORDED")
	paid := record(t, client, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-03-01", "due_on": "2026-03-10", "lines": []any{line("Nájem", "1", "600", "0")}}))
	submit(t, client, http.MethodPost, "/expenses/"+itoa(paid.ID)+"/paid", map[string]any{"paid_on": "2026-03-20"})

	contactDetail(client, supplier.ID, "").LoadDeferredProps().
		AssertProp("overview.basis", "expenses").AssertProp("overview.year_total", "1000.00").AssertProp("overview.average_payment_delay", 10).
		AssertProp("expenseSections.0.scope", "unpaid").AssertProp("expenseSections.0.count", 1).AssertProp("expenseSections.0.total", "250.00").
		AssertProp("expenseSections.1.scope", "all").AssertProp("expenseSections.1.count", 2).AssertProp("expenseSections.1.total", "1000.00").
		AssertProp("invoiceSections", []any{})
	contactDetail(client, supplier.ID, "?expense_scope=all").ReloadOnly("expenses").AssertProp("expenses.count", 2).AssertProp("expenses.items.0.id", paid.ID)

	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)).State(onlySections(models.SectionExpenses)))
	contactDetail(client.ActingAs(&user), supplier.ID, "").AssertDeferred("overview", "deals", "expenseSections").LoadDeferredProps().
		AssertProp("expenseSections.0.count", 1).AssertPropMissing("invoiceSections").AssertPropMissing("estimateSection").AssertPropMissing("generators")
}

func TestContactFiguresRespectTheMembersDocumentSections(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	buyer := asseco(t, client)
	supplier := addContact(t, client, map[string]any{"name": "Supplier", "type": "supplier"})
	both := addContact(t, client, map[string]any{"name": "Both", "type": "both"})
	sell(t, client, buyer.ID, "2026-03-05", "500", nil)
	sell(t, client, both.ID, "2026-03-05", "250", nil)
	buy(t, client, supplier.ID, "2026-03-05", "100")

	reader := func(section models.Section) *laraveltest.Client {
		user := client.Create(factories.User)
		client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleRead), onlySections(section)))
		return client.NewBrowser().ActingAs(&user)
	}
	expenses := reader(models.SectionExpenses)
	contactDetail(expenses, supplier.ID, "").LoadDeferredProps().AssertProp("overview.year_total", "100.00")
	contactDetail(expenses, buyer.ID, "").LoadDeferredProps().AssertPropMissing("overview")
	contactDetail(expenses, both.ID, "?year=2026").ReloadOnly("overview").AssertPropMissing("overview")

	invoices := reader(models.SectionInvoices)
	contactDetail(invoices, buyer.ID, "").LoadDeferredProps().AssertProp("overview.year_total", "500.00")
	contactDetail(invoices, both.ID, "?year=2026").ReloadOnly("overview").AssertProp("overview.year_total", "250.00")
	contactDetail(invoices, supplier.ID, "").LoadDeferredProps().AssertPropMissing("overview")
}

func TestContactRevenueIncludesCorrectionsAndSeparatesRefundsFromUnpaidBalances(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	original := sell(t, client, buyer.ID, "2026-11-02", "1000", nil)
	onInvoice(t, client, http.MethodPost, original.ID, "/payments", map[string]any{"paid_on": "2026-11-03", "amount": "900"})
	sell(t, client, buyer.ID, "2026-11-25", "-30", map[string]any{"document_type": "correction", "corrected_invoice_id": original.ID, "note": "Refund", "due": 1})
	contactDetail(client, buyer.ID, "").LoadDeferredProps().AssertProp("overview.year_subtotal", "970.00").AssertProp("overview.chart.10.amount", "970.00").AssertProp("invoiceSections.0.total", "100.00").AssertProp("invoiceSections.1.scope", "refunds").AssertProp("invoiceSections.1.total", "30.00")
}
