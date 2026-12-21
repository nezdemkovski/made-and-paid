package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/database/factories"
	"app/tests"
)

func TestHomeShowsTheProductToGuestsAndOpensTheDashboardForUsers(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"LANDING_ENABLED": "true"}))

	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("canSignUp", false)
	client.Get("/dashboard").AssertRedirect("/login")
	user := client.Create(factories.User)
	client.Get("/").AssertOK().AssertInertia("Home").AssertProp("canSignUp", false)
	client.ActingAs(&user).Get("/").AssertRedirect("/dashboard")
}

func TestPagesReportVisitsOnlyWhenAnalyticsIsConfigured(t *testing.T) {
	tag := `<script id="plausible" type="application/json">`
	tests.New(t, laraveltest.Env(map[string]string{"LANDING_ENABLED": "true"})).Get("/").AssertOK().AssertSee(tag + " null </script>")

	client := tests.New(t, laraveltest.Env(map[string]string{
		"LANDING_ENABLED": "true", "APP_URL": "https://invoices.example.cz", "PLAUSIBLE_URL": "https://stats.example.com/",
	}))
	for _, path := range []string{"/", "/login"} {
		client.Get(path).AssertOK().AssertSee(tag + `{"domain":"invoices.example.cz","endpoint":"https://stats.example.com/api/event"}</script>`)
	}
}

func TestPrivateInstallationsSkipMarketingAndSearchIndexes(t *testing.T) {
	client := tests.New(t)
	client.Create(factories.User)
	for _, path := range []string{"/", "/cs", "/de"} {
		client.Get(path).AssertRedirect("/login").AssertHeader("X-Robots-Tag", "noindex, nofollow")
	}
	client.Get("/robots.txt").AssertOK().AssertSee("Disallow: /").AssertDontSee("Sitemap:")
	client.Get("/sitemap.xml").AssertNotFound()
	client.Get("/llms.txt").AssertNotFound()
}
