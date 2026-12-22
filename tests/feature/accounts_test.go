package feature_test

import (
	"net/http"
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/actions"
	"app/database/factories"
	"app/models"
	"app/tests"
)

func memberOf(client *laraveltest.Client, user models.User, role models.Role, name string) models.Account {
	account := client.Create(factories.Account, func(a *models.Account) { a.Name = name })
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, role)))
	return account
}

type accountSummary struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Current bool   `json:"current"`
	Default bool   `json:"default"`
}

func accountsOf(client *laraveltest.Client) []accountSummary {
	return client.Get("/settings/accounts").AssertOK().AssertInertia("Accounts/Index").Prop[[]accountSummary]("accounts")
}

func current(t *testing.T, client *laraveltest.Client) accountSummary {
	t.Helper()
	for _, a := range accountsOf(client) {
		if a.Current {
			return a
		}
	}
	t.Fatal("no current account")
	return accountSummary{}
}

func TestTheAccountsOfTheUserAreListed(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	memberOf(client, user, models.RoleAccountant, "Klient účetní")
	memberOf(client, client.Create(factories.User), models.RoleOwner, "Cizí firma")

	list := accountsOf(client.ActingAs(&user))

	if len(list) != 2 || list[0].Name != "Moje firma" || !list[0].Current || list[1].Name != "Klient účetní" {
		t.Fatalf("accounts %+v", list)
	}
}

func TestEveryPageSharesTheCurrentAccountAndTheOnesToSwitchTo(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleWrite, "Moje firma")
	memberOf(client, user, models.RoleOwner, "Druhá firma")

	client.ActingAs(&user).Get("/settings/user").AssertOK().
		AssertProp("auth.user", map[string]any{"id": user.ID, "name": user.Name, "email": user.Email}).
		AssertProp("account.name", "Moje firma").AssertProp("account.role", "write").
		AssertProp("account.sections", []string{"invoices", "expenses", "reports", "contacts", "settings"}).
		AssertProp("account.local_currency", "CZK").AssertProp("account.country", "CZ").
		AssertProp("accounts.1.name", "Druhá firma")
}

func TestSwitchingTheAccountRemembersIt(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	other := memberOf(client, user, models.RoleWrite, "Druhá firma")
	stranger := memberOf(client, client.Create(factories.User), models.RoleOwner, "Cizí firma")
	logIn(t, client, user.Email)

	assertErrorPage(submit(t, client, http.MethodPut, "/settings/current-account", map[string]any{"account_id": stranger.ID}), http.StatusNotFound)
	submit(t, client.From("/settings/accounts"), http.MethodPut, "/settings/current-account", map[string]any{"account_id": other.ID}).
		AssertRedirect("/settings/accounts").AssertProp("account.id", other.ID)

	if c := current(t, client); c.ID != other.ID {
		t.Fatalf("current %+v", c)
	}
}

func TestAnOldTabCannotRefreshOrCloseTheNewlySelectedAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	first := memberOf(client, user, models.RoleOwner, "First company")
	second := memberOf(client, user, models.RoleOwner, "Second company")
	client = client.ActingAs(&user)
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/current-account", map[string]any{"account_id": second.ID}).AssertRedirect("/dashboard")

	stale := asInertia(client).WithHeader("X-Account-ID", itoa(first.ID))
	stale.WithHeader("X-Inertia-Partial-Component", "Accounts/Index").WithHeader("X-Inertia-Partial-Data", "accounts").
		Get("/settings/accounts").AssertStatus(http.StatusConflict).AssertJSONPath("code", "ACCOUNT_CHANGED")
	stale.Delete("/settings/current-account").AssertStatus(http.StatusConflict).AssertJSONPath("code", "ACCOUNT_CHANGED")
	client.AssertDatabaseHas("accounts", db.Values{"id": first.ID})
	client.AssertDatabaseHas("accounts", db.Values{"id": second.ID})
	stale.Get("/settings/accounts").AssertOK().AssertProp("account.id", second.ID)
}

func TestTheDefaultAccountIsTheStartingOne(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	other := memberOf(client, user, models.RoleWrite, "Druhá firma")
	logIn(t, client, user.Email)

	submit(t, client, http.MethodPut, "/settings/current-account", map[string]any{"account_id": other.ID, "default": true}).AssertRedirect("/dashboard")

	client.AssertDatabaseHas("memberships", db.Values{"account_id": other.ID, "user_id": user.ID, "is_default": true})
	fresh := client.NewBrowser()
	logIn(t, fresh, user.Email)
	if c := current(t, fresh); c.ID != other.ID || !c.Default {
		t.Fatalf("current %+v", c)
	}
}

