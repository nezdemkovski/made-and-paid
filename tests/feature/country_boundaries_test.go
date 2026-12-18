package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/jobs"
)

func TestRegistryUpdatesRequireACompanyWithThatRegistry(t *testing.T) {
	for _, country := range []string{"DE", "US"} {
		t.Run(country, func(t *testing.T) {
			o := newAPIOwner(t)
			companyIn(t, o.guest, o.account, country)
			api := apiAs(t, o, &o.user)
			path := accountPath(o.account, "/contacts")
			c := api.PostJSON(path, map[string]any{"country": "CZ", "name": "Buyer", "registration_no": "27082440"}).AssertCreated().JSON[contact]()
			change := map[string]any{"country": "CZ", "name": "Changed", "update_from_ares": true}
			assertAPIError(api.PatchJSON(path+"/"+itoa(c.ID), change), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
			assertAPIError(api.PostJSON(path, change), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
			o.guest.AssertDatabaseMissing("contacts", db.Values{"account_id": o.account.ID, "name": "Changed"})
			fx := httpclienttest.New(o.guest)
			o.guest.Command("contacts:refresh-ares").AssertSuccessful()
			o.guest.Attempt(jobs.RefreshAresContact{AccountID: o.account.ID, ContactID: c.ID}).AssertSucceeded()
			fx.AssertNothingSent()
			o.guest.AssertDatabaseHas("contacts", db.Values{"id": c.ID, "name": "Buyer", "update_from_ares": nil})
		})
	}
}

func TestCompanySettingsExcludeUnsupportedRegistryUpdates(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "US")
	client.Get("/settings/documents").AssertOK().AssertProp("registryModes", []any{}).AssertProp("settings.registry_updates", "disabled")
	form := documentsForm(map[string]any{"registry_updates": "on", "default_vat_rate": 0})
	submit(t, client, http.MethodPut, "/settings/documents", form).AssertInvalid("registry_updates")
	client.AssertDatabaseHas("document_settings", db.Values{"account_id": account.ID, "due": 14})
}

func TestReportSettingsOnlySendApplicableLimits(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	client.Get("/settings/reports").AssertOK().AssertProp("settings", map[string]any{"goal_basis": "issued"})
	submit(t, client.From("/settings/reports"), http.MethodPatch, "/settings/reports", map[string]any{"goal_basis": "paid"}).AssertProp("settings", map[string]any{"goal_basis": "paid"})
}

func TestAPIUsesIssuerCapabilitiesEvenWithACzechCounterparty(t *testing.T) {
	for _, country := range []string{"DE", "US"} {
		t.Run(country, func(t *testing.T) {
			s := newInvoicesAPI(t)
			companyIn(t, s.guest, s.account, country)
			invoice := s.create(t, map[string]any{"lines": []any{line("Service", "1", "100", "0")}})
			assertAPIError(s.api.PatchJSON(s.on(invoice.ID, ""), map[string]any{"fiscalization": true, "note": "Changed"}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
			s.guest.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "fiscalization": false})
			s.guest.AssertDatabaseMissing("invoices", db.Values{"id": invoice.ID, "note": "Changed"})
			expense := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, nil))
			path := s.path("/expenses/" + itoa(expense.ID))
			assertAPIError(s.api.PatchJSON(path, map[string]any{"vat_deduction_percent": 60}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
			s.api.Get(path + "/isdoc").AssertNotFound()
			s.api.Get(path).AssertOK()
		})
	}
}

func TestRegistryUpdatesFollowTheContactsCountry(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user)
	path := accountPath(o.account, "/contacts")
	c := api.PostJSON(path, map[string]any{"country": "CZ", "name": "Buyer", "update_from_ares": true}).AssertCreated().JSON[contact]()
	record := path + "/" + itoa(c.ID)
	api.PatchJSON(record, map[string]any{"name": "Renamed"}).AssertOK().AssertJSONPath("update_from_ares", true)
	api.PatchJSON(record, map[string]any{"country": "DE"}).AssertOK().AssertJSONPath("update_from_ares", nil)
	assertAPIError(api.PatchJSON(record, map[string]any{"update_from_ares": true}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
	assertAPIError(api.PostJSON(path, map[string]any{"country": "DE", "name": "Foreign", "update_from_ares": true}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": c.ID, "country": "DE", "update_from_ares": nil})
	o.guest.AssertDatabaseMissing("contacts", db.Values{"account_id": o.account.ID, "name": "Foreign"})
	api.PatchJSON(record, map[string]any{"country": "CZ", "update_from_ares": true}).AssertOK().AssertJSONPath("update_from_ares", true)
}
