package feature_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"

	"app/database/factories"
	"app/database/migrations"
	"app/jobs"
	"app/models"
)

func TestRegistryUpdatesRequireACompanyWithThatRegistry(t *testing.T) {
	for _, country := range []string{"DE", "US"} {
		t.Run(country, func(t *testing.T) {
			o := newAPIOwner(t)
			companyIn(t, o.guest, o.account, country)
			api := apiAs(t, o, &o.user)
			path := accountPath(o.account, "/contacts")
			c := api.PostJSON(path, map[string]any{"country": "CZ", "name": "Buyer", "identities": ico("27082440")}).AssertCreated().JSON[contact]()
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

func TestGermanReportSettingsKeepTheStartYearUntilExplicitlyCleared(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "DE")
	const path = "/settings/reports"
	client.Get(path).AssertOK().AssertProp("settings", map[string]any{"goal_basis": "issued", "business_start_year": nil})
	submit(t, client.From(path), http.MethodPut, path, map[string]any{"business_start_year": 2026}).AssertRedirect(path)
	submit(t, client.From(path), http.MethodPatch, path, map[string]any{"goal_basis": "paid"}).
		AssertProp("settings", map[string]any{"goal_basis": "paid", "business_start_year": 2026})

	for _, year := range []int{0, 1799, 2101} {
		submit(t, client.From(path), http.MethodPut, path, map[string]any{"business_start_year": year}).
			AssertRedirectBackWithErrors("business_start_year")
		client.AssertDatabaseHas("report_settings", db.Values{"account_id": account.ID, "business_start_year": 2026})
	}

	reader := joined(client, account, models.RoleRead)
	reader.Get(path).AssertOK().AssertProp("settings.business_start_year", 2026)
	assertErrorPage(submit(t, reader, http.MethodPut, path, map[string]any{"business_start_year": 2024}), http.StatusForbidden)
	client.AssertDatabaseHas("report_settings", db.Values{"account_id": account.ID, "business_start_year": 2026})

	submit(t, client.From(path), http.MethodPut, path, map[string]any{"business_start_year": nil}).AssertRedirect(path)
	client.Get(path).AssertProp("settings", map[string]any{"goal_basis": "paid", "business_start_year": nil})
}

func TestReportSettingsRejectStartYearOutsideGermany(t *testing.T) {
	for _, country := range []string{"CZ", "US"} {
		t.Run(country, func(t *testing.T) {
			client, account := ownerClient(t)
			companyIn(t, client, account, country)
			const path = "/settings/reports"
			client.Get(path).AssertOK().AssertPropMissing("settings.business_start_year")
			assertFlashedError(submit(t, client.From(path), http.MethodPatch, path, map[string]any{"business_start_year": 2026}), "COUNTRY_UNSUPPORTED")
			client.AssertDatabaseHas("report_settings", db.Values{"account_id": account.ID, "business_start_year": nil})
		})
	}
}

func TestAPIUsesIssuerCapabilitiesEvenWithACzechCounterparty(t *testing.T) {
	for _, country := range []string{"DE", "US"} {
		t.Run(country, func(t *testing.T) {
			s := newInvoicesAPI(t)
			companyIn(t, s.guest, s.account, country)
			invoice := s.create(t, map[string]any{"lines": []any{line("Service", "1", "100", "0")}})
			assertAPIError(s.api.PatchJSON(s.on(invoice.ID, ""), map[string]any{"fiscalization": true, "note": "Changed"}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
			assertAPIError(s.api.PatchJSON(s.on(invoice.ID, ""), map[string]any{"vat_turnover_class": "domestic_included", "note": "Changed"}), http.StatusUnprocessableEntity, "COUNTRY_UNSUPPORTED")
			s.guest.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "fiscalization": false, "vat_turnover_class": nil})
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

func TestPaymentReferencesFollowTheIssuersCountry(t *testing.T) {
	const creditorReference = "RF18539007547034"
	tooLong := strings.Repeat("A", 36)
	for country, currency := range map[string]string{"DE": "EUR", "US": "USD"} {
		t.Run(country, func(t *testing.T) {
			s := newInvoicesAPI(t)
			companyIn(t, s.guest, s.account, country)
			lines := []any{line("Service", "1", "100", "0")}
			invoice := s.create(t, map[string]any{"currency": currency, "lines": lines, "payment_reference": creditorReference})
			s.guest.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "payment_reference": creditorReference})
			s.api.PatchJSON(s.on(invoice.ID, ""), map[string]any{"payment_reference": tooLong}).AssertUnprocessable().
				AssertJSONPath("errors.payment_reference", []any{"The payment reference field must not be greater than 35 characters."})
			s.guest.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "payment_reference": creditorReference})
			expense := apiRecord(t, s.api, s.account, expenseForm(s.buyer.ID, map[string]any{"currency": currency, "payment_reference": creditorReference}))
			s.guest.AssertDatabaseHas("expenses", db.Values{"id": expense.ID, "payment_reference": creditorReference})
			s.api.PostJSON(s.path("/contacts"), map[string]any{"name": "Payer", "country": country, "payment_reference": "INV-2024-07"}).AssertCreated()
			s.guest.AssertDatabaseHas("contacts", db.Values{"account_id": s.account.ID, "name": "Payer", "payment_reference": "INV-2024-07"})
		})
	}
	t.Run("CZ", func(t *testing.T) {
		s := newInvoicesAPI(t)
		form := invoiceForm(s.buyer.ID, map[string]any{"payment_reference": creditorReference})
		s.api.PostJSON(s.path("/invoices"), form).AssertUnprocessable().
			AssertJSONPath("errors.payment_reference", []any{"The payment reference field must not be greater than 10 characters.", "The payment reference field format is invalid."})
		s.api.PostJSON(s.path("/invoices"), invoiceForm(s.buyer.ID, map[string]any{"payment_reference": "RF18"})).AssertUnprocessable().
			AssertJSONPath("errors.payment_reference", []any{"The payment reference field format is invalid."})
		s.api.PostJSON(s.path("/expenses"), expenseForm(s.buyer.ID, map[string]any{"payment_reference": "12345678901"})).AssertUnprocessable().
			AssertJSONPath("errors.payment_reference", []any{"The payment reference field must not be greater than 10 characters."})
		s.api.PostJSON(s.path("/contacts"), map[string]any{"name": "Payer", "country": "CZ", "payment_reference": "2024/07"}).AssertUnprocessable().
			AssertJSONPath("errors.payment_reference", []any{"The payment reference field format is invalid."})
		s.api.PatchJSON(s.path("/contacts/"+itoa(s.buyer.ID)), map[string]any{"payment_reference": "2024/07"}).AssertUnprocessable().
			AssertJSONPath("errors.payment_reference", []any{"The payment reference field format is invalid."})
		s.guest.AssertDatabaseMissing("invoices", db.Values{"account_id": s.account.ID})
		s.guest.AssertDatabaseMissing("expenses", db.Values{"account_id": s.account.ID})
		s.guest.AssertDatabaseMissing("contacts", db.Values{"account_id": s.account.ID, "payment_reference": "2024/07"})
		invoice := s.create(t, map[string]any{"payment_reference": "1234567890"})
		s.guest.AssertDatabaseHas("invoices", db.Values{"id": invoice.ID, "payment_reference": "1234567890"})
	})
}

func TestTheMigrationLeavesCzechPaymentReferencesAsDigitsOnly(t *testing.T) {
	client, czech := ownerClient(t)
	companyIn(t, client, czech, "CZ")
	_, german := strangerWithAccount(client)
	companyIn(t, client, german, "DE")
	want := map[string]*string{"2024/07": new("202407"), "0202407": new("0202407"), "12345678901": nil, "ABC": nil, "": new("")}
	ids := map[models.Account]map[string]int64{czech: {}, german: {}}
	for account := range ids {
		for reference := range want {
			c := client.Create(factories.Contact.For(&account), func(c *models.Contact) { c.PaymentReference = new(reference) })
			ids[account][reference] = c.ID
		}
	}
	i := slices.IndexFunc(migrations.All, func(m db.Migration) bool {
		return m.Name == "2026_12_20_000001_keep_czech_payment_references_digits"
	})
	if err := migrations.All[i].Run(client.Context()); err != nil {
		t.Fatal(err)
	}
	for reference, stored := range want {
		client.AssertDatabaseHas("contacts", db.Values{"id": ids[czech][reference], "payment_reference": stored})
		client.AssertDatabaseHas("contacts", db.Values{"id": ids[german][reference], "payment_reference": reference})
	}
}
