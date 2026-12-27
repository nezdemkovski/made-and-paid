package feature_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/identity"
	"app/models"
	"app/tests"
)

func TestAUserWithTwoFactorNeedsACodeAfterThePassword(t *testing.T) {
	client := tests.New(t)
	factors, err := auth.GenerateTwoFactorCredentials(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	user := client.Create(factories.User, func(u *models.User) {
		u.TwoFactor = new(crypt.NewEncrypted(factors))
	})
	code := factors.CurrentCode(client.Context())
	client.NewBrowser().PostJSON("/login", credentials(user.Email)).AssertOK().AssertJSONPath("two_factor", true).AssertGuest()

	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).
		AssertRedirect("/two-factor-challenge").AssertInertia("Auth/TwoFactorChallenge").AssertGuest()
	client.AssertDatabaseMissing("user_events", db.Values{"user_id": user.ID, "kind": identity.SignedIn})
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{}).AssertInvalid("code").AssertGuest()
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": "invalid"}).AssertInvalid("code").AssertGuest()
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": code}).
		AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)
	client.AssertDatabaseHas("user_events", db.Values{"user_id": user.ID, "kind": identity.SignedIn})
	client.Post("/logout", nil)
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": code}).AssertInvalid("code").AssertGuest()
}

func TestARecoveryCodeLogsInOnce(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	codes, _ := enableTwoFactor(t, client, user)
	used := codes[3]

	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": used}).AssertRedirect("/dashboard").AssertAuthenticated()

	left := client.Find[models.User](user.ID).TwoFactorCredentials().RecoveryCodes()
	if len(left) != len(codes)-1 || slices.Contains(left, used) {
		t.Fatal("the redeemed recovery code was not removed from the set")
	}
	client.Post("/logout", nil)
	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": used}).AssertInvalid("code").AssertGuest()
}

func TestTheChallengeNeedsThePasswordFirst(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	codes, _ := enableTwoFactor(t, client, user)

	client.Get("/two-factor-challenge").AssertRedirect("/login")
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": codes[0]}).AssertRedirect("/login").AssertGuest()
}

func TestThePasswordStepExpiresAfterTenMinutes(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	codes, _ := enableTwoFactor(t, client, user)

	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	client.Travel(10 * time.Minute)
	submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": codes[0]}).AssertRedirect("/login").AssertGuest()
}

func TestTheChallengeHasItsOwnAttemptLimit(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	codes, _ := enableTwoFactor(t, client, user)
	client.Freeze()

	submit(t, client, http.MethodPost, "/login", credentials(user.Email)).AssertRedirect("/two-factor-challenge")
	for range 5 {
		submit(t, client, http.MethodPost, "/two-factor-challenge", map[string]any{"code": "invalid"}).AssertInvalid("code").AssertGuest()
	}
	client.PostJSON("/two-factor-challenge", map[string]any{"code": codes[0]}).AssertTooManyRequests().AssertGuest()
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
