package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

var fourHourSession = laraveltest.Env(map[string]string{"SESSION_LIFETIME": "240"})

func TestAConfirmedPasswordOpensProtectedRoutesForThreeHours(t *testing.T) {
	client, _ := ownerClient(t, fourHourSession)
	const target = "/settings/user/two-factor?tab=security"

	client.Get(target).AssertRedirect("/settings/user/confirm-password").AssertInertia("Auth/ConfirmPassword")
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password(factoryPassword)).AssertRedirect(target)

	client.Travel(3*time.Hour - time.Second).Get(target).AssertOK().AssertInertia("User/TwoFactor")
	client.Travel(time.Second).Get(target).AssertRedirect("/settings/user/confirm-password")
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

func TestProtectedInertiaWriteWaitsForAnExplicitRetry(t *testing.T) {
	client, account := ownerClient(t)
	const path = "/settings/bank-accounts"
	form := map[string]any{"name": "Reserve", "currency": "CZK", "number": "2000145399/0800"}
	write := asInertia(client.From(path)).WithHeader("Accept", "application/json")
	submit(t, write, http.MethodPost, path, form).AssertStatus(http.StatusLocked).
		AssertJSONPath("message", "Password confirmation required.")
	client.AssertDatabaseMissing("bank_accounts", db.Values{"account_id": account.ID, "name": "Reserve"})

	client.PostJSON("/settings/user/confirm-password", password(factoryPassword)).AssertNoContent()
	client.AssertDatabaseMissing("bank_accounts", db.Values{"account_id": account.ID, "name": "Reserve"})

	submit(t, write, http.MethodPost, path, map[string]any{"name": "Reserve", "currency": "invalid"}).
		AssertRedirect(path).AssertInvalid("currency")
	submit(t, write, http.MethodPost, path, form).AssertRedirect(path).AssertValid()
	var matching int
	for _, bank := range bankAccountsOf(client) {
		if bank.Name == "Reserve" {
			matching++
		}
	}
	if matching != 1 {
		t.Fatalf("found %d reserve accounts, want exactly one", matching)
	}
}

func TestPasswordConfirmationIgnoresAnExternalReferrer(t *testing.T) {
	client, _ := ownerClient(t)
	client.WithHeader("Referer", "https://evil.example/x").Delete("/settings/user").AssertRedirect("/settings/user/confirm-password")
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password(factoryPassword)).AssertRedirect("/dashboard")
}
