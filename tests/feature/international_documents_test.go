package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
)

func TestCompaniesCanIssueAndPayDocumentsWithoutLocalFilings(t *testing.T) {
	for _, tc := range []struct{ country, currency, rate, local string }{
		{"DE", "EUR", "0.9", "90"},
		{"EE", "EUR", "0.9", "90"},
		{"US", "USD", "1", "100"},
	} {
		t.Run(tc.country, func(t *testing.T) {
			client, _ := ownerClient(t)
			localPayment := tc.local
			fx := httpclienttest.New(client).PreventStrayRequests()
			if tc.country == "DE" {
				localPayment = "80.00"
				fx.Respond("https://www.ecb.europa.eu/stats/eurofxref/eurofxref-hist-90d.xml", httpclienttest.Text(`<Envelope xmlns="http://www.ecb.int/vocabulary/2002-08-01/eurofxref"><Cube><Cube time="2026-11-03"><Cube currency="USD" rate="1.25"/></Cube></Cube></Envelope>`))
			}
			submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"country": tc.country, "name": "Seller"}).AssertRedirect("/dashboard").AssertProp("account.country", tc.country)
			buyer := addContact(t, client, map[string]any{"country": tc.country, "name": "Customer"})
			supplier := addContact(t, client, map[string]any{"country": tc.country, "name": "Supplier", "type": "supplier"})
			client.Get("/invoices/create").AssertOK().AssertProp("values.currency", tc.currency)
			lines := []any{line("Service", "2.5", "40", "0")}
			input := map[string]any{"currency": "USD", "exchange_rate": tc.rate, "lines": lines}
			inv := issue(t, client, invoiceForm(buyer.ID, input))
			client.AssertDatabaseHas("invoices", db.Values{"id": inv.ID, "total": "100", "total_local": tc.local, "payment_reference": nil})
			payment := map[string]any{"paid_on": "2026-11-03", "amount": "100"}
			onInvoice(t, client, http.MethodPost, inv.ID, "/payments", payment).AssertProp("invoice.status", "paid")
			est := offer(t, client, estimateForm(buyer.ID, input))
			client.AssertDatabaseHas("estimates", db.Values{"id": est.ID, "total": "100", "total_local": tc.local})
			cost := record(t, client, expenseForm(supplier.ID, input))
			client.AssertDatabaseHas("expenses", db.Values{"id": cost.ID, "total": "100", "total_local": tc.local})
			onExpense(t, client, http.MethodPost, cost.ID, "/payments", payment, "PAYMENT_RECORDED").AssertProp("expense.status", "paid")
			if tc.currency != "USD" {
				client.AssertDatabaseHas("invoice_payments", db.Values{"invoice_id": inv.ID, "local_amount": localPayment})
				client.AssertDatabaseHas("expense_payments", db.Values{"expense_id": cost.ID, "local_amount": localPayment})
			}
		})
	}
}

func TestGermanCompanyInvoicesReconcileWithTheirConvertedTaxRows(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Seller", "country": "DE", "vat_mode": "vat_payer", "vat_no": "DE123456788"}).AssertRedirect("/dashboard")
	buyer := addContact(t, client, map[string]any{"country": "DE", "name": "Customer"})
	form := invoiceForm(buyer.ID, map[string]any{"currency": "USD", "exchange_rate": "0.9137", "lines": []any{line("Consulting", "2.5", "123.456", "19"), line("Book", "3.25", "25.129", "7")}})
	issued(t, client, form).AssertProp("invoice.supplier.country", "DE").AssertProp("invoice.supplier.vat_no", "DE123456788").
		AssertProp("invoice.total", "454.67").AssertProp("invoice.subtotal_local", "356.62").AssertProp("invoice.vat_total_local", "58.80").AssertProp("invoice.total_local", "415.42").
		AssertProp("invoice.vat_rows.0.base_local", "282.00").AssertProp("invoice.vat_rows.0.vat_local", "53.58").
		AssertProp("invoice.vat_rows.1.base_local", "74.62").AssertProp("invoice.vat_rows.1.vat_local", "5.22")
}

func TestForeignCompaniesCannotSaveCzechDocumentFields(t *testing.T) {
	for _, country := range []string{"DE", "PT"} {
		t.Run(country, func(t *testing.T) {
			foreignCompanyCannotSaveCzechDocumentFields(t, country)
		})
	}
}

