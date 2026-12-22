package feature_test

import (
	"context"
	"net/http"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/identity"
	"app/models"
	"app/tests"
)

func signUpForm(email string) map[string]any {
	return map[string]any{"country": "CZ", "name": "Jana", "email": email, "password": "correct horse"}
}

func TestInvitedSignUpShowsTheCompanyBeforeJoining(t *testing.T) {
	client := tests.New(t)
	account := client.Create(factories.Account)
	invitation := client.Create(factories.Invitation.For(&account))
	client.Get("/register").AssertOK().AssertProp("setup", true)
	path := "/invitations/" + factories.InvitationToken
	client.Get("/register?invitation=" + factories.InvitationToken).AssertRedirect(path)
	client.Get(path).AssertOK().AssertInertia("Invitations/Show").AssertProp("invitation.account_name", account.Name).AssertProp("invitation.email", invitation.Email)
	client.AssertDatabaseHas("memberships", db.Values{"id": invitation.ID, "user_id": nil})
}

func TestOpenRegistrationCreatesAnAccountForTheFirstUser(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_SIGNUP": "true"}))

	client.Get("/register").AssertOK().AssertInertia("Auth/Register").AssertPropMissing("invitation").AssertProp("minPasswordLength", identity.MinPasswordLength)
	submit(t, client, http.MethodPost, "/register", signUpForm("Jana@Example.cz")).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{"email": "jana@example.cz", "name": "Jana"})
	client.AssertDatabaseHas("user_events", db.Values{"kind": identity.UserCreated})
	client.AssertDatabaseHas("accounts", db.Values{"name": "Jana"})
	client.Get("/settings/accounts").AssertOK().AssertProp("accounts.0.role", "owner").AssertProp("accounts.0.current", true).
		AssertProp("account.role", "owner").AssertProp("account.name", "Jana").AssertProp("accounts.0.default", true)
}

func TestSignUpIsClosedOnceTheAppHasAUser(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)

	submit(t, client.From("/register"), http.MethodPost, "/register", signUpForm("jana@example.cz")).
		AssertRedirectBackWithErrors("email").AssertInvalidMessage("email", "Sign-up is closed").AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"email": "jana@example.cz"})
}

func invitedSignUp(email, token string) map[string]any {
	form := signUpForm(email)
	delete(form, "country")
	form["invitation"] = token
	return form
}

func TestAnInvitationOpensSignUpAndJoinsItsAccount(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)
	account := client.Create(factories.Account)
	invitation := client.Create(factories.Invitation.For(&account))

	submit(t, client, http.MethodPost, "/register", invitedSignUp(invitation.Email, factories.InvitationToken)).AssertRedirect("/dashboard")

	client.AssertDatabaseHas("memberships", db.Values{"id": invitation.ID, "invite_token_hash": nil})
	client.AssertDatabaseCount("accounts", 1)
	guest := client.NewBrowser()
	assertErrorPage(guest.Get("/invitations/"+factories.InvitationToken), http.StatusNotFound)
	submit(t, guest.From("/register"), http.MethodPost, "/register", invitedSignUp("other@example.cz", factories.InvitationToken)).AssertRedirectBackWithErrors("email")
	client.AssertDatabaseCount("memberships", 1)
	client.AssertDatabaseMissing("users", db.Values{"email": "other@example.cz"})
	client.Get("/settings/accounts").AssertOK().AssertProp("accounts.0.id", account.ID).AssertProp("accounts.0.role", "write")
}

func TestSignUpLeavesNoLoginWhenTheInvitationDisappearsBeforeAcceptance(t *testing.T) {
	var invitation models.Membership
	client := tests.New(t, laraveltest.OptionFunc(func(_ testing.TB, options *laravel.Options) {
		options.Listeners = append(options.Listeners, laravel.ListenAtDispatch(func(ctx context.Context, _ model.Created[models.User]) error {
			return model.Delete(ctx, &invitation)
		}))
	}))
	account := client.Create(factories.Account)
	invitation = client.Create(factories.Invitation.For(&account))

	res := submit(t, client, http.MethodPost, "/register", invitedSignUp(invitation.Email, factories.InvitationToken))
	assertErrorPage(res, http.StatusNotFound).AssertGuest()
	client.AssertDatabaseMissing("users", db.Values{"email": invitation.Email})
	client.AssertDatabaseEmpty("user_events")
}

func TestAnInvitationIsForItsEmailAndToken(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)
	account := client.Create(factories.Account)
	invitation := client.Create(factories.Invitation.For(&account))

	submit(t, client.From("/register"), http.MethodPost, "/register", invitedSignUp("petr@example.cz", factories.InvitationToken)).AssertRedirectBackWithErrors("email")
	submit(t, client.From("/register"), http.MethodPost, "/register", invitedSignUp(invitation.Email, "forged")).AssertRedirectBackWithErrors("email")
	client.AssertDatabaseCount("users", 1)
}

func TestAllowSignUpOpensItForEveryone(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_SIGNUP": "true"}))
	client.Create(factories.User)

	submit(t, client, http.MethodPost, "/register", signUpForm("jana@example.cz")).AssertRedirect("/dashboard").AssertAuthenticated()
}

func TestSignUpNeedsAFreeEmailAndALongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	submit(t, client.From("/register"), http.MethodPost, "/register", map[string]any{"name": "J", "email": user.Email, "password": "nine char"}).
		AssertRedirectBackWithErrors("email", "password").AssertSessionMissingInput("password")
	client.AssertDatabaseCount("users", 1)
}

