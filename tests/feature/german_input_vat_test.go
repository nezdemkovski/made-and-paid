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

func TestGermanPurchaseRatesWhenVATIsZero(t *testing.T) {
	for _, country := range []string{"AT", "DE"} {
		for _, tc := range []struct {
			name, amount string
			lines        []any
			postings     []string
		}{
			{"offset", "1200", []any{line("Books", "1", "1900", "7"), line("Credit", "1", "-700", "19")}, []string{`2033,00;"H";"EUR";;;;70002;4900;"0008";`, `833,00;"S";"EUR";;;;70002;4900;"0009";`}},
			{"rounded", "0.02", []any{line("Sample", "1", "0.02", "19")}, []string{`0,02;"H";"EUR";;;;70002;4900;"0009";`}},
			{"untaxed", "10", []any{line("Exempt", "1", "10", "0")}, []string{`10,00;"H";"EUR";;;;70002;4900;;`}},
		} {
			t.Run(country+"/"+tc.name, func(t *testing.T) {
				c, a := ownerClient(t)
				germanCompany(t, c, a)
				if _, err := db.Table("companies").WhereEq("account_id", a.ID).Update(c.Context(), db.Values{"vat_no": "DE111111125", "vat_mode": models.VatModeVatPayer}); err != nil {
					t.Fatal(err)
				}
				s := addContact(t, c, map[string]any{"country": country, "name": "Lieferant"})
				e := record(t, c, expenseForm(s.ID, map[string]any{"currency": "EUR", "lines": tc.lines, "tags": []string{"EUR-229"}}))
				onExpense(t, c, http.MethodPost, e.ID, "/payments", map[string]any{"paid_on": "2026-11-07", "amount": tc.amount}, "PAYMENT_RECORDED")
				client := c.WithHeader("X-Account-ID", itoa(a.ID))
				const datev = "/reports/accounting/datev?year=2026&month=11&chart=SKR03&advisor=1234&client=1"
				const eur = "/reports/accounting/eur?year=2026"
				if country == "AT" && tc.name != "untaxed" {
					for _, path := range []string{datev, eur} {
						client.GetJSON(path).AssertStatus(422).AssertJSONPath("code", "GERMAN_ACCOUNTING_REVIEW").AssertJSONPath("kind", "expense").AssertJSONPath("id", e.ID).AssertHeaderMissing("Content-Disposition")
					}
					return
				}
				batch := zipped(t, client.Get(datev).AssertOK().Body)["EXTF_Buchungsstapel.csv"]
				for _, want := range tc.postings {
					if !strings.Contains(batch, want) {
						t.Fatal(strings.Split(batch, "\r\n")[2:])
					}
				}
				worksheet := zipped(t, client.Get(eur).AssertOK().Body)["Anlage-EUER.csv"]
				if !strings.Contains(worksheet, "58;185;Abziehbare Vorsteuer;0,00") {
					t.Fatal(worksheet)
				}
			})
		}
	}
}
