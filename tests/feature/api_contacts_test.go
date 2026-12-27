package feature_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/database/factories"
	"app/models"
)

func apiAs(t *testing.T, o apiOwner, user *models.User) *laraveltest.Client {
	t.Helper()
	return o.guest.WithToken(issueAPIToken(t, o.guest.ActingAs(user), "Skript"))
}

func apiContact(o apiOwner, name string, edit ...func(*models.Contact)) models.Contact {
	return o.guest.Create(factories.Contact.For(&o.account), append([]func(*models.Contact){func(c *models.Contact) { c.Name = name }}, edit...)...)
}

func accountPath(account models.Account, path string) string {
	return "/api/accounts/" + itoa(account.ID) + path
}

func TestTheAPIListsContactsWithThePagesFilters(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(time.Date(2026, 11, 1, 10, 0, 0, 0, time.UTC))
	alfa := apiContact(o, "Alfa s.r.o.", func(c *models.Contact) { c.Email = new("fakturace@alfa.cz") })
	apiContact(o, "Beta dodavatel", func(c *models.Contact) { c.Type = models.ContactSupplier })
	apiContact(o, "Archiv", func(c *models.Contact) { c.Archived = true })
	o.guest.TravelTo(time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC))
	gama := apiContact(o, "Gama a.s.", func(c *models.Contact) { c.Type = models.ContactBoth })
	api := apiAs(t, o, &o.user)

	api.Get(accountPath(o.account, "/contacts")).AssertOK().
		AssertJSONPath("total", float64(4)).AssertJSONPath("per_page", float64(40)).
		AssertJSONPath("data.0.name", "Alfa s.r.o.").AssertJSONPath("data.0.email", "fakturace@alfa.cz").
		AssertJSONPath("data.1.name", "Archiv").AssertJSONMissingPath("data.0.account_id")
	api.Get(accountPath(o.account, "/contacts?archived=false")).AssertOK().AssertJSONPath("total", float64(3))
	api.Get(accountPath(o.account, "/contacts?archived=true")).AssertOK().AssertJSONPath("total", float64(1))
	api.Get(accountPath(o.account, "/contacts?q=alfa.cz")).AssertOK().
		AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(alfa.ID))
	api.Get(accountPath(o.account, "/contacts?type=customer")).AssertOK().
		AssertJSONPath("total", float64(3)).AssertJSONPath("data.2.id", float64(gama.ID))
	api.Get(accountPath(o.account, "/contacts?since=2026-11-10T00:00:00Z")).AssertOK().
		AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(gama.ID))

	o.guest.TravelTo(time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC))
	api = apiAs(t, o, &o.user)
	api.PatchJSON(accountPath(o.account, "/contacts/"+itoa(alfa.ID)), map[string]any{"phone": "+420 123 456 789"}).AssertOK()
	api.Get(accountPath(o.account, "/contacts?updated_since=2026-11-21T00:00:00%2B01:00")).AssertOK().
		AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(alfa.ID)).
		AssertJSONPathWhere[string]("first_page_url", func(u string) bool { return u != "" })
	api.Get(accountPath(o.account, "/contacts?type=partner")).AssertOK().AssertJSONPath("total", float64(4))
}

