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

	"app/identity/totp"
	"app/models"
)

const factoryPassword = "password"

var databaseSessions = laraveltest.Env(map[string]string{"SESSION_DRIVER": "database"})

type enrolment struct {
	Secret        string
	URI           string
	RecoveryCodes []string
}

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

func startTwoFactor(t *testing.T, as *laraveltest.Client) enrolment {
	t.Helper()
	page := submit(t, as, http.MethodPost, "/settings/user/two-factor", password(factoryPassword)).
		AssertRedirect("/settings/user/two-factor").AssertInertia("User/TwoFactor").AssertProp("enabled", false)
	return enrolment{
		Secret:        page.Prop[string]("enrolment.secret"),
		URI:           page.Prop[string]("enrolment.uri"),
		RecoveryCodes: page.Flash[[]string]("recoveryCodes"),
	}
}

func enableTwoFactor(t *testing.T, client *laraveltest.Client, user models.User) (enrolment, *laraveltest.Client) {
	t.Helper()
	as := client.NewBrowser()
	logIn(t, as, user.Email)
	keys := startTwoFactor(t, as)
	submit(t, as, http.MethodPost, "/settings/user/two-factor/confirm", map[string]any{"code": code(t, client, keys.Secret)}).
		AssertRedirect("/settings/user/two-factor").AssertProp("enabled", true)
	return keys, as
}

func code(t *testing.T, client *laraveltest.Client, secret string) string {
	t.Helper()
	c, err := totp.Code(secret, client.Now())
	if err != nil {
		t.Fatal(err)
	}
	return c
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
