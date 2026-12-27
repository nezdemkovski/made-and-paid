package feature_test

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
)

const factoryPassword = "password"

var databaseSessions = laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"})

func credentials(email string) map[string]any {
	return map[string]any{"email": email, "password": factoryPassword}
}

func password(p string) map[string]any {
	return map[string]any{"password": p}
}

func logIn(t *testing.T, client *laraveltest.Client, email string) {
	t.Helper()
	submit(t, client, http.MethodPost, "/login", credentials(email)).AssertRedirect("/dashboard").AssertAuthenticated()
}

func confirmPassword(t *testing.T, client *laraveltest.Client) {
	t.Helper()
	submit(t, client, http.MethodPost, "/settings/user/confirm-password", password(factoryPassword)).AssertValid()
}

func enableTwoFactor(t *testing.T, client *laraveltest.Client, user models.User) ([]string, *laraveltest.Client) {
	t.Helper()
	as := client.NewBrowser()
	logIn(t, as, user.Email)
	confirmPassword(t, as)
	setup := as.Post("/settings/user/two-factor", nil).AssertRedirect("/settings/user/two-factor")
	codes := submit(t, as, http.MethodPost, "/settings/user/two-factor/confirm", map[string]any{"code": setup.TwoFactorCode()}).
		AssertRedirect("/settings/user/two-factor").AssertProp("enabled", true).Flash[[]string]("recoveryCodes")
	return codes, as
}

func reload(t *testing.T, client *laraveltest.Client, user models.User) models.User {
	t.Helper()
	fresh, err := model.Find[models.User](client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return fresh
}

func itoa(id int64) string { return strconv.FormatInt(id, 10) }

func day(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.ParseInLocation(time.DateOnly, s, time.UTC)
	if err != nil {
		t.Fatal(err)
	}
	return d.Add(12 * time.Hour)
}

func onlySections(sections ...models.Section) func(*factory.Faker, *models.Membership) {
	return func(_ *factory.Faker, m *models.Membership) {
		m.Sections = db.NewJSON(sections)
	}
}
