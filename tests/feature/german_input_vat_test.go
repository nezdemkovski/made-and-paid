package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestGermanExportsRequireReviewBeforeTreatingUnverifiedSupplierVATAsDomestic(t *testing.T) {
	for _, country := range []string{"DE", "AT"} {
		t.Run(country, func(t *testing.T) {
			c, a := ownerClient(t)
			c.TravelTo(day(t, "2026-12-24"))
			germanCompany(t, c, a)
			if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
				t.Fatal(err)
			}
			supplier := addContact(t, c, map[string]any{"country": country, "name": "Lieferant"})
			e := record(t, c, expenseForm(supplier.ID, map[string]any{"issued_on": "2026-11-01", "currency": "EUR", "lines": []any{line("Purchase", "1", "100", "19")}, "tags": []string{"EUR-229"}}))
			onExpense(t, c, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-07", "amount": "119"}, "PAYMENT_RECORDED")
			for _, tc := range []struct{ path, file, want string }{
				{"/reports/accounting/eur?year=2026", "Anlage-EUER.csv", "58;185;Abziehbare Vorsteuer;19,00"},
				{"/reports/accounting/datev?year=2026&month=11&chart=SKR03&advisor=1234&client=1", "EXTF_Buchungsstapel.csv", `4900;"0009";`},
			} {
				client := c.WithHeader("X-Account-ID", itoa(a.ID))
				if country == "AT" {
					client.GetJSON(tc.path).AssertStatus(422).AssertJSONPath("code", "GERMAN_ACCOUNTING_REVIEW")
					continue
				}
				files := zipped(t, client.Get(tc.path).AssertOK().Body)
				if !strings.Contains(files[tc.file], tc.want) {
					t.Fatal(files[tc.file])
				}
			}
		})
	}
}

func TestGermanEUPurchaseRequiresASupplierFromAnotherEUCountry(t *testing.T) {
	c, a := ownerClient(t)
	domestic := germanCompany(t, c, a)
	austrian := addContact(t, c, map[string]any{"country": "AT", "name": "Wien"})
	american := addContact(t, c, map[string]any{"country": "US", "name": "Boston"})
	form := expenseForm(austrian.ID, map[string]any{"currency": "EUR", "transferred_tax_liability": true, "eu_purchase": models.EUService, "lines": []any{line("Software", "1", "100", "19")}})
	record(t, c, form)
	for _, id := range []int64{domestic.ID, american.ID} {
		form["contact_id"] = id
		assertFlashedError(submit(t, c.From("/expenses/create"), http.MethodPost, "/expenses", form).AssertInvalid("eu_purchase"), "EU_PURCHASE_INVALID")
		c.AssertDatabaseCount("expenses", 1)
	}
}
