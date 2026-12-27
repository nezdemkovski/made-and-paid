package feature_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/identity"
	"app/models"
	"app/tests"
)

func TestEnablingTwoFactorNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user)
	as.Post("/settings/user/two-factor", nil).AssertRedirect("/settings/user/confirm-password")
	as.PasswordConfirmed().Get("/settings/user/two-factor").AssertProp("enrolment", nil)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor": nil})
}

func TestConfirmingTwoFactorAfterReloadShowsRecoveryCodesOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)
	client.PasswordConfirmed()
	setup := client.Post("/settings/user/two-factor", nil).
		AssertRedirect("/settings/user/two-factor").AssertInertia("User/TwoFactor").AssertProp("enabled", false).
		AssertFlashMissing("recoveryCodes")
	secret := setup.Prop[string]("enrolment.secret")
	if secret == "" || !strings.HasPrefix(setup.Prop[string]("enrolment.qrCode"), "<svg ") {
		t.Fatal("missing manual key or authenticator QR code")
	}
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor": nil})
	client.Get("/settings/user/two-factor").AssertProp("enrolment.secret", secret).AssertFlashMissing("recoveryCodes")
	submit(t, client, http.MethodPost, "/settings/user/two-factor/confirm", map[string]any{"code": "invalid"}).AssertInvalid("code")
	codes := submit(t, client, http.MethodPost, "/settings/user/two-factor/confirm", map[string]any{"code": setup.TwoFactorCode()}).
		AssertRedirect("/settings/user/two-factor").AssertProp("enabled", true).AssertProp("enrolment", nil).Flash[[]string]("recoveryCodes")
	if len(codes) != 8 || !slices.Equal(codes, client.Find[models.User](user.ID).TwoFactorCredentials().RecoveryCodes()) {
		t.Fatal("confirmation did not return the enrolled recovery codes")
	}
	client.Get("/settings/user/two-factor").AssertFlashMissing("recoveryCodes")
	client.AssertDatabaseHas("user_events", db.Values{"user_id": user.ID, "kind": identity.TwoFactorEnabled})
}

func TestTwoFactorIsNotEnabledOrConfirmedTwice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	codes, as := enableTwoFactor(t, client, user)
	as.Post("/settings/user/two-factor", nil).AssertRedirect("/settings/user/two-factor").AssertProp("enrolment", nil)
	submit(t, as, http.MethodPost, "/settings/user/two-factor/confirm", map[string]any{"code": codes[0]}).AssertInvalid("code")
	if !slices.Equal(client.Find[models.User](user.ID).TwoFactorCredentials().RecoveryCodes(), codes) {
		t.Fatal("a refused re-enrolment changed the recovery codes")
	}
}

func TestDisablingTwoFactorNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	codes, _ := enableTwoFactor(t, client, user)
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": codes[0]}).AssertAuthenticated()
	client.Delete("/settings/user/two-factor").AssertRedirect("/settings/user/confirm-password")
	if client.Find[models.User](user.ID).TwoFactor == nil {
		t.Fatal("disabled two-factor before password confirmation")
	}
	client.PasswordConfirmed()
	client.Delete("/settings/user/two-factor").AssertRedirect("/settings/user/two-factor").AssertProp("enabled", false)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor": nil})
	client.AssertDatabaseHas("user_events", db.Values{"user_id": user.ID, "kind": identity.TwoFactorDisabled})
}

func TestNewRecoveryCodesReplaceTheOldOnes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	codes, as := enableTwoFactor(t, client, user)
	fresh := as.Post("/settings/user/two-factor/recovery-codes", nil).
		AssertRedirect("/settings/user/two-factor").Flash[[]string]("recoveryCodes")
	if len(fresh) != len(codes) || !slices.Equal(client.Find[models.User](user.ID).TwoFactorCredentials().RecoveryCodes(), fresh) {
		t.Fatal("regenerated codes do not match the stored set")
	}
	as.Get("/settings/user/two-factor").AssertFlashMissing("recoveryCodes")
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": codes[0]}).
		AssertInvalid("code").AssertGuest()
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": fresh[0]}).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
}

func TestRecoveryCodesNeedTwoFactor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user).PasswordConfirmed()
	as.Post("/settings/user/two-factor/recovery-codes", nil).AssertRedirect("/settings/user/two-factor").AssertFlashMissing("recoveryCodes")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "two_factor": nil})
}
