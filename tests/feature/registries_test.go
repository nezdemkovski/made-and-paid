package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/jobs"
	"app/models"
)

const aresURL = "ares.gov.cz/ekonomicke-subjekty-v-be/rest/ekonomicke-subjekty"

var aresSubject = map[string]any{
	"ico":           "27082440",
	"obchodniJmeno": "Alza.cz a.s.",
	"pravniForma":   "121",
	"dic":           "CZ27082440",
	"sidlo": map[string]any{
		"kodStatu":        "CZ",
		"nazevObce":       "Praha",
		"nazevCastiObce":  "Holešovice",
		"nazevUlice":      "Jankovcova",
		"cisloDomovni":    1522,
		"cisloOrientacni": 53,
		"psc":             17000,
	},
}

func lookUp(client *laraveltest.Client, prop, query string) *webtest.Response {
	return client.Get("/contacts/create?" + query).AssertOK().AssertPropMissing(prop).ReloadOnly(prop)
}

func TestACompanyIsLookedUpInTheRegistryOfTheAccountsCountry(t *testing.T) {
	client, _ := ownerClient(t)
	ares := httpclienttest.New(client).Respond(aresURL+"/27082440", httpclienttest.JSON(aresSubject))

	lookUp(client, "registryCompany", "registration=270%2082%20440").
		AssertProp("registryCompany.name", "Alza.cz a.s.").
		AssertProp("registryCompany.street", "Jankovcova 1522/53").
		AssertProp("registryCompany.city", "Praha - Holešovice").
		AssertProp("registryCompany.zip", "170 00").
		AssertProp("registryCompany.country", "CZ").
		AssertProp("registryCompany.identities", []any{map[string]any{"type": "cz-ico", "code": "27082440"}}).
		AssertProp("registryCompany.vat_no", "CZ27082440").
		AssertProp("registryCompany.vat_payer", true)
	ares.AssertSentCount(1)
}

func TestACompanyWithoutADICIsNoVatPayer(t *testing.T) {
	client, _ := ownerClient(t)
	httpclienttest.New(client).Respond(aresURL+"/*", httpclienttest.JSON(map[string]any{
		"ico": "12345678", "obchodniJmeno": "Jan Novák", "sidlo": map[string]any{"nazevObce": "Kotěhůlky", "cisloDomovni": 7},
	}))

	lookUp(client, "registryCompany", "registration=12345678").
		AssertProp("registryCompany.street", "Kotěhůlky 7").
		AssertProp("registryCompany.city", "Kotěhůlky").
		AssertProp("registryCompany.zip", nil).
		AssertProp("registryCompany.vat_no", nil).
		AssertProp("registryCompany.vat_payer", false)
}

func TestRegistryLookupsFailWithTheirReason(t *testing.T) {
	client, _ := ownerClient(t)
	httpclienttest.New(client).
		Respond(aresURL+"/00000001", httpclienttest.Status(http.StatusNotFound)).
		Respond(aresURL+"/00000002", httpclienttest.Status(http.StatusInternalServerError)).
		Respond(aresURL+"/00000003", httpclienttest.FailedConnection())

	lookUp(client, "registryCompany", "registration=12x").AssertProp("registryCompany.error.code", "INVALID_REGISTRATION_NO")
	lookUp(client, "registryCompany", "registration=000001").AssertProp("registryCompany.error.code", "REGISTRY_NOT_FOUND")
	lookUp(client, "registryCompany", "registration=000002").AssertProp("registryCompany.error.code", "REGISTRY_UNAVAILABLE")
	lookUp(client, "registryCompany", "registration=000003").AssertProp("registryCompany.error.code", "REGISTRY_UNAVAILABLE")
	lookUp(client, "registryCompany", "").AssertProp("registryCompany", nil)
}

