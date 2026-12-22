package feature_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/identity"
	"app/tests"
)

func TestEnablingTwoFactorGivesAnAppLinkAndTenRecoveryCodes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	logIn(t, client, user.Email)
	keys := startTwoFactor(t, client)

	if !strings.HasPrefix(keys.URI, "otpauth://totp/") || len(keys.RecoveryCodes) != 10 {
		t.Fatal("missing authenticator URI or recovery codes")
	}
	stored := reload(t, client, user)
	if stored.TwoFactorSecret == nil || stored.TwoFactorSecret.Value != keys.Secret || stored.TwoFactorConfirmedAt != nil {
		t.Fatal("the secret must be stored, unconfirmed")
	}
	client.Get("/settings/user/two-factor").AssertProp("enrolment.secret", keys.Secret).AssertFlashMissing("recoveryCodes")
}

func TestEnablingTwoFactorNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user)

	submit(t, as, http.MethodPost, "/settings/user/two-factor", password("wrong")).AssertInvalid("password")
	if reload(t, client, user).TwoFactorSecret != nil {
		t.Fatal("stored a secret")
	}
}

func TestConfirmingTwoFactorAfterReloadShowsRecoveryCodesOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)
	keys := startTwoFactor(t, client)

	client.Get("/settings/user/two-factor").AssertProp("enrolment.secret", keys.Secret).AssertFlashMissing("recoveryCodes")
	submit(t, client, http.MethodPost, "/settings/user/two-factor/confirm", map[string]any{"code": "invalid"}).AssertInvalid("code")
	codes := submit(t, client, http.MethodPost, "/settings/user/two-factor/confirm", map[string]any{"code": code(t, client, keys.Secret)}).
		AssertRedirect("/settings/user/two-factor").AssertProp("enabled", true).AssertProp("enrolment", nil).Flash[[]string]("recoveryCodes")
	if len(codes) != 10 || !slices.Equal(codes, keys.RecoveryCodes) {
		t.Fatal("confirmation did not return the enrolled recovery codes")
	}
	client.Get("/settings/user/two-factor").AssertFlashMissing("recoveryCodes")

	if !reload(t, client, user).HasTwoFactor() {
		t.Fatal("not confirmed")
	}
	client.AssertDatabaseHas("user_events", db.Values{"user_id": user.ID, "kind": identity.TwoFactorEnabled})
}

func TestTwoFactorIsNotEnabledOrConfirmedTwice(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	keys, as := enableTwoFactor(t, client, user)

	assertFlashedError(submit(t, as.From("/settings/user/two-factor"), http.MethodPost, "/settings/user/two-factor", password(factoryPassword)), "TWO_FACTOR_ALREADY_ENABLED")
	assertFlashedError(submit(t, as.From("/settings/user/two-factor"), http.MethodPost, "/settings/user/two-factor/confirm", map[string]any{"code": code(t, client, keys.Secret)}), "TWO_FACTOR_NOT_PENDING")
	if s := reload(t, client, user); !s.HasTwoFactor() || s.TwoFactorSecret.Value != keys.Secret {
		t.Fatal("a refused re-enrolment changed the secret")
	}
}

func TestDisablingTwoFactorNeedsThePassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	_, as := enableTwoFactor(t, client, user)

	submit(t, as, http.MethodDelete, "/settings/user/two-factor", password("wrong")).AssertInvalid("password")
	if !reload(t, client, user).HasTwoFactor() {
		t.Fatal("a wrong password disabled two-factor")
	}
	submit(t, as, http.MethodDelete, "/settings/user/two-factor", password(factoryPassword)).AssertRedirect("/settings/user/two-factor").AssertProp("enabled", false)

	stored := reload(t, client, user)
	if stored.HasTwoFactor() || stored.TwoFactorSecret != nil || stored.TwoFactorRecoveryCodes != nil {
		t.Fatal("two-factor left behind")
	}
	client.AssertDatabaseHas("user_events", db.Values{"user_id": user.ID, "kind": identity.TwoFactorDisabled})
}

func TestNewRecoveryCodesReplaceTheOldOnes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	keys, as := enableTwoFactor(t, client, user)
	confirmPassword(t, as)

	fresh := submit(t, as, http.MethodPost, "/settings/user/two-factor/recovery-codes", nil).
		AssertRedirect("/settings/user/two-factor").Flash[[]string]("recoveryCodes")

	if len(fresh) != len(keys.RecoveryCodes) || !slices.Equal(reload(t, client, user).TwoFactorRecoveryCodes.Value, fresh) {
		t.Fatal("regenerated codes do not match the stored set")
	}
	as.Get("/settings/user/two-factor").AssertFlashMissing("recoveryCodes")
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"recovery_code": keys.RecoveryCodes[0]}).
		AssertInvalid("recovery_code").AssertGuest()
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"recovery_code": fresh[0]}).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
}

func TestRecoveryCodesNeedTwoFactor(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user)
	confirmPassword(t, as)

	assertFlashedError(submit(t, as.From("/settings/user/two-factor"), http.MethodPost, "/settings/user/two-factor/recovery-codes", nil), "TWO_FACTOR_DISABLED")
	if reload(t, client, user).TwoFactorRecoveryCodes != nil {
		t.Fatal("stored recovery codes without two-factor")
	}
}
