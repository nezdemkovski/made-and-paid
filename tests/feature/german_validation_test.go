package feature_test

import (
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"go.laravel.com/db"

	"app/models"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
)

func TestGermanInvoiceValidationFiles(t *testing.T) {
	dir := os.Getenv("GERMAN_VALIDATION_DIR")
	if dir == "" {
		t.Skip("Run scripts/validate-german-invoices.sh with Postgres and Gotenberg")
	}
	client, account := ownerClient(t)
	buyer := germanCompany(t, client, account)
	save := func(name string, id int64) {
		t.Helper()
		number := invoicePage(client, id).Prop[string]("invoice.number")
		if number == "" {
			t.Fatalf("%s: missing issued number", name)
		}
		if err := os.WriteFile(filepath.Join(dir, name+".number"), []byte(number), 0600); err != nil {
			t.Fatal(err)
		}
		for format, ext := range map[country.FormatKey]string{xinvoice.FormatXRechnung: ".xml", xinvoice.FormatZUGFeRD: ".pdf"} {
			response := client.Get("/invoices/" + itoa(id) + "/exports/" + string(format)).AssertOK()
			if err := os.WriteFile(filepath.Join(dir, name+ext), []byte(response.Body), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
	export := func(name string, fields map[string]any, lines ...map[string]any) int64 {
		t.Helper()
		for _, item := range lines {
			item["unit_name"] = "Stk"
		}
		form := invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "language": "de", "order_number": "991-12345-67", "lines": lines})
		for key, value := range fields {
			form[key] = value
		}
		invoice := issue(t, client, form)
		save(name, invoice.ID)
		return invoice.ID
	}
	export("small-business", nil, line("Beratung", "10", "180", "0"))
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{"vat_no": "DE123456788", "vat_mode": models.VatModeVatPayer}); err != nil {
		t.Fatal(err)
	}
	original := export("mixed-rates", nil, line("Beratung", "10", "180", "19"), line("Buch", "1", "20", "7"))

	for _, tc := range []struct{ name, price string }{{"credit", "-10"}, {"debit", "10"}} {
		export(tc.name, map[string]any{"document_type": "correction", "corrected_invoice_id": original, "note": "Preiskorrektur"}, line("Beratung", "1", tc.price, "19"))
	}
	export("discount", nil, line("Beratung", "1", "100", "19"), line("Rabatt", "1", "-10", "19"))
	export("foreign", map[string]any{"currency": "USD", "exchange_rate": "0.9"}, line("Beratung", "1", "100", "19"))
	pro := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "language": "de", "order_number": "991-12345-67", "document_type": "proforma", "proforma_followup": "tax_document", "lines": []any{line("Beratung", "1", "100", "19")}}))
	onInvoice(t, client, http.MethodPost, pro.ID, "/payments", map[string]any{"paid_on": "2026-11-03", "amount": "119"}).AssertProp("invoice.status", "paid")
	docs := related(t, client, pro.ID, "tax_document")
	if len(docs) != 1 {
		t.Fatalf("advance documents: %v", docs)
	}
	save("advance", docs[0])
	export("final", map[string]any{"tax_document_ids": docs, "issued_on": "2026-12-03"}, line("Beratung", "1", "200", "19"))
	buyer = addContact(t, client, map[string]any{"country": "AT", "name": "Kunde AT", "street": "Ring 2", "city": "Wien", "zip": "1010", "email": "at@example.org", "vat_no": "ATU12345675"})
	export("reverse", map[string]any{"transferred_tax_liability": true}, line("Beratung", "1", "100", "0"))
	for _, tc := range []struct {
		name      string
		treatment models.VatTreatment
	}{{"intra", models.VatIntraCommunity}, {"export", models.VatExport}} {
		item := line("Lampe", "1", "100", "0")
		item["vat_treatment"] = tc.treatment
		export(tc.name, nil, item)
	}

	intra := line("Lampe", "1", "100", "0")
	intra["vat_treatment"] = models.VatIntraCommunity
	shipped := line("Buch", "1", "75", "0")
	shipped["vat_treatment"] = models.VatExport
	mixed := issue(t, client, invoiceForm(buyer.ID, map[string]any{"currency": "EUR", "language": "de", "order_number": "991-12345-67", "lines": []any{intra, shipped}}))
	for _, format := range []country.FormatKey{xinvoice.FormatXRechnung, xinvoice.FormatZUGFeRD} {
		client.GetJSON("/invoices/"+itoa(mixed.ID)+"/exports/"+string(format)).AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("code", "DOCUMENT_INVALID").AssertJSONPath("fault", "DOCUMENT_SPLIT_EXPORT_REQUIRED")
	}
}