func TestRegistrationInACountryWithoutALocalTaxModule(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_SIGNUP": "true"}))
	form := signUpForm("is@example.com")
	delete(form, "country")
	submit(t, client, http.MethodPost, "/register", form).AssertInvalid("country")
	form["country"] = "XX"
	submit(t, client, http.MethodPost, "/register", form).AssertInvalid("country")
	client.AssertDatabaseCount("users", 0)
	form["country"] = "is"
	submit(t, client, http.MethodPost, "/register", form).AssertRedirect("/dashboard").AssertProp("account.country", "IS").AssertProp("account.local_currency", "ISK").AssertProp("account.capabilities.incomeTax", false)
	client.AssertDatabaseHas("bank_accounts", db.Values{"name": "Cash register", "currency": "ISK"})
	client.Get("/settings/documents").AssertOK().AssertProp("settings.currency", "ISK").AssertProp("settings.language", "en")
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password("correct horse")).AssertValid()
	for _, rate := range []int{-1, 101} {
		submit(t, client, http.MethodPut, "/settings/documents", documentsForm(map[string]any{"currency": "ISK", "default_vat_rate": rate})).AssertInvalid("default_vat_rate")
	}
	submit(t, client, http.MethodPut, "/settings/documents", documentsForm(map[string]any{"currency": "ISK", "default_vat_rate": 24})).AssertProp("settings.default_vat_rate", 24)
}

func TestOwnerSetupCreatesOneCompanyAndLeavesRegistrationClosed(t *testing.T) {
	client := tests.New(t)
	client.Command("owner:create",
		laraveltest.Answer("Full name", "Alex"),
		laraveltest.Answer("Email", "Alex@Example.com"),
		laraveltest.Answer("Company country code", "de"),
		laraveltest.Answer("Password", "correct horse"),
	).AssertSuccessful()
	client.AssertDatabaseHas("companies", db.Values{"country": "DE", "time_zone": "Europe/Berlin"})
	client.AssertDatabaseHas("memberships", db.Values{"email": "alex@example.com", "role": models.RoleOwner})
	client.AssertDatabaseHas("user_events", db.Values{"kind": identity.UserCreated})
	client.Command("owner:create").AssertFailed().AssertErrorOutputContains("already has users")
	client.AssertDatabaseCount("users", 1)
	client.Get("/login").AssertProp("canSignUp", false)
	submit(t, client, http.MethodPost, "/login", map[string]any{"email": "alex@example.com", "password": "correct horse"}).AssertAuthenticated()
}

func TestOwnerSetupValidatesThePasswordBeforeWriting(t *testing.T) {
	client := tests.New(t)
	client.Command("owner:create",
		laraveltest.Answer("Full name", "Alex"),
		laraveltest.Answer("Email", "alex@example.com"),
		laraveltest.Answer("Company country code", "CZ"),
		laraveltest.Answer("Password", "short"),
	).AssertFailed().AssertErrorOutputContains("password")
	client.AssertDatabaseEmpty("users")
	client.AssertDatabaseEmpty("accounts")
}

func TestTheFirstVisitorCanRegisterExactlyOneOwnerWhenSignupIsClosed(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_SIGNUP": "false", "LANDING_ENABLED": "false"}))
	second := client.NewBrowser()
	client.Get("/").AssertRedirect("/register")
	second.Get("/cs").AssertRedirect("/register")
	client.Get("/register").AssertOK().AssertProp("setup", true)
	second.Get("/register").AssertOK().AssertProp("setup", true)
	form := signUpForm("first@example.cz")
	form["first_owner"] = true
	form["password"] = "short"
	submit(t, client.From("/register"), http.MethodPost, "/register", form).AssertRedirectBackWithErrors("password").AssertInvalidMessage("password", "The password field must be at least 10 characters.").AssertSessionMissingInput("password").AssertGuest()
	client.AssertDatabaseEmpty("users")
	client.AssertDatabaseEmpty("accounts")
	client.AssertDatabaseEmpty("user_events")
	form["password"] = "correct horse"
	submit(t, client, http.MethodPost, "/register", form).AssertRedirect("/dashboard").AssertAuthenticated().
		AssertProp("account.country", "CZ").AssertProp("account.local_currency", "CZK")
	client.AssertDatabaseHas("memberships", db.Values{"email": "first@example.cz", "role": models.RoleOwner})
	stale := signUpForm("stale@example.cz")
	stale["first_owner"] = true
	submit(t, second, http.MethodPost, "/register", stale).AssertRedirect("/login").AssertProp("status", string(identity.LoginSetupComplete)).AssertGuest()
	stale["email"] = "first@example.cz"
	submit(t, second.From("/register"), http.MethodPost, "/register", stale).AssertRedirect("/login").AssertProp("status", string(identity.LoginSetupComplete)).AssertGuest()
	second.Get("/").AssertRedirect("/login")
	second.Get("/register").AssertRedirect("/login")
	submit(t, second.From("/register"), http.MethodPost, "/register", signUpForm("second@example.cz")).AssertRedirectBackWithErrors("email").AssertInvalidMessage("email", "Sign-up is closed").AssertGuest()
	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseCount("accounts", 1)
	client.AssertDatabaseCount("memberships", 1)
	client.AssertDatabaseCount("companies", 1)
	client.Command("owner:create").AssertFailed().AssertErrorOutputContains("already has users")
}
