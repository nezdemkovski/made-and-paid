package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
)

func TestExpenseBankCodesAreCheckedBeforeSavingOrGenerating(t *testing.T) {
	for _, tc := range []struct {
		path, table string
		form        func(int64, map[string]any) map[string]any
	}{
		{"/expenses", "expenses", expenseForm},
		{"/expense-generators", "expense_generators", expenseGeneratorForm},
	} {
		t.Run(tc.table, func(t *testing.T) {
			s := newInvAPISession(t)
			supplier := s.contact("Supplier")
			list := s.base + tc.path
			bad := map[string]any{"iban": "CZ6508000000192000145398", "swift_bic": "BAD"}
			invalid := tc.form(supplier.ID, bad)
			submit(t, s.web.From(tc.path+"/create"), http.MethodPost, tc.path, invalid).AssertRedirectBackWithErrors("iban", "swift_bic")
			invAPIInvalid(s.api.PostJSON(list, invalid), "iban", "swift_bic")
			s.guest.AssertDatabaseCount(tc.table, 0)
			s.guest.AssertDatabaseCount("expenses", 0)

			const iban, bic = "CZ6508000000192000145399", "FIOBCZPP"
			id := invCreatedID(s.api.PostJSON(list, tc.form(supplier.ID, map[string]any{"iban": iban, "swift_bic": bic})).AssertCreated())
			path := tc.path + "/" + itoa(id)
			submit(t, s.web.From(path+"/edit"), http.MethodPut, path, invalid).AssertRedirectBackWithErrors("iban", "swift_bic")
			invAPIInvalid(s.api.PatchJSON(s.base+path, bad), "iban", "swift_bic")
			s.api.PatchJSON(s.base+path, map[string]any{"description": "Updated"}).AssertOK().AssertJSONPath("iban", iban).AssertJSONPath("swift_bic", bic)
			s.guest.AssertDatabaseHas(tc.table, db.Values{"id": id, "iban": iban, "swift_bic": bic})
			s.guest.AssertDatabaseHas("expenses", db.Values{"iban": iban, "swift_bic": bic})
			s.api.PatchJSON(s.base+path, map[string]any{"iban": nil, "swift_bic": ""}).AssertOK().AssertJSONPath("iban", nil).AssertJSONPath("swift_bic", nil)
			if tc.table == "expense_generators" {
				s.guest.TravelTo(day(t, "2027-01-03"))
				s.guest.Command("expenses:create-recurring").AssertSuccessful()
				s.guest.AssertDatabaseHas("expenses", db.Values{"generator_id": id, "issued_on": "2027-01-03", "iban": nil, "swift_bic": nil})
			}
		})
	}
}
