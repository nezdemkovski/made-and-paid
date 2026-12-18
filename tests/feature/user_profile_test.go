package feature_test

import (
	"net/http"
	"slices"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/identity"
	"app/models"
	"app/tests"
)

func TestTheUserChangesTheirName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)

	submit(t, client, http.MethodPut, "/settings/user/profile", map[string]any{"name": "Jana Nováková"}).
		AssertRedirect("/settings/user").AssertFlash("toast.code", "PROFILE_SAVED").AssertProp("user.name", "Jana Nováková")
	submit(t, client.From("/settings/user"), http.MethodPut, "/settings/user/profile", map[string]any{"name": " "}).AssertInvalid("name")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "Jana Nováková"})
}

func TestTheMonthlySummaryIsTurnedOnAndOffWithThePersonalDetailsAsAnEvent(t *testing.T) {
	client, _ := ownerClient(t)
	user := userOf(t, client)
	client.Get("/settings/user").AssertProp("preferences.monthly_summary", true)

	submit(t, client, http.MethodPut, "/settings/user/profile", map[string]any{"name": "Jana", "monthly_summary": false}).
		AssertRedirect("/settings/user").AssertFlash("toast.code", "MONTHLY_SUMMARY_OFF").AssertProp("preferences.monthly_summary", false)
	submit(t, client, http.MethodPut, "/settings/user/profile", map[string]any{"name": "Jana", "monthly_summary": false}).
		AssertFlash("toast.code", "PROFILE_SAVED")
	submit(t, client, http.MethodPut, "/settings/user/profile", map[string]any{"name": "Jana"}).AssertProp("preferences.monthly_summary", false)
	submit(t, client, http.MethodPut, "/settings/interface", map[string]any{"app_theme": "auto", "monthly_summary": true}).
		AssertProp("preferences.monthly_summary", false)
	submit(t, client, http.MethodPut, "/settings/user/profile", map[string]any{"name": "Jana", "monthly_summary": true}).
		AssertFlash("toast.code", "MONTHLY_SUMMARY_ON")

	kinds, err := db.Table("user_events").WhereEq("user_id", user.ID).OrderBy("id").Pluck[string](client.Context(), "kind")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(kinds, []string{"monthly_summary_off", "monthly_summary_on"}) {
		t.Fatalf("events %v", kinds)
	}
}

func TestSessionsNameTheirDevice(t *testing.T) {
	laptop := tests.New(t, databaseSessions)
	user := laptop.Create(factories.User)
	logIn(t, laptop.WithHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0) Firefox/140.0"), user.Email)

	laptop.Get("/settings/user/sessions").AssertOK().AssertProp("currentSession.device", "Firefox 140.0 Windows")
}

func TestAUserWithoutAnAccountDeletesTheirLogin(t *testing.T) {
	client := tests.New(t, databaseSessions)
	owner := client.Create(factories.User)
	account := memberOf(client, owner, models.RoleOwner, "Moje firma")
	user := client.Create(factories.User)
	client.Create(factories.Invitation.For(&account).State(factories.Member(user, models.RoleWrite)))
	logIn(t, client, user.Email)
	confirmPassword(t, client)

	client.Delete("/settings/user").AssertRedirect("/login").AssertGuest().AssertFlash("toast.code", "USER_DELETED")

	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
	client.AssertDatabaseMissing("memberships", db.Values{"user_id": user.ID})
	client.AssertDatabaseMissing("sessions", db.Values{"user_id": user.ID})
	client.AssertDatabaseHas("memberships", db.Values{"account_id": account.ID, "user_id": owner.ID})
}

func TestDeletingTheLoginNeedsTheConfirmedPasswordAndNoOwnedAccount(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	memberOf(client, owner, models.RoleOwner, "Moje firma")
	as := client.ActingAs(&owner)

	as.From("/settings/user").Delete("/settings/user").AssertRedirect("/settings/user/confirm-password")
	confirmPassword(t, as)
	assertFlashedError(as.From("/settings/user").Delete("/settings/user").AssertRedirect("/settings/user"), "USER_OWNS_ACCOUNTS")

	client.AssertDatabaseHas("users", db.Values{"id": owner.ID})
}

func TestACombinedProfileSaveRejectsInvalidNamesBeforeChangingLogin(t *testing.T) {
	client := tests.New(t, databaseSessions)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)
	form := map[string]any{
		"name": " ", "monthly_summary": false, "current_password": factoryPassword,
		"email": "new-login@example.cz", "password": "changed password",
	}
	submit(t, client.From("/settings/user"), http.MethodPut, "/settings/user/credentials", form).AssertInvalid("name")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": user.Name, "email": user.Email, "password": user.Password})
	client.Get("/settings/user").AssertProp("preferences.monthly_summary", true)
	client.Post("/logout", nil)
	logIn(t, client, user.Email)
	form["name"] = "Jana"
	submit(t, client, http.MethodPut, "/settings/user/credentials", form).AssertRedirect("/settings/user").
		AssertProp("user.name", "Jana").AssertProp("user.email", form["email"]).AssertProp("preferences.monthly_summary", false)
	client.Post("/logout", nil)
	submit(t, client, http.MethodPost, "/login", map[string]any{"email": form["email"], "password": form["password"]}).AssertAuthenticated()
}

func TestARejectedSummaryPreferenceRollsBackTheProfileChange(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	submit(t, client.ActingAs(&user).From("/settings/user"), http.MethodPut, "/settings/user/credentials", map[string]any{
		"name": "Changed", "monthly_summary": "invalid", "current_password": factoryPassword, "email": "new-login@example.cz",
	}).AssertInvalid("monthly_summary")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": user.Name, "email": user.Email})
	client.AssertDatabaseMissing("user_events", db.Values{"user_id": user.ID, "kind": identity.EmailChanged})
}
