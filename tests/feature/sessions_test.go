package feature_test

import (
	"encoding/json/jsontext"
	"net/http"
	"slices"
	"testing"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

type device struct {
	ID        string  `json:"id"`
	UserAgent *string `json:"user_agent"`
	Current   bool    `json:"current"`
}

func devicesOf(client *laraveltest.Client) []device {
	page := client.Get("/settings/user/sessions").AssertOK().AssertInertia("User/Sessions")
	return append([]device{page.Prop[device]("currentSession")}, page.Prop[[]device]("sessions.data")...)
}

func TestEachProfileRequestReadsTheSessionAndUserOnce(t *testing.T) {
	var queries tests.QueryCounter
	client := tests.New(t, databaseSessions, &queries)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)
	confirmPassword(t, client)
	for _, url := range []string{"/settings/user", "/settings/user/two-factor", "/settings/user"} {
		sessions, users := queries.CountFrom("sessions"), queries.CountFrom("users")
		client.Get(url).AssertOK()
		if n := queries.CountFrom("sessions") - sessions; n != 1 {
			t.Errorf("%s read the session %d times", url, n)
		}
		if n := queries.CountFrom("users") - users; n != 1 {
			t.Errorf("%s read the user %d times", url, n)
		}
	}
}

func TestBackgroundReadsOnlyTouchTheSessionActivityWhenJSONIsReordered(t *testing.T) {
	client := tests.New(t, databaseSessions)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)
	client.Get("/settings/user").AssertOK()
	id := devicesOf(client)[0].ID
	row := db.Table("sessions").WhereEq("id", id)
	ctx := client.Context()
	payload, err := row.Value[string](ctx, "payload")
	if err != nil {
		t.Fatal(err)
	}
	reordered := jsontext.Value(payload)
	if err := reordered.Format(jsontext.ReorderRawObjects(true)); err != nil {
		t.Fatal(err)
	}
	if _, err := row.Update(ctx, db.Values{"payload": string(reordered)}); err != nil {
		t.Fatal(err)
	}
	asInertia(client).WithHeader("X-Requested-With", "XMLHttpRequest").WithIP("203.0.113.7").WithHeader("User-Agent", "Safari").Get("/settings/user").AssertOK()
	client.AssertDatabaseHas("sessions", db.Values{"id": id, "payload": string(reordered), "ip_address": "203.0.113.7", "user_agent": "Safari"})
}

func TestSessionsAreListedWithTheCurrentOneMarked(t *testing.T) {
	laptop := tests.New(t, databaseSessions)
	user := laptop.Create(factories.User)
	phone := laptop.NewBrowser()
	logIn(t, laptop.WithHeader("User-Agent", "Firefox"), user.Email)
	logIn(t, phone.WithHeader("User-Agent", "Safari"), user.Email)

	devices := devicesOf(laptop)

	current := slices.IndexFunc(devices, func(d device) bool { return d.Current })
	if len(devices) != 2 || current < 0 || *devices[current].UserAgent != "Firefox" {
		t.Fatalf("devices %+v", devices)
	}
}

func TestExpiredSessionsAreExcludedBeforeGarbageCollection(t *testing.T) {
	client := tests.New(t, databaseSessions)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)
	logIn(t, client.NewBrowser(), user.Email)
	id := devicesOf(client)[1].ID
	ctx := client.Context()
	expired := client.Now().Add(-config.From(ctx).Session.Lifetime - time.Minute)
	if _, err := db.Table("sessions").WhereEq("id", id).Update(ctx, db.Values{"last_activity": expired}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("sessions", db.Values{"id": id})
	client.Get("/settings/user/sessions").AssertOK().AssertProp("sessions.total", 0).AssertPropCount("sessions.data", 0)
}

func TestTheCurrentSessionCannotBeEndedFromTheList(t *testing.T) {
	client := tests.New(t, databaseSessions)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)
	devices := devicesOf(client)

	client.From("/settings/user/sessions").Delete("/settings/user/sessions/"+devices[0].ID).AssertRedirectBackWithErrors("session").AssertInvalidMessage("session", "Log out to end the current session.")
	client.AssertDatabaseHas("sessions", db.Values{"id": devices[0].ID})
	client.Get("/settings/user").AssertOK()
}

func TestAnotherUsersSessionIsNotFound(t *testing.T) {
	alice := tests.New(t, databaseSessions)
	bob := alice.NewBrowser()
	aliceUser := alice.Create(factories.User)
	bobUser := alice.Create(factories.User)
	logIn(t, alice, aliceUser.Email)
	logIn(t, bob, bobUser.Email)
	bobs := devicesOf(bob)

	assertErrorPage(alice.Delete("/settings/user/sessions/"+bobs[0].ID), http.StatusNotFound)
	bob.Get("/settings/user").AssertOK()
}

func TestSessionPagesPinTheCurrentBrowserAndKeepOtherDevicesSeparate(t *testing.T) {
	client := tests.New(t, databaseSessions)
	user := client.Create(factories.User)
	logIn(t, client, user.Email)
	for range 7 {
		logIn(t, client.NewBrowser(), user.Email)
	}
	logIn(t, client.NewBrowser(), client.Create(factories.User).Email)
	page := client.Get("/settings/user/sessions").AssertOK().AssertProp("sessions.total", 7).AssertProp("sessions.last_page", 2)
	current := page.Prop[device]("currentSession")
	first := page.Prop[[]device]("sessions.data")
	second := client.Get("/settings/user/sessions?page=2").AssertOK().AssertProp("currentSession.id", current.ID).Prop[[]device]("sessions.data")
	if len(first) != 6 || len(second) != 1 {
		t.Fatalf("session pages %d and %d", len(first), len(second))
	}
	seen := map[string]bool{current.ID: true}
	for _, d := range append(first, second...) {
		if seen[d.ID] || d.Current {
			t.Fatal("duplicate session")
		}
		seen[d.ID] = true
	}
	client.Delete("/settings/user/sessions/" + first[0].ID + "?page=2").AssertRedirect("/settings/user/sessions?page=2")
	client.Get("/settings/user/sessions?page=2").AssertRedirect("/settings/user/sessions?page=1")
	client.Get("/settings/user/sessions").AssertOK().AssertProp("sessions.total", 6)
}