func TestAUserCreatesAnotherAccountTheyOwn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleWrite, "Cizí firma")

	submit(t, client.ActingAs(&user), http.MethodPost, "/settings/accounts", map[string]any{"country": "CZ", "name": "Nová firma"}).
		AssertRedirect("/dashboard").AssertFlash("toast.code", "ACCOUNT_CREATED").AssertProp("accounts.1.name", "Nová firma").
		AssertProp("account.name", "Nová firma").AssertProp("account.role", "owner")

	client.AssertDatabaseHas("accounts", db.Values{"name": "Nová firma"})
	submit(t, client.ActingAs(&user), http.MethodPost, "/settings/accounts", map[string]any{"country": "CZ", "name": ""}).AssertInvalid("name")
	submit(t, client.ActingAs(&user), http.MethodPost, "/settings/accounts", map[string]any{"name": "X", "country": "XX", "vat_mode": "nope"}).AssertInvalid("country", "vat_mode")
	submit(t, client.ActingAs(&user), http.MethodPost, "/settings/accounts", map[string]any{"country": "CZ", "name": "X", "vat_mode": "vat_payer", "vat_no": "CZ12345678"}).AssertInvalid("vat_no")
	client.AssertDatabaseCount("accounts", 2)
}

func TestNewAccountsUseTheirOwnCountryAndCapabilities(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Omitted country"}).AssertInvalid("country")
	client.AssertDatabaseMissing("accounts", db.Values{"name": "Omitted country"})
	page := client.Get("/settings/accounts").AssertOK().AssertPropMissing("defaultCountry")
	page.AssertProp("vatModes.0", "non_vat_payer").AssertProp("vatModes.1", "vat_payer").AssertPropCount("vatModes", 2).
		AssertProp("countryVatModes.CZ.1", "identified_person").AssertPropMissing("countryVatModes.DE")
	if countries := page.Prop[[]string]("countries"); !slices.Contains(countries, "DE") || !slices.Contains(countries, "IS") || !slices.Contains(countries, "CZ") {
		t.Fatalf("countries %v", countries)
	}
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Firma DE", "country": "XX"}).AssertInvalid("country")
	client.AssertDatabaseMissing("accounts", db.Values{"name": "Firma DE"})
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Firma DE", "country": "de", "vat_mode": "identified_person"}).AssertInvalid("vat_mode")
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Firma DE", "country": "de"}).AssertRedirect("/dashboard").AssertProp("account.country", "DE").AssertProp("account.local_currency", "EUR").AssertProp("account.capabilities.fiscalization", "none").AssertProp("account.capabilities.vatFilings", false)
	client.Get("/settings/documents").AssertOK().AssertProp("settings.language", "en").AssertProp("settings.default_vat_rate", 19)
	submit(t, client, http.MethodPost, "/settings/accounts", map[string]any{"name": "Firma CZ", "country": "cz"}).AssertProp("account.capabilities.fiscalization", "eet").AssertProp("account.capabilities.vatFilings", true).AssertRedirect("/dashboard").
		AssertProp("account.country", "CZ").AssertProp("account.local_currency", "CZK")
}

func TestAnExistingUserAcceptsAnInvitation(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	account := client.Create(factories.Account)
	invitation := client.Create(factories.Invitation.For(&account), func(m *models.Membership) { m.Email = user.Email })

	assertErrorPage(submit(t, client.ActingAs(&user), http.MethodPost, "/accepted-invitations", map[string]any{"token": "forged"}), http.StatusNotFound)
	submit(t, client.ActingAs(&user), http.MethodPost, "/accepted-invitations", map[string]any{"token": factories.InvitationToken}).
		AssertRedirect("/settings/accounts").AssertProp("accounts.1.id", account.ID)

	client.AssertDatabaseHas("memberships", db.Values{"id": invitation.ID, "user_id": user.ID, "invite_token_hash": nil})
}

