package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/identity"
	"app/tests"
)

func TestChangingTheEmail(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	logIn(t, client, user.Email)
	submit(t, client, http.MethodPut, "/settings/user/credentials", map[string]any{"current_password": factoryPassword, "email": "New@Example.cz"}).
		AssertRedirect("/settings/user").AssertFlash("toast.code", "LOGIN_DETAILS_SAVED").AssertProp("user.email", "new@example.cz")

	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": "new@example.cz", "email_verified_at": nil})
	client.AssertDatabaseHas("user_events", db.Values{"user_id": user.ID, "kind": identity.EmailChanged, "detail": "new@example.cz"})
}

func TestTheNewEmailMustBeFree(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	other := client.Create(factories.User)

	submit(t, client.ActingAs(&user), http.MethodPut, "/settings/user/credentials", map[string]any{"current_password": factoryPassword, "email": other.Email}).
		AssertInvalid("email")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": user.Email})
}

func TestChangingCredentialsNeedsTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	as := client.ActingAs(&user)

	submit(t, as, http.MethodPut, "/settings/user/credentials", map[string]any{"current_password": "wrong", "password": "brand new pass"}).AssertInvalid("current_password")
	submit(t, as, http.MethodPut, "/settings/user/credentials", map[string]any{"current_password": factoryPassword}).AssertInvalid("email")
	submit(t, as, http.MethodPut, "/settings/user/credentials", map[string]any{"current_password": factoryPassword, "password": "nine char"}).AssertInvalid("password")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "email": user.Email, "password": user.Password})
}

func TestANewPasswordLogsInAndEndsOtherSessions(t *testing.T) {
	laptop := tests.New(t, databaseSessions)
	user := laptop.Create(factories.User)
	phone := laptop.NewBrowser()
	logIn(t, laptop, user.Email)
	logIn(t, phone, user.Email)

	submit(t, laptop, http.MethodPut, "/settings/user/credentials", map[string]any{"current_password": factoryPassword, "password": "brand new pass"}).
		AssertRedirect("/settings/user")

	phone.Get("/settings/user").AssertRedirect("/login")
	laptop.Get("/settings/user").AssertOK()
	laptop.AssertDatabaseHas("user_events", db.Values{"user_id": user.ID, "kind": identity.PasswordChanged})
	laptop.Post("/logout", nil)
	submit(t, laptop, http.MethodPost, "/login", map[string]any{"email": user.Email, "password": "brand new pass"}).AssertAuthenticated()
}