func TestTheAPIShowsCreatesUpdatesAndDeletesAContact(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user)

	created := api.PostJSON(accountPath(o.account, "/contacts"), map[string]any{
		"name": "Nový odběratel", "identities": ico("123 45 678"), "email": "info@novy.cz", "email_copy": "a@novy.cz,b@novy.cz",
		"street": "Dlouhá 1", "city": "Praha", "zip": "11000", "due": 30,
	}).AssertCreated().
		AssertJSONPath("name", "Nový odběratel").AssertJSONPath("type", "customer").AssertJSONPath("country", "CZ").
		AssertJSONPath("identities.0.code", "12345678").AssertJSONPath("email_copy", "a@novy.cz, b@novy.cz").
		AssertJSONPath("due", float64(30)).AssertJSONPath("suggestion_enabled", true)
	id := int64(created.JSON[models.Contact]().ID)
	o.guest.AssertDatabaseHas("events", db.Values{"account_id": o.account.ID, "contact_id": id, "name": string(models.EventContactCreated)})

	path := accountPath(o.account, "/contacts/"+itoa(id))
	api.Get(path).AssertOK().AssertJSONPath("id", float64(id)).AssertJSONPath("city", "Praha").
		AssertJSONMissingPath("invoice_count").AssertJSONMissingPath("expense_count").AssertJSONMissingPath("recurring_count")

	api.PatchJSON(path, map[string]any{"name": "Přejmenovaný", "type": "both", "street": nil, "edit_version": "ignored"}).AssertOK().
		AssertJSONPath("name", "Přejmenovaný").AssertJSONPath("type", "both").AssertJSONPath("street", nil).
		AssertJSONPath("city", "Praha").AssertJSONPath("email", "info@novy.cz").AssertJSONPath("due", float64(30)).
		AssertJSONPath("identities.0.code", "12345678")
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": id, "name": "Přejmenovaný", "city": "Praha", "street": nil, "due": 30})

	api.DeleteJSON(path).AssertNoContent()
	o.guest.AssertDatabaseMissing("contacts", db.Values{"id": id})
	api.Get(path).AssertNotFound().AssertJSONPath("error.code", "CONTACT_NOT_FOUND")
	api.PatchJSON(path, map[string]any{"name": "X"}).AssertNotFound().AssertJSONPath("error.code", "CONTACT_NOT_FOUND")
	api.DeleteJSON(path).AssertNotFound().AssertJSONPath("error.code", "CONTACT_NOT_FOUND")
}

func TestTheAPIValidatesContactsWithThePagesRules(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user).WithHeader("X-Interface-Language", "cs")
	alfa := apiContact(o, "Alfa")

	for _, tc := range []struct {
		field   string
		value   any
		message string
	}{
		{"name", nil, "The name field is required."},
		{"email", "not-an-email", "The email field must be a valid email address."},
		{"due", 400, "The due field must not be greater than 365."},
		{"currency", "XXX", "The currency is not a known currency."},
		{"vat_no", "DE123456789", "The vat no is not a valid VAT number."},
	} {
		form := map[string]any{"name": "Nový", "email": "info@novy.cz", "due": 30, "currency": "EUR"}
		form[tc.field] = tc.value
		if tc.value == nil {
			delete(form, tc.field)
		}
		api.PostJSON(accountPath(o.account, "/contacts"), form).
			AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "VALIDATION_FAILED").
			AssertJSONPath("errors", map[string]any{tc.field: []any{tc.message}})
	}
	api.PostJSON(accountPath(o.account, "/contacts"), map[string]any{"name": "Kopie", "email_copy": "a@x.cz,b@x.cz,c@x.cz,d@x.cz"}).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "EMAIL_COPY_TOO_MANY").
		AssertJSONPathWhere[[]any]("errors.email_copy", func(m []any) bool { return len(m) == 1 })
	o.guest.AssertDatabaseCount("contacts", 1)

	api.PatchJSON(accountPath(o.account, "/contacts/"+itoa(alfa.ID)), map[string]any{"name": ""}).
		AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertJSONPathWhere[[]any]("errors.name", func(m []any) bool { return len(m) == 1 })
	for _, tc := range []struct {
		field   string
		value   any
		message string
	}{
		{"due", "třicet", "The due field must be an integer."},
		{"archived", nil, "The archived field is required."},
	} {
		form := map[string]any{"name": "Beta", "due": 14, "archived": false}
		form[tc.field] = tc.value
		api.PatchJSON(accountPath(o.account, "/contacts/"+itoa(alfa.ID)), form).
			AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("error.code", "VALIDATION_FAILED").
			AssertJSONPath("errors", map[string]any{tc.field: []any{tc.message}})
	}
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": alfa.ID, "name": "Alfa"})
}

