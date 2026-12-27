package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func companyForm(overrides map[string]any) map[string]any {
	form := map[string]any{"name": "Nová firma s.r.o.", "country": "CZ", "vat_mode": "vat_payer", "identities": ico("123 45 679"), "vat_no": "CZ12345679"}
	if country, ok := overrides["country"]; ok && country != "CZ" {
		form["identities"] = []any{}
	}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func saveCompany(t *testing.T, client *laraveltest.Client, overrides map[string]any) {
	t.Helper()
	client.PasswordConfirmed()
	submit(t, client, http.MethodPut, "/settings/company", companyForm(overrides)).AssertRedirect("/settings/company").AssertValid()
}

func TestANewCompanyStartsCzechAndNotAVatPayer(t *testing.T) {
	client, account := ownerClient(t)

	client.Get("/settings/company").AssertOK().AssertInertia("Settings/Company").
		AssertProp("company.name", account.Name).AssertProp("company.country", "CZ").
		AssertProp("company.vat_mode", "non_vat_payer").AssertProp("company.vat_payer", false).
		AssertProp("company.local_currency", "CZK").AssertPropMissing("countries")
}

func companyIn(t *testing.T, client *laraveltest.Client, account models.Account, country string) {
	t.Helper()
	ids := models.Identities{}
	if country == "DE" {
		ids = models.Identities{{Type: "de-tax-number", Code: "21/815/08150"}}
	}
	if _, err := db.Table("companies").WhereEq("account_id", account.ID).Update(client.Context(), db.Values{
		"country": country, "time_zone": models.CompanyDefaults[country].TimeZone, "vat_mode": models.VatModeNonPayer, "vat_no": nil, "identities": db.NewJSON(ids),
	}); err != nil {
		t.Fatal(err)
	}
}

func TestBillingDetailsNeedAConfirmedPassword(t *testing.T) {
	client, account := ownerClient(t)

	submit(t, client.From("/settings/company"), http.MethodPut, "/settings/company", companyForm(nil)).
		AssertRedirect("/settings/user/confirm-password").AssertInertia("Auth/ConfirmPassword")
	client.AssertDatabaseHas("companies", db.Values{"account_id": account.ID, "vat_mode": models.VatModeNonPayer})
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password(factoryPassword)).AssertRedirect("/settings/company")
	submit(t, client, http.MethodPut, "/settings/company", companyForm(nil)).AssertRedirect("/settings/company")
}

func TestALoginDoesNotConfirmThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Moje firma")

	logIn(t, client, user.Email)
	client.Get("/settings/company").AssertOK().AssertProp("editing", false)
	client.Get("/settings/company/edit").AssertRedirect("/settings/user/confirm-password")
	client.PutJSON("/settings/company", companyForm(nil)).AssertStatus(http.StatusLocked).AssertJSONPath("message", "Password confirmation required.")
	client.AssertDatabaseHas("companies", db.Values{"account_id": account.ID, "vat_mode": models.VatModeNonPayer})
	client.PasswordConfirmed()
	client.Get("/settings/company/edit").AssertOK().AssertProp("editing", true)
	submit(t, client, http.MethodPut, "/settings/company", companyForm(nil)).AssertRedirect("/settings/company")
}

func TestASignUpDoesNotConfirmThePassword(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_SIGNUP": "true"}))
	submit(t, client, http.MethodPost, "/register", signUpForm("jana@example.cz")).
		AssertAuthenticated()

	client.DeleteJSON("/settings/current-account").AssertStatus(http.StatusLocked)
}

func TestBillingDetailsRenameTheAccountAndAreCleanedUp(t *testing.T) {
	client, account := ownerClient(t)
	client.PasswordConfirmed()

	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"name": "  Nová firma s.r.o. ", "street": "  "})).
		AssertRedirect("/settings/company").AssertFlash("toast.code", "COMPANY_SAVED").
		AssertProp("company.name", "Nová firma s.r.o.").AssertProp("company.identities.0.code", "12345679").
		AssertProp("company.street", nil).AssertProp("company.vat_payer", true).
		AssertProp("account.name", "Nová firma s.r.o.")

	client.AssertDatabaseHas("accounts", db.Values{"id": account.ID, "name": "Nová firma s.r.o."})
	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"vat_mode": "non_vat_payer"})).
		AssertProp("company.vat_no", nil)
}

func TestTheCompanyCountryIsFixedAtCreation(t *testing.T) {
	client, account := ownerClient(t)
	client.PasswordConfirmed()

	for _, tc := range []struct {
		change, errors map[string]any
	}{
		{map[string]any{"country": "XX"}, map[string]any{"country": "The selected country is invalid."}},
		{map[string]any{"vat_mode": "everything"}, map[string]any{"vat_mode": "The selected vat mode is invalid."}},
		{map[string]any{"country": "de", "vat_no": "DE123456788"}, map[string]any{"country": "Create a separate company to use another country."}},
	} {
		submit(t, client.From("/settings/company"), http.MethodPut, "/settings/company", companyForm(tc.change)).AssertRedirectBack().AssertProp("errors", tc.errors)
		client.AssertDatabaseHas("companies", db.Values{"account_id": account.ID, "country": "CZ", "vat_mode": models.VatModeNonPayer})
	}
	client.Get("/settings/company").AssertProp("company.name", account.Name).AssertProp("company.local_currency", "CZK").
		AssertProp("account.country", "CZ")
	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"country": "cz"})).
		AssertProp("company.country", "CZ").AssertProp("company.vat_mode", "vat_payer")
}

