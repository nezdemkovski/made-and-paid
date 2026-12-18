package feature_test

import (
	"net/http"
	"testing"
	"time"

	"app/database/factories"
	"app/tests"
)

func TestAConfirmedPasswordOpensProtectedRoutesForFifteenMinutes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	_, as := enableTwoFactor(t, client, user)

	submit(t, as.From("/settings/user/two-factor?tab=security"), http.MethodPost, "/settings/user/two-factor/recovery-codes", nil).
		AssertRedirect("/settings/user/confirm-password").AssertInertia("Auth/ConfirmPassword").AssertProp("returnPath", "/settings/user/two-factor")
	submit(t, as, http.MethodPost, "/settings/user/confirm-password", password(factoryPassword)).AssertRedirect("/settings/user/two-factor?tab=security")

	submit(t, as.Travel(14*time.Minute), http.MethodPost, "/settings/user/two-factor/recovery-codes", nil).AssertRedirect("/settings/user/two-factor")
	submit(t, as.Travel(2*time.Minute), http.MethodPost, "/settings/user/two-factor/recovery-codes", nil).AssertRedirect("/settings/user/confirm-password")
}

func TestJSONClientsAreToldToConfirmThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	_, as := enableTwoFactor(t, client, user)

	as.PostJSON("/settings/user/two-factor/recovery-codes", nil).AssertStatus(http.StatusLocked).AssertJSONPath("code", "PASSWORD_CONFIRMATION_REQUIRED")
}

func TestAWrongPasswordConfirmsNothing(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	_, as := enableTwoFactor(t, client, user)

	submit(t, as, http.MethodPost, "/settings/user/confirm-password", password("wrong")).AssertInvalid("password")
	as.PostJSON("/settings/user/confirm-password", password("wrong")).AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.password.0", "The provided password was incorrect.")
	submit(t, as, http.MethodPost, "/settings/user/two-factor/recovery-codes", nil).AssertRedirect("/settings/user/confirm-password")
}

func TestTheConfirmationReturnsWhereTheVisitorAskedAndIsShared(t *testing.T) {
	client, _ := ownerClient(t)

	client.Get("/settings/company").AssertOK().AssertProp("auth.password_confirmed", false)
	client.Get("/settings/user/confirm-password?return=/settings/company").AssertOK().AssertInertia("Auth/ConfirmPassword").AssertProp("returnPath", "/settings/company")
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password(factoryPassword)).AssertRedirect("/settings/company").
		AssertProp("auth.password_confirmed", true)

	other := stranger(client.NewBrowser())
	submit(t, other, http.MethodPost, "/settings/user/confirm-password", map[string]any{"password": factoryPassword, "return": "/settings/members"}).AssertRedirect("/settings/members")
	third := stranger(client.NewBrowser())
	third.WithHeader("Referer", "https://evil.example/x").Delete("/settings/user").AssertRedirect("/settings/user/confirm-password").AssertProp("returnPath", "")
	third = third.WithSession(map[string]any{"identity.confirm_return": "https://evil.example/x"})
	third.Get("/settings/user/confirm-password?return=https://evil.example/x").AssertOK()
	submit(t, third, http.MethodPost, "/settings/user/confirm-password", map[string]any{"password": factoryPassword, "return": "//evil.example/x"}).AssertRedirect("/dashboard")
}