func TestContactChangesValidateBankCodesAndUseTheEffectiveVatCountry(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user)
	c := apiContact(o, "Alfa", func(c *models.Contact) {
		c.Country = "GR"
		c.SuggestionEnabled = false
		c.Identities = db.NewJSON(models.Identities{{Type: "registration", Code: "A 123"}})
	})
	path := accountPath(o.account, "/contacts/"+itoa(c.ID))
	for key, bad := range map[string]string{"iban": "CZ6508000000192000145398", "swift_bic": "FIO", "vat_no": "24680133"} {
		api.PatchJSON(path, map[string]any{key: bad, "name": "Changed"}).AssertUnprocessable().
			AssertJSONPath("error.code", "VALIDATION_FAILED").
			AssertJSONPathWhere[[]any]("errors."+key, func(m []any) bool { return len(m) == 1 })
	}
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": c.ID, "name": "Alfa", "iban": nil, "swift_bic": nil, "vat_no": nil})
	api.PatchJSON(path, map[string]any{"vat_no": "094014201", "iban": "cz6508000000192000145399", "swift_bic": "fio bczpp"}).
		AssertUnprocessable().AssertJSONPathWhere[[]any]("errors.swift_bic", func(m []any) bool { return len(m) == 1 })
	api.PatchJSON(path, map[string]any{"vat_no": "094014201", "iban": "cz6508000000192000145399", "swift_bic": "fiobczpp"}).
		AssertOK().AssertJSONPath("vat_no", "094014201").AssertJSONPath("iban", "CZ6508000000192000145399").
		AssertJSONPath("swift_bic", "FIOBCZPP").AssertJSONPath("identities.0.code", "A 123").AssertJSONPath("suggestion_enabled", false)
	api.PatchJSON(path, map[string]any{"country": "DE"}).AssertUnprocessable().
		AssertJSONPathWhere[[]any]("errors.vat_no", func(m []any) bool { return len(m) == 1 })
	api.PatchJSON(path, map[string]any{"country": "cz", "vat_no": "24680133", "identities": ico("246 80 133")}).
		AssertOK().AssertJSONPath("country", "CZ").AssertJSONPath("vat_no", "24680133").AssertJSONPath("identities.0.code", "24680133")
	api.PatchJSON(path, map[string]any{"country": "GR", "vat_no": nil, "iban": "", "swift_bic": nil, "identities": partyIdentity("registration", "A 123")}).
		AssertOK().AssertJSONPath("identities.0.type", "registration").AssertJSONPath("vat_no", nil).AssertJSONPath("iban", nil).AssertJSONPath("swift_bic", nil)
}

func TestMovingAContactToAnotherCountryKeepsItsRegistrationNumber(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user)
	c := apiContact(o, "Alfa", func(c *models.Contact) {
		c.Identities = db.NewJSON(models.Identities{{Type: "cz-ico", Code: "24680133"}})
	})
	path := accountPath(o.account, "/contacts/"+itoa(c.ID))

	api.PatchJSON(path, map[string]any{"country": "SK"}).AssertOK().AssertJSONPath("country", "SK").
		AssertJSONPath("identities", []any{map[string]any{"type": "sk-ico", "code": "24680133"}})
	slovak := []map[string]any{{"type": "sk-ico", "code": "24680133"}, {"type": "sk-dic", "code": "2020123456"}}
	api.PatchJSON(path, map[string]any{"identities": slovak}).AssertOK()
	api.PatchJSON(path, map[string]any{"country": "CZ"}).AssertUnprocessable().
		AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertInvalidMessage("identities.1.type", "Choose an identifier used in this country.").
		AssertJSONPathWhere[map[string]any]("errors", func(m map[string]any) bool { return !hasError("identities.0.type")(m) })
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": c.ID, "country": "SK"})
	api.Get(path).AssertOK().AssertJSONPath("identities", []any{map[string]any{"type": "sk-ico", "code": "24680133"}, map[string]any{"type": "sk-dic", "code": "2020123456"}})
	api.PatchJSON(path, map[string]any{"country": "CZ", "identities": ico("24680133")}).AssertOK().
		AssertJSONPath("country", "CZ").AssertJSONPath("identities", []any{map[string]any{"type": "cz-ico", "code": "24680133"}})
}

func TestTheAPIRefusesToDeleteAContactWithDocuments(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user)
	buyer := apiContact(o, "Odběratel")
	o.guest.Create(factories.Invoice.For(&o.account), func(i *models.Invoice) { i.ContactID = &buyer.ID })

	api.DeleteJSON(accountPath(o.account, "/contacts/"+itoa(buyer.ID))).
		AssertStatus(http.StatusConflict).AssertJSONPath("error.code", "CONTACT_IN_USE")
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": buyer.ID, "name": "Odběratel"})
}