func TestTheCompanysVatNumberIsChecked(t *testing.T) {
	client, _ := ownerClient(t)
	client.PasswordConfirmed()

	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"vat_no": "CZ12345678"})).AssertInvalid("vat_no")
	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"vat_no": "12345679"})).AssertProp("company.vat_no", "12345679")
	submit(t, client, http.MethodPut, "/settings/company", companyForm(map[string]any{"vat_mode": "non_vat_payer", "vat_no": "CZ12345678"})).
		AssertProp("company.vat_mode", "non_vat_payer")
}

func TestDocumentDefaultsComeFromTheCountry(t *testing.T) {
	czech, _ := ownerClient(t)
	czech.Get("/settings/documents").AssertOK().AssertInertia("Settings/Documents").
		AssertProp("settings.currency", "CZK").AssertProp("settings.default_vat_rate", 21).
		AssertProp("settings.due", 14).AssertProp("settings.language", "cs").AssertProp("vatPayer", false)
	becomeVatPayer(t, czech)
	czech.Get("/settings/documents").AssertOK().AssertProp("vatPayer", true)

	german, account := strangerWithAccount(czech.NewBrowser())
	companyIn(t, german, account, "DE")
	german.Get("/settings/documents").AssertOK().
		AssertProp("settings.currency", "EUR").AssertProp("settings.default_vat_rate", 19)

	swiss, account := strangerWithAccount(czech.NewBrowser())
	companyIn(t, swiss, account, "CH")
	swiss.PasswordConfirmed()
	swiss.Get("/settings/documents").AssertOK().AssertProp("settings.currency", "CHF").AssertProp("settings.default_vat_rate", 8.1).
		AssertProp("vatRates", []any{8.1, 3.8, 2.6, 0})
	submit(t, swiss, http.MethodPut, "/settings/documents", documentsForm(map[string]any{"currency": "CHF", "default_vat_rate": 2.6})).
		AssertProp("settings.default_vat_rate", 2.6)
	submit(t, swiss, http.MethodPut, "/settings/documents", documentsForm(map[string]any{"currency": "CHF", "default_vat_rate": 2.5})).
		AssertInvalid("default_vat_rate")
	swiss.Get("/expenses/create").AssertOK().AssertProp("values.lines.0.vat_rate", "2.6")
}

func documentsForm(overrides map[string]any) map[string]any {
	form := map[string]any{"due": 30, "payment_method": "bank", "language": "en", "currency": "eur", "round_total": true, "default_vat_rate": 12, "vat_price_mode": "from_total_with_vat", "footer_note": "Děkujeme"}
	for k, v := range overrides {
		form[k] = v
	}
	return form
}

func TestDocumentDefaultsAreChanged(t *testing.T) {
	client, account := ownerClient(t)

	submit(t, client, http.MethodPut, "/settings/documents", documentsForm(nil)).
		AssertRedirect("/settings/documents").
		AssertProp("settings.currency", "EUR").AssertProp("settings.default_vat_rate", 12).AssertProp("settings.due", 30)

	client.AssertDatabaseHas("document_settings", db.Values{"account_id": account.ID, "language": "en", "round_total": true, "footer_note": "Děkujeme"})
}

func TestDocumentDefaultsAreValidated(t *testing.T) {
	client, _ := ownerClient(t)

	for _, tc := range []struct {
		change, errors map[string]any
	}{
		{map[string]any{"currency": "XYZ"}, map[string]any{"currency": "The currency is not a known currency."}},
		{map[string]any{"payment_method": "barter"}, map[string]any{"payment_method": "The selected payment method is invalid."}},
		{map[string]any{"due": 400}, map[string]any{"due": "The due field must not be greater than 365."}},
		{map[string]any{"default_vat_rate": 15}, map[string]any{"default_vat_rate": "The country has no such VAT rate."}},
	} {
		submit(t, client.From("/settings/documents"), http.MethodPut, "/settings/documents", documentsForm(tc.change)).AssertRedirectBack().AssertProp("errors", tc.errors)
		client.AssertDatabaseMissing("document_settings", db.Values{"footer_note": "Děkujeme"})
	}
}

func TestReadersSeeSettingsButCannotChangeThem(t *testing.T) {
	client, account := ownerClient(t)
	reader := joined(client, account, models.RoleRead)

	reader.Get("/settings/documents").AssertOK().AssertInertia("Settings/Documents")
	assertErrorPage(submit(t, reader, http.MethodPut, "/settings/documents", documentsForm(nil)), http.StatusForbidden)
	client.AssertDatabaseHas("document_settings", db.Values{"account_id": account.ID, "due": 14, "language": "cs"})
}

func TestSettingsIndex(t *testing.T) {
	tests.New(t).Get("/settings").AssertRedirect("/login")
	client, account := ownerClient(t)
	client.Get("/settings").AssertOK().AssertInertia("User/Show").AssertProp("account.id", account.ID)
	joined(client, account, models.RoleRead).Get("/settings").AssertOK().AssertInertia("User/Show").AssertProp("account.id", account.ID)
}

func TestManualTaxRatesKeepTheirPrecisionInDocumentDefaults(t *testing.T) {
	client, account := ownerClient(t)
	companyIn(t, client, account, "US")
	client.PasswordConfirmed()
	save := func(rate float64) map[string]any {
		return documentsForm(map[string]any{"currency": "USD", "default_vat_rate": rate})
	}
	submit(t, client, http.MethodPut, "/settings/documents", save(8.875)).AssertProp("settings.default_vat_rate", 8.875)
	client.Get("/expenses/create").AssertOK().AssertProp("values.lines.0.vat_rate", "8.875")
	submit(t, client, http.MethodPut, "/settings/documents", save(8.1234567)).AssertInvalid("default_vat_rate")
	client.Get("/settings/documents").AssertProp("settings.default_vat_rate", 8.875)
}
