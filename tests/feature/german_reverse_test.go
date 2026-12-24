package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
)

func TestGermanEUReverseChargeRequiresBothVATIDsBeforeIssueOrActivation(t *testing.T) {
	for _, tc := range []struct {
		name          string
		seller, buyer any
	}{
		{"complete", "DE111111125", "ATU12345675"},
		{"seller has only a Steuernummer", nil, "ATU12345675"},
		{"buyer has no ID", "DE111111125", nil},
		{"buyer uses a German ID", "DE111111125", "DE123456788"},
		{"buyer uses a non-EU ID", "DE111111125", "GB844281425"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, "DE")
			if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"vat_mode": "vat_payer", "vat_no": tc.seller}); err != nil {
				t.Fatal(err)
			}
			buyer := addContact(t, client, map[string]any{"country": "AT", "name": "Kunde", "city": "Wien", "zip": "1010"})
			if _, err := db.Table("contacts").WhereEq("id", buyer.ID).Update(client.Context(), db.Values{"vat_no": tc.buyer}); err != nil {
				t.Fatal(err)
			}
			sale := map[string]any{"currency": "EUR", "transferred_tax_liability": true, "lines": []any{line("Consulting", "1", "100", "0")}}
			invoice := invoiceForm(buyer.ID, sale)
			schedule := recurringForm(buyer.ID, sale)
			if tc.name == "complete" {
				issued(t, client, invoice).AssertProp("invoice.total", "100.00").AssertProp("invoice.vat_total", "0.00")
				saveGenerator(t, client, schedule)
				return
			}
			submit(t, client.From("/invoices/create"), http.MethodPost, "/invoices", invoice).AssertInvalid("transferred_tax_liability")
			submit(t, client.From("/generators/create"), http.MethodPost, "/generators", schedule).AssertInvalid("transferred_tax_liability")
			client.AssertDatabaseCount("invoices", 0)
			client.AssertDatabaseCount("generators", 0)
		})
	}
}
