package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/identity"
	"app/models"
	"app/tests"
)

func TestTheLoginPageRendersForGuestsOnly(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login").AssertProp("auth.user", nil)
	client.ActingAs(&user).Get("/login").AssertRedirect("/dashboard")
}

func TestUsersLogInAndTheLoginIsRecordedWithTheBrowser(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	submit(t, client.WithHeader("User-Agent", "Firefox/140"), http.MethodPost, "/login", credentials(user.Email)).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)

	client.AssertDatabaseHas("user_events", db.Values{"user_id": user.ID, "kind": identity.SignedIn, "detail": "Firefox/140"})
}

func TestALoginGoesBackToTheIntendedPage(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/settings/user/events").AssertRedirect("/login")
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirectContains("/settings/user/events").AssertInertia("User/Events")
}

func TestAWrongPasswordDoesNotLogIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	submit(t, client.From("/login"), http.MethodPost, "/login", map[string]any{"email": user.Email, "password": "wrong"}).
		AssertRedirectBackWithErrors("email").AssertGuest()
	client.AssertDatabaseMissing("user_events", db.Values{"user_id": user.ID})
}

func TestLoginIsLimitedToTenAttemptsAMinute(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Freeze()

	for range 10 {
		submit(t, client, http.MethodPost, "/login", map[string]any{"email": user.Email, "password": "wrong"}).AssertInvalid("email")
	}
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertTooManyRequests().AssertGuest()
}

func TestUsersLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)

	client.Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}

func TestTheUserPageHidesSecrets(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	_, as := enableTwoFactor(t, client, user)

	as.Get("/settings/user").AssertOK().AssertInertia("User/Show").
		AssertProp("user.email", user.Email).
		AssertProp("auth.user.email", user.Email).
		AssertPropMissing("user.password").
		AssertPropMissing("user.two_factor_secret").
		AssertPropMissing("user.two_factor_recovery_codes")
}

func TestTheLoginPageSaysWhetherSignUpIsOpen(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertProp("canSignUp", true)
	client.Create(factories.User)
	client.Get("/login").AssertProp("canSignUp", false)
}

func TestAllowSignUpKeepsTheLinkOnTheLoginPage(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"ALLOW_SIGNUP": "true"}))
	client.Create(factories.User)

	client.Get("/login").AssertProp("canSignUp", true)
}

func TestARememberedLoginKeepsTheRememberCookie(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	submit(t, client.WithoutRedirects(), http.MethodPost, "/login", credentials(user.Email)).
		AssertRedirect("/dashboard").AssertCookieMissing("remember_web")
	client.Post("/logout", nil).AssertGuest()

	form := credentials(user.Email)
	form["remember"] = true
	submit(t, client.WithoutRedirects(), http.MethodPost, "/login", form).
		AssertRedirect("/dashboard").AssertCookiePresent("remember_web")
}

func TestALoginLandsOnTheDashboard(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")

	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/dashboard").AssertInertia("Dashboard")
}