func TestTheRegistryIsSearchedByNameOrRegistrationNumber(t *testing.T) {
	client, _ := ownerClient(t)
	ares := httpclienttest.New(client).Respond(aresURL+"/vyhledat", httpclienttest.JSON(map[string]any{
		"ekonomickeSubjekty": []any{aresSubject},
	}))

	lookUp(client, "registrySuggestions", "search=alza").
		AssertProp("registrySuggestions.0.name", "Alza.cz a.s.").
		AssertProp("registrySuggestions.0.registration", "27082440").
		AssertProp("registrySuggestions.0.address", "Jankovcova 1522/53, 170 00 Praha - Holešovice")
	lookUp(client, "registrySuggestions", "search=27082440").AssertProp("registrySuggestions.0.name", "Alza.cz a.s.")

	ares.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Method == http.MethodPost && req.Data()["obchodniJmeno"] == "alza" && req.Data()["pocet"] == float64(10)
	})
	ares.AssertSent(func(req *httpclienttest.Request) bool {
		ico, _ := req.Data()["ico"].([]any)
		return len(ico) == 1 && ico[0] == "27082440"
	})
}

func TestAShortEmptyOrRefusedSearchFindsNothing(t *testing.T) {
	client, _ := ownerClient(t)
	ares := httpclienttest.New(client).Respond(aresURL+"/vyhledat", httpclienttest.Status(http.StatusBadRequest))

	lookUp(client, "registrySuggestions", "search=a").AssertProp("registrySuggestions", []any{})
	lookUp(client, "registrySuggestions", "search=xyz").AssertProp("registrySuggestions", []any{})
	lookUp(client, "registrySuggestions", "").AssertProp("registrySuggestions", []any{})
	ares.AssertSentCount(1)
}

func TestACountryWithoutARegistryIsUnsupported(t *testing.T) {
	client, account := ownerClient(t)
	ares := httpclienttest.New(client)
	companyIn(t, client, account, "DE")

	lookUp(client, "registryCompany", "registration=27082440").AssertProp("registryCompany.error.code", "COUNTRY_UNSUPPORTED")
	ares.AssertNothingSent()
}

func TestVatNumbersAreCheckedInVIES(t *testing.T) {
	client, _ := ownerClient(t)
	vies := httpclienttest.New(client).
		Respond("vies/*", httpclienttest.AnswerFunc(func(req *httpclienttest.Request) httpclienttest.Answer {
			switch req.Data()["vatNumber"] {
			case "27082440":
				return httpclienttest.JSON(map[string]any{"valid": true})
			case "87654326":
				return httpclienttest.JSON(map[string]any{"valid": false})
			case "04656679":
				return httpclienttest.JSON(map[string]any{})
			case "25596641":
				return httpclienttest.JSON(map[string]any{"valid": false, "userError": "MS_UNAVAILABLE"})
			case "24680133":
				return httpclienttest.Status(http.StatusServiceUnavailable)
			}
			return httpclienttest.JSON(map[string]any{"valid": false, "userError": "INVALID"})
		}))

	lookUp(client, "vies", "vat_no=cz%20270-824.40").AssertProp("vies.result", "valid")
	lookUp(client, "vies", "vat_no=CZ87654326").AssertProp("vies.result", "invalid")
	lookUp(client, "vies", "vat_no=CZ04656679").AssertProp("vies.result", "unavailable")
	lookUp(client, "vies", "vat_no=CZ25596641").AssertProp("vies.result", "unavailable")
	lookUp(client, "vies", "vat_no=CZ24680133").AssertProp("vies.result", "unavailable")
	lookUp(client, "vies", "vat_no=GR094014201").AssertProp("vies.result", "invalid")
	lookUp(client, "vies", "vat_no=nonsense!").AssertProp("vies.result", "invalid")
	lookUp(client, "vies", "vat_no=CZ99999999").AssertProp("vies.result", "invalid")

	vies.AssertSent(func(req *httpclienttest.Request) bool {
		return req.Data()["countryCode"] == "EL" && req.Data()["vatNumber"] == "094014201"
	})
	vies.AssertSentCount(6)
}

