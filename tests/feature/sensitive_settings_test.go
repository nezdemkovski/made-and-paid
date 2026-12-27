package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/support/smtp/smtptest"
)

func TestBankSettingsRequireRecentConfirmationForEveryWrite(t *testing.T) {
	client, account := ownerClient(t, fourHourSession)
	client.Get("/settings/bank-accounts").AssertOK().AssertProp("auth.password_confirmed", false)
	form := map[string]any{"name": "Fio", "currency": "CZK", "number": "2000145399/0800"}
	submit(t, client, http.MethodPost, "/settings/bank-accounts", form).AssertRedirect("/settings/user/confirm-password")
	client.AssertDatabaseMissing("bank_accounts", db.Values{"account_id": account.ID, "name": "Fio"})
	confirmPassword(t, client)
	submit(t, client, http.MethodPost, "/settings/bank-accounts", form).AssertRedirect("/settings/bank-accounts")
	form["name"] = "Reserve"
	client.Travel(3*time.Hour - time.Minute)
	submit(t, client, http.MethodPost, "/settings/bank-accounts", form).AssertRedirect("/settings/bank-accounts")
	var id int64
	for _, a := range bankAccountsOf(client) {
		if a.Name == "Reserve" {
			id = a.ID
		}
	}
	if id == 0 {
		t.Fatal("missing reserve account")
	}
	path := "/settings/bank-accounts/" + itoa(id)
	client.Travel(time.Minute)
	form["name"] = "Changed"
	for _, method := range []string{http.MethodPut, http.MethodPatch, http.MethodDelete} {
		submit(t, client, method, path, form).AssertRedirect("/settings/user/confirm-password")
		client.AssertDatabaseHas("bank_accounts", db.Values{"id": id, "name": "Reserve"})
	}
	confirmPassword(t, client)
	submit(t, client, http.MethodDelete, path, nil).AssertRedirect("/settings/bank-accounts")
	client.AssertDatabaseMissing("bank_accounts", db.Values{"id": id})
}

func TestSmtpSettingsRequireRecentConfirmationBeforeReadingOrWriting(t *testing.T) {
	client, account := ownerClient(t, fourHourSession)
	stub := smtptest.Start(t, "tajne-heslo")
	form := smtpForm(stub, nil)
	client.Get("/settings/smtp/edit").AssertOK().AssertPropMissing("settings").AssertProp("auth.password_confirmed", false)
	submit(t, client, http.MethodPut, "/settings/smtp", form).AssertRedirect("/settings/user/confirm-password")
	client.AssertDatabaseMissing("email_settings", db.Values{"account_id": account.ID, "smtp_host": stub.Host})
	confirmPassword(t, client)
	submit(t, client, http.MethodPut, "/settings/smtp", form).AssertRedirect("/settings/emails")
	client.Travel(3 * time.Hour)
	client.Get("/settings/smtp/edit").AssertPropMissing("settings")
	for _, path := range []string{"/settings/emails", "/settings/emails/edit"} {
		client.Get(path).AssertOK().AssertPropMissing("settings.smtp_user").AssertPropMissing("settings.smtp_port").AssertPropMissing("settings.smtp_password_set")
	}
	submit(t, client, http.MethodDelete, "/settings/smtp", nil).AssertRedirect("/settings/user/confirm-password")
	client.AssertDatabaseHas("email_settings", db.Values{"account_id": account.ID, "smtp_host": stub.Host})
	confirmPassword(t, client)
	submit(t, client, http.MethodDelete, "/settings/smtp", nil).AssertRedirect("/settings/emails")
}

func TestLeavingConfirmationDoesNotApplyPendingChangesForATwoFactorOwner(t *testing.T) {
	o := newAPIOwner(t, fourHourSession)
	_, client := enableTwoFactor(t, o.guest, o.user)
	client.Travel(3 * time.Hour)
	client.Get("/settings/company").AssertOK()
	change := companyForm(map[string]any{"name": "Unconfirmed"})
	submit(t, client.From("/settings/company"), http.MethodPut, "/settings/company", change).AssertRedirect("/settings/user/confirm-password")
	submit(t, client.From("/settings/user/api-credentials"), http.MethodPost, "/settings/user/api-credentials", map[string]any{"name": "Unconfirmed", "scopes": []string{"api:read"}}).AssertRedirect("/settings/user/confirm-password")
	client.Get("/settings").AssertOK()
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password("invalid")).AssertInvalid("password")
	client.Get("/settings/user/api-credentials").AssertRedirect("/settings/user/confirm-password")
	client.AssertDatabaseHas("accounts", db.Values{"id": o.account.ID, "name": o.account.Name})
	client.AssertDatabaseMissing("personal_access_tokens", db.Values{"user_id": o.user.ID})
}