func TestTheAPIKeepsContactsWithinTheirAccount(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user)
	apiContact(o, "Vlastní")
	_, foreign := strangerWithAccount(o.guest)
	theirs := o.guest.Create(factories.Contact.For(&foreign), func(c *models.Contact) { c.Name = "Cizí kontakt" })
	path := accountPath(o.account, "/contacts/"+itoa(theirs.ID))

	api.Get(accountPath(o.account, "/contacts")).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.name", "Vlastní")
	api.Get(path).AssertNotFound().AssertJSONPath("error.code", "CONTACT_NOT_FOUND")
	api.PatchJSON(path, map[string]any{"name": "Ukradený"}).AssertNotFound().AssertJSONPath("error.code", "CONTACT_NOT_FOUND")
	api.DeleteJSON(path).AssertNotFound().AssertJSONPath("error.code", "CONTACT_NOT_FOUND")
	api.Get(accountPath(foreign, "/contacts")).AssertNotFound().AssertJSONPath("error.code", "ACCOUNT_NOT_FOUND")
	api.PostJSON(accountPath(foreign, "/contacts"), map[string]any{"name": "Podstrčený"}).AssertNotFound()

	o.guest.AssertDatabaseHas("contacts", db.Values{"id": theirs.ID, "account_id": foreign.ID, "name": "Cizí kontakt"})
	o.guest.AssertDatabaseMissing("contacts", db.Values{"name": "Podstrčený"})
	o.guest.AssertDatabaseCount("contacts", 2)
}

func TestAReadOnlyMemberReadsContactsButCannotChangeThemThroughTheAPI(t *testing.T) {
	o := newAPIOwner(t)
	alfa := apiContact(o, "Alfa")
	reader := o.guest.Create(factories.User)
	o.guest.Create(factories.Invitation.For(&o.account).State(factories.Member(reader, models.RoleRead)))
	api := apiAs(t, o, &reader)
	path := accountPath(o.account, "/contacts/"+itoa(alfa.ID))

	api.Get(accountPath(o.account, "/contacts")).AssertOK().AssertJSONPath("total", float64(1))
	api.Get(path).AssertOK()
	api.PostJSON(accountPath(o.account, "/contacts"), map[string]any{"name": "Nový"}).AssertForbidden().AssertJSONPath("error.code", "FORBIDDEN")
	api.PatchJSON(path, map[string]any{"name": "Změněný"}).AssertForbidden().AssertJSONPath("error.code", "FORBIDDEN")
	api.DeleteJSON(path).AssertForbidden().AssertJSONPath("error.code", "FORBIDDEN")
	o.guest.AssertDatabaseHas("contacts", db.Values{"id": alfa.ID, "name": "Alfa"})
	o.guest.AssertDatabaseCount("contacts", 1)
}

func TestTheAPIListsBankAccountsAndCashRegisters(t *testing.T) {
	o := newAPIOwner(t)
	ctx := o.guest.Context()
	main := models.BankAccount{
		AccountID: o.account.ID, Name: "Hlavní účet", Number: new("123456789/0100"), Currency: "CZK", IsDefault: true,
		Kind: models.BankAccountKindBank, BalanceVisibility: models.BalanceDoNotRecord, Pairing: true, Active: true,
		InitialBalance: numeric.MustParse("1000.50"),
	}
	euro := models.BankAccount{
		AccountID: o.account.ID, Name: "Eurový účet", IBAN: new("CZ6508000000192000145399"), Currency: "EUR",
		Kind: models.BankAccountKindBank, BalanceVisibility: models.BalanceDoNotRecord, Active: true,
	}
	for _, a := range []*models.BankAccount{&main, &euro} {
		if err := model.Create(ctx, a); err != nil {
			t.Fatal(err)
		}
	}
	api := apiAs(t, o, &o.user)

	api.Get(accountPath(o.account, "/bank-accounts")).AssertOK().AssertJSONCount("", 2).
		AssertJSONPath("0.name", "Hlavní účet").AssertJSONPath("0.number", "123456789/0100").AssertJSONPath("0.is_default", true).
		AssertJSONPath("1.name", "Eurový účet").AssertJSONPath("1.currency", "EUR").AssertJSONPath("1.iban", "CZ6508000000192000145399").
		AssertJSONMissingPath("0.account_id")

	api.Get(accountPath(o.account, "/bank/accounts")).AssertOK().AssertJSONCount("", 3).
		AssertJSONFragment(map[string]any{"name": "Pokladna", "kind": "cash", "balance": "0.00"}).
		AssertJSONFragment(map[string]any{"name": "Hlavní účet", "kind": "bank", "balance": "1000.50"})
	api.Get(accountPath(o.account, "/bank/accounts/"+itoa(main.ID))).AssertOK().
		AssertJSONPath("name", "Hlavní účet").AssertJSONPath("balance", "1000.50").AssertJSONPath("movement_count", float64(0))
	api.Get(accountPath(o.account, "/bank/accounts/0")).AssertNotFound().AssertJSONPath("error.code", "BANK_ACCOUNT_NOT_FOUND")
}