func TestReadersLookUpCompanies(t *testing.T) {
	client, account := ownerClient(t)
	httpclienttest.New(client).Respond(aresURL+"/*", httpclienttest.JSON(aresSubject))

	reader := joined(client, account, models.RoleRead)
	reader.Get("/contacts/create?registration=27082440").AssertOK().ReloadOnly("registryCompany").
		AssertProp("registryCompany.name", "Alza.cz a.s.")
}

func TestRegistryRefreshHonorsAccountAndContactPreferences(t *testing.T) {
	client, account := ownerClient(t)
	client.TravelTo(day(t, "2026-12-15"))
	fx := httpclienttest.New(client).Respond(aresURL+"/27082440", httpclienttest.JSON(aresSubject)).PreventStrayRequests()
	add := func(name string, setting any) contact {
		return addContact(t, client, map[string]any{"name": name, "identities": ico("27082440"), "update_from_ares": setting, "email": "billing@example.com", "city": "Brno"})
	}
	optedIn := add("Opted in", true)
	inherited := add("Inherited", nil)
	excluded := add("Excluded", false)
	inv := issue(t, client, invoiceForm(optedIn.ID, nil))
	run := func(mode string) {
		submit(t, client, http.MethodPut, "/settings/documents", documentsForm(map[string]any{"registry_updates": mode})).AssertRedirect("/settings/documents").AssertProp("settings.registry_updates", mode)
		client.Command("contacts:refresh-ares").AssertSuccessful()
	}
	run("disabled")
	client.Attempt(jobs.RefreshAresContact{AccountID: account.ID, ContactID: optedIn.ID}).AssertSucceeded()
	fx.AssertSentCount(0)
	run("off")
	fx.AssertSentCount(1)
	client.AssertDatabaseHas("contacts", db.Values{"id": optedIn.ID, "legal_form": "121", "name": "Alza.cz a.s.", "city": "Praha - Holešovice", "vat_no": "CZ27082440", "email": "billing@example.com"})
	client.AssertDatabaseHas("contacts", db.Values{"id": inherited.ID, "city": "Brno"})
	client.AssertDatabaseHas("events", db.Values{"name": models.EventContactUpdated, "contact_id": optedIn.ID})
	invoicePage(client, inv.ID).AssertProp("invoice.client.city", "Brno")
	run("on")
	fx.AssertSentCount(3)
	assertEvents(t, loggedEvents(client, "?category=changes"), "contact_updated", "contact_updated", "invoice_created", "contact_created", "contact_created", "contact_created")
	client.AssertDatabaseHas("contacts", db.Values{"id": inherited.ID, "name": "Alza.cz a.s."})
	client.AssertDatabaseHas("contacts", db.Values{"id": excluded.ID, "city": "Brno"})
}

func TestRegistryRefreshRejectsUnrelatedResults(t *testing.T) {
	client, _ := ownerClient(t)
	_, other := strangerWithAccount(client.NewBrowser())
	fx := httpclienttest.New(client).Respond(aresURL+"/24680133", httpclienttest.JSON(aresSubject)).PreventStrayRequests()
	c := addContact(t, client, map[string]any{"name": "Keep", "identities": ico("24680133"), "city": "Brno"})
	addContact(t, client, map[string]any{"name": "Foreign", "country": "SK", "identities": partyIdentity("sk-ico", "27082440")})
	client.Attempt(jobs.RefreshAresContact{AccountID: other.ID, ContactID: c.ID}).AssertSucceeded()
	client.Command("contacts:refresh-ares").AssertSuccessful()
	fx.AssertSentCount(1)
	client.AssertDatabaseHas("contacts", db.Values{"id": c.ID, "name": "Keep", "city": "Brno"})
	assertEvents(t, loggedEvents(client, "?category=changes"), "contact_created", "contact_created")
}
