package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/identity"
	"app/tests"
)

const resetSent = "If the email belongs to an account, a reset link is on its way."

func TestPasswordRecoveryWithoutSystemMailNeverPromisesOrQueuesALink(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"MAIL_MAILER": "smtp", "MAIL_SMTP_URL": ""}))
	emails := mailtest.New(client)
	user := client.Create(factories.User)
	client.Get("/forgot-password").AssertOK().AssertProp("mailAvailable", false)
	for _, email := range []string{user.Email, "unknown@example.com"} {
		submit(t, client.From("/forgot-password"), http.MethodPost, "/forgot-password", map[string]any{"email": email}).
			AssertRedirect("/forgot-password").AssertProp("mailAvailable", false).AssertProp("status", nil).AssertGuest()
	}
	emails.AssertQueuedTimes[auth.ResetPasswordEmail](0)
}

func TestAForgottenPasswordIsResetFromTheEmailedLink(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)
	user := client.Create(factories.User)

	submit(t, client.From("/forgot-password"), http.MethodPost, "/forgot-password", map[string]any{"email": user.Email}).
		AssertRedirect("/forgot-password").AssertInertia("Auth/ForgotPassword").AssertProp("mailAvailable", true).AssertProp("status", resetSent)
	sent := emails.Queued[auth.ResetPasswordEmail]()
	if len(sent) != 1 {
		t.Fatalf("%d reset emails", len(sent))
	}
	link, _ := url.Parse(sent[0].Mailable.URL)
	token := strings.TrimPrefix(link.Path, "/reset-password/")
	client.Get(link.RequestURI()).AssertOK().AssertInertia("Auth/ResetPassword").AssertProp("token", token).AssertProp("email", user.Email).AssertProp("minPasswordLength", identity.MinPasswordLength)

	submit(t, client, http.MethodPost, "/reset-password", map[string]any{"token": token, "email": user.Email, "password": "brand new pass"}).
		AssertRedirect("/login").AssertProp("status", string(identity.LoginPasswordReset))

	client.AssertDatabaseHas("user_events", db.Values{"user_id": user.ID, "kind": identity.PasswordReset})
	submit(t, client, http.MethodPost, "/login", map[string]any{"email": user.Email, "password": "brand new pass"}).AssertAuthenticated()
}

func TestAnUnknownEmailGetsTheSameAnswerAndNoEmail(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	submit(t, client.From("/forgot-password"), http.MethodPost, "/forgot-password", map[string]any{"email": "nobody@example.cz"}).
		AssertRedirect("/forgot-password").AssertProp("status", resetSent)

	emails.AssertQueuedTimes[auth.ResetPasswordEmail](0)
}

func TestTheNewPasswordMustBeLong(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	submit(t, client, http.MethodPost, "/reset-password", map[string]any{"token": "any", "email": user.Email, "password": "nine char"}).
		AssertInvalid("password")
}
