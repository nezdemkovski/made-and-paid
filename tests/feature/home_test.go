package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestHomeShowsTheProductToGuestsAndOpensTheDashboardForUsers(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("canSignUp", false)
	client.Get("/dashboard").AssertRedirect("/login")
	user := client.Create(factories.User)
	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("canSignUp", false)
	client.ActingAs(&user).Get("/").AssertRedirect("/dashboard")
}

func TestPagesReportVisitsOnlyWhenAnalyticsIsConfigured(t *testing.T) {
	tag := `<script id="plausible" type="application/json">`
	tests.New(t).Get("/").AssertOK().AssertSee(tag + " null </script>")

	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_URL": "https://invoices.example.cz", "PLAUSIBLE_URL": "https://stats.example.com/",
	}))
	for _, path := range []string{"/", "/login"} {
		client.Get(path).AssertOK().AssertSee(tag + `{"domain":"invoices.example.cz","endpoint":"https://stats.example.com/api/event"}</script>`)
	}
}
