package feature_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAUserWithTwoFactorNeedsACodeAfterThePassword(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Unix(1234567890, 0))
	const rfc6238Secret = "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"
	user := client.Create(factories.User, func(u *models.User) {
		u.TwoFactorSecret = new(crypt.NewEncrypted(rfc6238Secret))
		u.TwoFactorConfirmedAt = new(client.Now())
	})

	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).
		AssertRedirect("/two-factor-challenge").AssertInertia("Auth/TwoFactorChallenge").AssertGuest()
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{}).AssertInvalid("code").AssertGuest()
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": "081804"}).AssertInvalid("code").AssertGuest()
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": "005924"}).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
}

func TestARecoveryCodeLogsInOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	keys, _ := enableTwoFactor(t, client, user)
	used := keys.RecoveryCodes[3]

	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"recovery_code": used}).AssertRedirect("/dashboard").AssertAuthenticated()

	left := reload(t, client, user).TwoFactorRecoveryCodes.Value
	if len(left) != len(keys.RecoveryCodes)-1 || slices.Contains(left, used) {
		t.Fatal("the redeemed recovery code was not removed from the set")
	}
	client.Post("/logout", nil)
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"recovery_code": used}).AssertInvalid("recovery_code").AssertGuest()
}

func TestTheChallengeNeedsThePasswordFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	keys, _ := enableTwoFactor(t, client, user)

	client.Get("/two-factor-challenge").AssertRedirect("/login")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": code(t, client, keys.Secret)}).AssertInvalid("code").AssertGuest()
}

func TestThePasswordStepExpiresAfterFiveMinutes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	keys, _ := enableTwoFactor(t, client, user)

	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	client.Travel(6 * time.Minute)
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": code(t, client, keys.Secret)}).AssertInvalid("code").AssertGuest()
}

func TestTheChallengeHasItsOwnAttemptLimit(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	keys, _ := enableTwoFactor(t, client, user)
	client.Freeze()

	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	for range 10 {
		submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": "invalid"}).AssertInvalid("code").AssertGuest()
	}
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": code(t, client, keys.Secret)}).AssertTooManyRequests().AssertGuest()
}

func TestChallengeEndsIfTheLoginIsDeletedAfterPasswordVerification(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	enableTwoFactor(t, client, user)
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	if err := model.Delete(client.Context(), &user); err != nil {
		t.Fatal(err)
	}
	client.Get("/two-factor-challenge").AssertRedirect("/login").AssertGuest()
}