func TestANewAccountStartsWithItsCompanyDetails(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	as := client.ActingAs(&user)

	submit(t, as, http.MethodPost, "/settings/accounts", map[string]any{
		"name": "Druhá firma s.r.o.", "street": "Hlavní 1", "city": "Brno", "zip": "60200", "country": "CZ",
		"identities": ico("123 456 79"), "vat_no": "CZ12345679", "vat_mode": "non_vat_payer",
	}).AssertRedirect("/dashboard").AssertProp("account.name", "Druhá firma s.r.o.")

	as.Get("/settings/company").AssertOK().AssertProp("company.identities.0.code", "12345679").AssertProp("company.vat_no", nil).
		AssertProp("company.city", "Brno").AssertProp("company.email", user.Email)
	as.Get("/settings/accounts").AssertOK().AssertProp("accounts.1.identities.0.code", "12345679").AssertProp("accounts.0.identities", []any{})
}

func TestTheSameRegistrationNumberAndASixthOwnAccountAreRefused(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	as := client.ActingAs(&user)
	other := client.Create(factories.User)
	foreign := memberOf(client, other, models.RoleOwner, "Cizí firma")
	client.Create(factories.Invitation.For(&foreign).State(factories.Member(user, models.RoleRead)))

	submit(t, as, http.MethodPost, "/settings/accounts", map[string]any{"country": "CZ", "name": "A", "identities": ico("12345679")}).AssertRedirect("/dashboard")
	submit(t, as.From("/settings/accounts"), http.MethodPost, "/settings/accounts", map[string]any{"country": "CZ", "name": "B", "identities": ico("12345679")}).
		AssertInvalidMessage("identities.0.code", "You already have an account with this registration number")
	for _, name := range []string{"C", "D", "E"} {
		submit(t, as, http.MethodPost, "/settings/accounts", map[string]any{"country": "CZ", "name": name}).AssertRedirect("/dashboard")
	}
	assertFlashedError(submit(t, as.From("/settings/accounts"), http.MethodPost, "/settings/accounts", map[string]any{"country": "CZ", "name": "F"}).AssertRedirect("/settings/accounts"), "ACCOUNT_LIMIT")

	client.AssertDatabaseMissing("accounts", db.Values{"name": "B"})
	client.AssertDatabaseMissing("accounts", db.Values{"name": "F"})
}

func TestAMemberLeavesAnAccountButTheOwnerCannot(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	own := memberOf(client, user, models.RoleOwner, "Moje firma")
	other := memberOf(client, user, models.RoleWrite, "Druhá firma")
	foreign := memberOf(client, client.Create(factories.User), models.RoleOwner, "Cizí firma")
	as := client.ActingAs(&user)

	as.Delete("/settings/accounts/"+itoa(other.ID)+"/membership").AssertRedirect("/settings/accounts").AssertFlash("toast.code", "ACCOUNT_LEFT").AssertPropCount("accounts", 1)
	assertFlashedError(as.From("/settings/accounts").Delete("/settings/accounts/"+itoa(own.ID)+"/membership").AssertRedirect("/settings/accounts"), "OWNER_CANNOT_LEAVE")
	assertErrorPage(as.Delete("/settings/accounts/"+itoa(foreign.ID)+"/membership"), http.StatusNotFound)

	client.AssertDatabaseMissing("memberships", db.Values{"account_id": other.ID, "user_id": user.ID})
	client.AssertDatabaseHas("memberships", db.Values{"account_id": own.ID, "user_id": user.ID})
	client.AssertDatabaseCount("memberships", 2)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID})
}

func TestLeavingTheLastAccountDeletesTheLoginAndSignsOut(t *testing.T) {
	client := tests.New(t, databaseSessions)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Cizí firma")
	contact := client.Create(factories.Contact.For(&account))
	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)))
	browser := client.NewBrowser()
	logIn(t, browser, user.Email)
	client.AssertDatabaseHas("sessions", db.Values{"user_id": user.ID})

	browser.Delete("/settings/accounts/"+itoa(account.ID)+"/membership").AssertRedirect("/login").AssertFlash("toast.code", "ACCOUNT_LEFT").AssertGuest()

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
	client.AssertDatabaseMissing("sessions", db.Values{"user_id": user.ID})
	client.AssertDatabaseHas("memberships", db.Values{"account_id": account.ID, "user_id": owner.ID, "role": "owner"})
	client.AssertDatabaseHas("contacts", db.Values{"id": contact.ID})
}

func TestEveryCompanyCurrencyIsAvailableForDocuments(t *testing.T) {
	t.Parallel()
	for _, code := range models.CompanyCountries {
		currency := actions.CountryCurrency(code)
		if !slices.Contains(models.Currencies, currency) || !actions.KnownCurrency(currency) {
			t.Errorf("%s: unknown currency %s", code, currency)
		}
	}
}
