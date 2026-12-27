package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
)

var fourHourSession = laraveltest.Env(map[string]string{"SESSION_LIFETIME": "240"})

func TestAConfirmedPasswordOpensProtectedRoutesForThreeHours(t *testing.T) {
	client, _ := ownerClient(t, fourHourSession)
	const target = "/settings/user/two-factor?tab=security"

	client.Get(target).AssertRedirect("/settings/user/confirm-password").AssertInertia("Auth/ConfirmPassword")
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password(factoryPassword)).AssertRedirect(target).
		AssertProp("auth.password_confirmed", true)

	client.Travel(3*time.Hour-time.Second).Get(target).AssertOK().AssertProp("auth.password_confirmed", true)
	client.Travel(time.Second).Get(target).AssertRedirect("/settings/user/confirm-password").AssertProp("auth.password_confirmed", false)
}

func TestAWrongPasswordConfirmsNothing(t *testing.T) {
	client, _ := ownerClient(t)
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password("wrong")).AssertInvalid("password")
	client.PostJSON("/settings/user/confirm-password", password("wrong")).AssertStatus(http.StatusUnprocessableEntity).
		AssertJSONPath("errors.password.0", "The provided password is incorrect.")
	client.Get("/settings/user/two-factor").AssertRedirect("/settings/user/confirm-password")
	client.PostJSON("/settings/user/two-factor/recovery-codes", nil).AssertStatus(http.StatusLocked).
		AssertJSONPath("message", "Password confirmation required.")
}

func TestInlineConfirmationReturnsToTheEditorAndIsShared(t *testing.T) {
	client, _ := ownerClient(t)
	const target = "/settings/company?edit=1"
	client.Get(target).AssertOK().AssertProp("auth.password_confirmed", false)
	submit(t, client.From(target), http.MethodPost, "/settings/user/confirm-password", map[string]any{
		"password": factoryPassword, "inline": true,
	}).AssertRedirect(target).AssertProp("auth.password_confirmed", true)
}

func TestPasswordConfirmationIgnoresAnExternalReferrer(t *testing.T) {
	client, _ := ownerClient(t)
	client.WithHeader("Referer", "https://evil.example/x").Delete("/settings/user").AssertRedirect("/settings/user/confirm-password")
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password(factoryPassword)).AssertRedirect("/dashboard")
}