func TestOnlyTheInitiatingVisitReceivesItsConfirmation(t *testing.T) {
	client, _ := ownerClient(t)
	const path = "/settings/documents"
	visit := asInertia(client).WithHeader("X-Inertia-Visit", "1a06bc58-5c0e-4e00-a9b2-414a5422ca77")
	other := asInertia(client).WithHeader("X-Inertia-Visit", "d0ef084e-0e22-4ec3-8ace-6129383706b3")
	submit(t, visit.WithoutRedirects(), http.MethodPut, path, documentsForm(nil)).AssertRedirect(path)
	other.Get(path).AssertOK().AssertFlashMissing("toast")
	client.Get(path).AssertOK().AssertFlashMissing("toast")
	visit.Get(path).AssertOK().AssertFlash("toast.code", "DOCUMENT_SETTINGS_SAVED")
	visit.Get(path).AssertOK().AssertFlashMissing("toast")
	client.TravelTo(day(t, "2026-12-01"))
	submit(t, visit.WithoutRedirects(), http.MethodPut, path, documentsForm(nil)).AssertRedirect(path)
	client.TravelTo(day(t, "2026-12-02"))
	visit.Get(path).AssertOK().AssertFlashMissing("toast")
}

func TestEndedSessionsAreDeletedAndTheirDevicesCannotSignBackInWithRememberCookies(t *testing.T) {
	laptop := tests.New(t, databaseSessions)
	user := laptop.Create(factories.User)
	logIn(t, laptop, user.Email)
	phone, tablet := laptop.NewBrowser(), laptop.NewBrowser()
	form := credentials(user.Email)
	form["remember"] = true
	submit(t, phone.WithoutRedirects(), http.MethodPost, "/login", form).AssertCookiePresent("remember_web")
	id := devicesOf(phone)[0].ID
	logIn(t, tablet, user.Email)

	laptop.Delete("/settings/user/sessions/"+id).AssertRedirect("/settings/user/sessions").AssertFlash("toast.code", "SESSION_ENDED")
	laptop.AssertDatabaseMissing("sessions", db.Values{"id": id})
	phone.Get("/settings/user").AssertRedirect("/login")
	tablet.Get("/settings/user").AssertOK()
	laptop.Get("/settings/user").AssertOK().AssertInertia("User/Show")

	submit(t, phone.WithoutRedirects(), http.MethodPost, "/login", form).AssertCookiePresent("remember_web")
	submit(t, laptop, http.MethodDelete, "/settings/user/sessions", password("incorrect")).AssertInvalid("password")
	phone.Get("/settings/user").AssertOK()
	tablet.Get("/settings/user").AssertOK()
	submit(t, laptop, http.MethodDelete, "/settings/user/sessions", password(factoryPassword)).AssertRedirect("/settings/user/sessions")
	laptop.AssertDatabaseCount("sessions", 1)
	phone.Get("/settings/user").AssertRedirect("/login")
	tablet.Get("/settings/user").AssertRedirect("/login")
	laptop.Get("/settings/user").AssertOK().AssertInertia("User/Show")
}

func TestRevokingOneDeviceAfterDisablingTwoFactorKeepsTheCurrentSession(t *testing.T) {
	client := tests.New(t, databaseSessions)
	user := client.Create(factories.User)
	_, laptop := enableTwoFactor(t, client, user)
	laptop.Delete("/settings/user/two-factor").AssertRedirect("/settings/user/two-factor")
	phone := client.NewBrowser()
	form := credentials(user.Email)
	form["remember"] = true
	submit(t, phone.WithoutRedirects(), http.MethodPost, "/login", form).AssertCookiePresent("remember_web")
	id := devicesOf(phone)[0].ID
	laptop.Delete("/settings/user/sessions/" + id).AssertRedirect("/settings/user/sessions")
	phone.Get("/settings/user").AssertRedirect("/login")
	laptop.Get("/settings/user").AssertOK().AssertInertia("User/Show")
}

func TestSigningOutOtherDevicesSharesThePasswordConfirmationLimit(t *testing.T) {
	laptop := tests.New(t, databaseSessions)
	user := laptop.Create(factories.User)
	phone := laptop.NewBrowser()
	logIn(t, laptop, user.Email)
	logIn(t, phone, user.Email)
	laptop.Freeze()

	const path = "/settings/user/sessions"
	for range 10 {
		submit(t, laptop, http.MethodDelete, path, password("wrong")).AssertInvalidMessage("password", "The provided password is incorrect.")
	}
	submit(t, laptop, http.MethodDelete, path, password(factoryPassword)).AssertTooManyRequests()
	phone.Get("/settings/user").AssertOK()
	phone.PostJSON("/settings/user/confirm-password", password(factoryPassword)).AssertTooManyRequests()

	laptop.Travel(time.Minute)
	submit(t, laptop, http.MethodDelete, path, password(factoryPassword)).AssertRedirect(path)
	phone.Get("/settings/user").AssertRedirect("/login")
}