func TestTheAPIKeepsBankAccountsWithinTheirAccount(t *testing.T) {
	o := newAPIOwner(t)
	_, foreign := strangerWithAccount(o.guest)
	theirs := models.BankAccount{
		AccountID: foreign.ID, Name: "Cizí účet", Currency: "CZK", IsDefault: true,
		Kind: models.BankAccountKindBank, BalanceVisibility: models.BalanceDoNotRecord, Active: true,
	}
	if err := model.Create(o.guest.Context(), &theirs); err != nil {
		t.Fatal(err)
	}
	api := apiAs(t, o, &o.user)

	api.Get(accountPath(o.account, "/bank-accounts")).AssertOK().AssertJSONCount("", 0)
	api.Get(accountPath(o.account, "/bank/accounts")).AssertOK().AssertJSONCount("", 1).AssertJSONPath("0.name", "Pokladna")
	api.Get(accountPath(o.account, "/bank/accounts/"+itoa(theirs.ID))).AssertNotFound().AssertJSONPath("error.code", "BANK_ACCOUNT_NOT_FOUND")
	api.Get(accountPath(foreign, "/bank-accounts")).AssertNotFound().AssertJSONPath("error.code", "ACCOUNT_NOT_FOUND")
	o.guest.AssertDatabaseHas("bank_accounts", db.Values{"id": theirs.ID, "account_id": foreign.ID, "name": "Cizí účet"})
	o.guest.AssertDatabaseCount("bank_accounts", 3)
}

func TestAMemberWithoutExpensesCannotReadTheBankButReadsTheSettingsListsThroughTheAPI(t *testing.T) {
	o := newAPIOwner(t)
	member := o.guest.Create(factories.User)
	o.guest.Create(factories.Invitation.For(&o.account).State(factories.Member(member, models.RoleWrite), onlySections(models.SectionInvoices)))
	api := apiAs(t, o, &member)

	api.Get(accountPath(o.account, "/bank/accounts")).AssertForbidden().AssertJSONPath("error.code", "FORBIDDEN")
	api.Get(accountPath(o.account, "/bank-accounts")).AssertOK()
	api.Get(accountPath(o.account, "/number-series")).AssertOK()
	api.Get(accountPath(o.account, "/contacts")).AssertOK()
}

func TestTheAPIListsNumberSeriesWithTheirNextNumber(t *testing.T) {
	o := newAPIOwner(t)
	o.guest.TravelTo(time.Date(2026, 11, 20, 10, 0, 0, 0, time.UTC))
	api := apiAs(t, o, &o.user)

	api.Get(accountPath(o.account, "/number-series")).AssertOK().AssertJSONCount("", len(models.NumberSeriesTypes))
	api.Get(accountPath(o.account, "/number-series?type=invoice")).AssertOK().AssertJSONCount("", 1).
		AssertJSONPath("0.type", "invoice").AssertJSONPath("0.format", "#yyyy#-#dddd#").
		AssertJSONPath("0.is_default", true).AssertJSONPath("0.next", "2026-0001")
	api.Get(accountPath(o.account, "/number-series?type=receipt")).AssertOK().AssertJSONCount("", len(models.NumberSeriesTypes))

	_, foreign := strangerWithAccount(o.guest)
	api.Get(accountPath(foreign, "/number-series")).AssertNotFound()
	o.guest.AssertDatabaseMissing("number_series", db.Values{"account_id": foreign.ID})
}

