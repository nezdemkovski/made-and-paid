package feature_test

import (
	"net/http"
	"reflect"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

type documentPreview struct {
	Subtotal                string   `json:"subtotal"`
	VatTotal                string   `json:"vat_total"`
	Total                   string   `json:"total"`
	VatRows                 []any    `json:"vat_rows"`
	LineAmounts             []string `json:"line_amounts"`
	TransferredTaxLiability bool     `json:"transferred_tax_liability"`
}

func previewOn(t *testing.T, client *laraveltest.Client, path string, form map[string]any) documentPreview {
	t.Helper()
	p := lookUpOnForm(client, path, "preview", form).AssertPropMissing("preview.error").Prop[documentPreview]("preview")
	if p.Total == "" {
		t.Fatalf("%s gave no preview", path)
	}
	return p
}

func TestATemplatePreviewsTheTotalsOfTheInvoiceItWillIssue(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	buyer := asseco(t, client)
	lines := map[string]any{"lines": mixedRateLines(), "round_total": true}

	invoice := previewOn(t, client, "/invoices/create", invoiceForm(buyer.ID, withFields(lines, map[string]any{"issued_on": "2026-12-03"})))
	template := previewOn(t, client, "/generators/create", generatorForm(buyer.ID, lines))
	recurring := previewOn(t, client, "/generators/create", recurringForm(buyer.ID, withFields(lines, map[string]any{"start_on": "2026-12-03"})))
	if !reflect.DeepEqual(template, invoice) || !reflect.DeepEqual(recurring, invoice) {
		t.Fatalf("template %+v, recurring %+v, invoice %+v", template, recurring, invoice)
	}
	if invoice.Total != "4170.00" || len(invoice.LineAmounts) != 4 {
		t.Fatalf("invoice preview %+v", invoice)
	}

	g := saveGenerator(t, client, generatorForm(buyer.ID, nil))
	edit := previewOn(t, client, "/generators/"+itoa(g.ID)+"/edit", generatorForm(buyer.ID, lines))
	if !reflect.DeepEqual(edit, invoice) {
		t.Fatalf("edit preview %+v", edit)
	}
	client.AssertDatabaseCount("invoices", 0)
	client.AssertDatabaseCount("generators", 1)
}

func TestARecurringExpensePreviewsTheTotalsOfTheExpenseItWillRecord(t *testing.T) {
	client, _ := ownerClient(t)
	client.TravelTo(day(t, "2026-12-03"))
	becomeVatPayer(t, client)
	supplier := asseco(t, client)
	lines := map[string]any{"lines": mixedRateLines(), "vat_price_mode": "from_total_with_vat"}

	expense := previewOn(t, client, "/expenses/create", expenseForm(supplier.ID, withFields(lines, map[string]any{"issued_on": "2026-12-03"})))
	recurring := previewOn(t, client, "/expense-generators/create", expenseGeneratorForm(supplier.ID, lines))
	if !reflect.DeepEqual(recurring, expense) || expense.Total == "0.00" || len(expense.LineAmounts) != 4 {
		t.Fatalf("recurring %+v, expense %+v", recurring, expense)
	}

	g := saveExpenseGenerator(t, client, expenseGeneratorForm(supplier.ID, nil))
	edit := previewOn(t, client, "/expense-generators/"+itoa(g.ID)+"/edit", expenseGeneratorForm(supplier.ID, lines))
	if !reflect.DeepEqual(edit, expense) {
		t.Fatalf("edit preview %+v", edit)
	}
	client.AssertDatabaseCount("expense_generators", 1)
}

func TestTheRecurringFormsKnowTheVatStatusRatesAndExchangeRate(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPost, "/settings/exchange-rates", map[string]any{"currency": "EUR", "rate": "24.355"}).AssertRedirect("/settings/exchange-rates")

	client.Get("/generators/create").AssertOK().AssertProp("documentDefaults.charges_vat", false).
		AssertProp("documentDefaults.vat_payer", false).AssertProp("vatRates", []int{21, 12, 0}).AssertPropMissing("preview")
	client.Get("/expense-generators/create").AssertOK().AssertProp("documentDefaults.charges_vat", true).
		AssertProp("documentDefaults.vat_rate", 21).AssertProp("documentDefaults.unit_name", "").
		AssertProp("vatRates", []int{21, 12, 0}).AssertPropMissing("preview")

	for _, path := range []string{"/generators/create", "/expense-generators/create"} {
		lookUpOnForm(client, path, "exchangeRate", map[string]any{"rate_currency": "eur"}).
			AssertProp("exchangeRate.currency", "EUR").AssertProp("exchangeRate.rate", "24.355000").AssertProp("exchangeRate.fixed", true)
		lookUpOnForm(client, path, "exchangeRate", map[string]any{"rate_currency": "XYZ"}).
			AssertProp("exchangeRate.error.code", "CURRENCY_INVALID")
		lookUpOnForm(stranger(client), path, "exchangeRate", map[string]any{"rate_currency": "EUR"}).AssertProp("exchangeRate.rate", nil)
	}

	item := addStock(t, client, "SR-1", nil)
	addStock(t, stranger(client), "SR-2", nil)
	lookUpOnForm(client, "/generators/create", "inventorySuggestions", map[string]any{"line_search": "SR"}).
		AssertProp("inventorySuggestions.0.id", item.ID).AssertPropCount("inventorySuggestions", 1)
	lookUpOnForm(client, "/expense-generators/create", "inventorySuggestions", map[string]any{"line_search": "nic"}).
		AssertProp("inventorySuggestions", []any{})

	becomeVatPayer(t, client)
	client.Get("/generators/create").AssertProp("documentDefaults.charges_vat", true).AssertProp("documentDefaults.vat_rate", 21)
}

func TestTheRecurringFormsDoNotPreviewAnotherAccountsContact(t *testing.T) {
	client, _ := ownerClient(t)
	foreign := stranger(client)
	alien := addContact(t, foreign, map[string]any{"name": "Cizí odběratel"})

	lookUpOnForm(client, "/generators/create", "preview", generatorForm(alien.ID, nil)).AssertProp("preview.error.code", "CLIENT_NOT_FOUND")
	lookUpOnForm(client, "/expense-generators/create", "preview", expenseGeneratorForm(alien.ID, nil)).
		AssertProp("preview.error.code", "SUPPLIER_NOT_FOUND")
	client.AssertDatabaseCount("generators", 0)
	client.AssertDatabaseCount("expense_generators", 0)
	foreign.AssertDatabaseHas("contacts", db.Values{"id": alien.ID, "name": "Cizí odběratel"})
}

func TestTheBankAccountsPageOffersTheCurrencies(t *testing.T) {
	client, _ := ownerClient(t)
	client.Get("/bank/accounts").AssertOK().AssertInertia("Bank/Accounts/Index").AssertProp("currencies.0", "CZK").AssertProp("currencies.1", "EUR")
}

func withFields(a, b map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range a {
		out[k] = v
	}
	for k, v := range b {
		out[k] = v
	}
	return out
}