func foreignCompanyCannotSaveCzechDocumentFields(t *testing.T, country string) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Seller", "country": country}).AssertRedirect("/dashboard")
	if country == "DE" {
		saveCompany(t, client, map[string]any{"country": "DE", "vat_mode": "non_vat_payer", "vat_no": nil, "identities": []any{map[string]any{"type": "de-tax-number", "code": "21/815/08150"}}})
	}
	buyer := addContact(t, client, map[string]any{"country": country, "name": "Customer"})
	for field, value := range map[string]any{"fiscalization": true, "reverse_charge_code": "3"} {
		submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", invoiceForm(buyer.ID, map[string]any{field: value})).AssertInvalid(field)
	}
	client.AssertDatabaseMissing("invoices", db.Values{"contact_id": buyer.ID})
	supplier := addContact(t, client, map[string]any{"country": country, "name": "Supplier", "type": "supplier"})
	for field, value := range map[string]any{"vat_deduction_percent": 60, "reverse_charge_code": "3"} {
		submit(t, client.From("/expenses/create"), http.MethodPost, "/expenses", expenseForm(supplier.ID, map[string]any{field: value})).AssertInvalid(field)
	}
	client.AssertDatabaseMissing("expenses", db.Values{"contact_id": supplier.ID})
	lookUpOnForm(client, "/invoices/create", "nextNumber", map[string]any{"issued_on": "2026-11-02"}).AssertProp("nextNumber.payment_reference", "")
	inv := issue(t, client, invoiceForm(buyer.ID, map[string]any{"payment_reference": "001234"}))
	onInvoice(t, client, http.MethodPost, inv.ID, "/paid", nil).AssertProp("invoice.payment_reference", "001234").AssertProp("invoice.payments.0.payment_reference", "001234")
	cost := record(t, client, expenseForm(supplier.ID, map[string]any{"payment_reference": "001235"}))
	client.AssertDatabaseHas("expenses", db.Values{"id": cost.ID, "payment_reference": "001235"})
}

func TestDocumentTotalsUseEachCurrencysMinorUnits(t *testing.T) {
	for _, tc := range []struct{ country, currency, rate, price, total, local string }{
		{"KW", "KWD", "1", "1.234", "1.234", "1.234"},
		{"KW", "USD", "0.307", "1", "1.00", "0.307"},
		{"JP", "JPY", "1", "123", "123", "123"},
		{"PT", "KWD", "3", "0.307", "0.307", "0.92"},
	} {
		t.Run(tc.country+"-"+tc.currency, func(t *testing.T) {
			client, _ := ownerClient(t)
			submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Seller", "country": tc.country}).AssertRedirect("/dashboard")
			buyer := addContact(t, client, map[string]any{"country": tc.country, "name": "Customer"})
			form := map[string]any{"currency": tc.currency, "exchange_rate": tc.rate, "lines": []any{line("Service", "1", tc.price, "0")}}
			issued(t, client, invoiceForm(buyer.ID, form)).AssertProp("invoice.total", tc.total).AssertProp("invoice.total_local", tc.local).
				AssertProp("invoice.remaining", tc.total).AssertProp("invoice.remaining_local", tc.local)
		})
	}
}

func TestReportsReconcileThreePlaceAmounts(t *testing.T) {
	s := newInvoicesAPI(t)
	companyIn(t, s.web, s.account, "KW")
	bank := newBankAccount(s.web, "KWD")
	form := map[string]any{"currency": "KWD", "lines": []any{line("Service", "1", "0.307", "0")}}
	inv := s.create(t, form)
	exp := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, form))
	for _, path := range []string{s.on(inv.ID, ""), s.path("/expenses/" + itoa(exp.ID))} {
		for _, amount := range []string{"0.101", "0.206"} {
			s.api.PostJSON(path+"/payments", map[string]any{"amount": amount, "paid_on": "2026-11-03", "bank_account_id": bank.ID}).AssertCreated()
		}
	}
	for _, basis := range []string{"issued", "paid"} {
		for _, view := range []string{"with_vat", "without_vat"} {
			reportPage(s.web, "?year=2026&basis="+basis+"&vat="+view).AssertProp("report.totals.income", "0.307").AssertProp("report.totals.expenses", "0.307").AssertProp("report.totals.result", "0.000")
		}
	}
}

func TestDealValuesAndGoalsUseTheCompanyCurrency(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "KW")
	buyer := dealContact(client, account, "Customer")
	flowID := newDealFlow(t, client, "Projects")
	openDeal(t, client, map[string]any{"name": "Local", "contact_id": buyer.ID, "deal_flow_id": flowID, "amount": "0.307", "currency": "KWD"})
	openDeal(t, client, map[string]any{"name": "Export", "contact_id": buyer.ID, "deal_flow_id": flowID, "amount": "1", "currency": "USD", "exchange_rate": "0.307"})
	client.Get("/deal-board").AssertOK().AssertProp("board.columns.0.total", "0.614")
	submit(t, client, http.MethodPut, "/reports/goals/2026", map[string]any{"basis": "paid", "months": []any{
		map[string]any{"month": 1, "incomes": "0.307", "expenses": "0.100"},
	}}).AssertRedirect("/reports/goals?year=2026").AssertProp("goals.series.profits.total.plan", "0.207")
}