func TestTheAPIContactSearchIncludesCopiesAndPrivateNotes(t *testing.T) {
	o := newAPIOwner(t)
	target := apiContact(o, "AlphaSearch", func(c *models.Contact) {
		c.EmailCopy = new("copy-search@example.org")
		c.PrivateNote = new("Note_Search%")
	})
	apiContact(o, "Other", func(c *models.Contact) { c.PrivateNote = new("NoteXSearch-no") })
	api := apiAs(t, o, &o.user)
	for _, term := range []string{"alphasearch", "copy-search", "note_search%25"} {
		api.Get(accountPath(o.account, "/contacts?q="+term)).AssertOK().AssertJSONPath("total", float64(1)).AssertJSONPath("data.0.id", float64(target.ID))
	}
}

func TestNewAPIContactsUseTheCompanyCountryUnlessSpecified(t *testing.T) {
	o := newAPIOwner(t)
	companyIn(t, o.guest, o.account, "DE")
	api := apiAs(t, o, &o.user)
	path := accountPath(o.account, "/contacts")
	api.PostJSON(path, map[string]any{"name": "Local"}).AssertCreated().AssertJSONPath("country", "DE")
	api.PostJSON(path, map[string]any{"name": "Foreign", "country": "CZ"}).AssertCreated().AssertJSONPath("country", "CZ")
}

func TestContactIdentitiesAreTypedByTheContactsCountry(t *testing.T) {
	o := newAPIOwner(t)
	api := apiAs(t, o, &o.user)
	path := accountPath(o.account, "/contacts")
	slovak := []map[string]any{{"type": "sk-ico", "code": " 123 456 78 "}, {"type": "sk-dic", "code": " 0012345678 "}}
	contact := api.PostJSON(path, map[string]any{"name": "Studio", "country": "SK", "identities": slovak}).AssertCreated().
		AssertJSONPath("identities", []any{map[string]any{"type": "sk-ico", "code": "12345678"}, map[string]any{"type": "sk-dic", "code": "0012345678"}}).
		AssertJSONPath("vat_no", nil).JSON[models.Contact]()
	path += "/" + itoa(contact.ID)
	api.PatchJSON(path, map[string]any{"name": "Design"}).AssertOK().AssertJSONPath("identities.1.code", "0012345678")
	api.PatchJSON(path, map[string]any{"identities": partyIdentity("sk-ico", "12345678")}).AssertOK().
		AssertJSONPath("identities", []any{map[string]any{"type": "sk-ico", "code": "12345678"}})

	api.PostJSON(accountPath(o.account, "/contacts"), map[string]any{"name": "Wrong", "country": "SK", "identities": []map[string]any{{"type": "sk-dic", "code": "1"}, {"type": "cz-ico", "code": "12345678"}}}).
		AssertUnprocessable().AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertInvalidMessage("identities.1.type", "Choose an identifier used in this country.").
		AssertJSONPathWhere[map[string]any]("errors", func(m map[string]any) bool { return !hasError("identities.0.type")(m) })
	api.PostJSON(accountPath(o.account, "/contacts"), map[string]any{"name": "Twice", "country": "SK", "identities": []map[string]any{{"type": "sk-dic", "code": "1"}, {"type": "sk-dic", "code": "2"}}}).
		AssertUnprocessable().AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertInvalidMessage("identities.1.type", "Enter each identifier only once.")
	api.PostJSON(accountPath(o.account, "/contacts"), map[string]any{"name": "Long", "country": "SK", "identities": partyIdentity("sk-dic", strings.Repeat("1", 256))}).
		AssertUnprocessable().AssertJSONPath("error.code", "VALIDATION_FAILED").
		AssertInvalidMessage("identities.0.code", "The identifier may not be longer than 255 characters.")
	o.guest.AssertDatabaseCount("contacts", 1)
}

func hasError(field string) func(map[string]any) bool {
	return func(errors map[string]any) bool {
		messages, ok := errors[field].([]any)
		return ok && len(messages) == 1
	}
}
