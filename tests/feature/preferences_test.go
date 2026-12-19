package feature_test

import (
	"net/http"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestPreferencesStartWithTheAutomaticTheme(t *testing.T) {
	client, _ := ownerClient(t)

	client.Get("/settings/interface").AssertOK().AssertInertia("Preferences/Show").
		AssertProp("preferences.app_theme", "auto")
}

func TestPreferencesBelongToTheLoginInEveryAccount(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	memberOf(client, user, models.RoleOwner, "Moje firma")
	other := memberOf(client, user, models.RoleWrite, "Druhá firma")
	logIn(t, client, user.Email)

	submit(t, client.From("/invoices"), http.MethodPut, "/settings/interface", map[string]any{"app_theme": "dark"}).
		AssertRedirect("/invoices").AssertProp("preferences.app_theme", "dark")
	submit(t, client.From("/settings/interface"), http.MethodPut, "/settings/current-account", map[string]any{"account_id": other.ID}).AssertRedirect("/settings/interface")

	client.Get("/settings/interface").AssertOK().
		AssertProp("preferences.app_theme", "dark")
	stranger(client).Get("/settings/interface").AssertOK().AssertProp("preferences.app_theme", "auto")
}

func TestPreferencesAreValidated(t *testing.T) {
	client, _ := ownerClient(t)

	submit(t, client, http.MethodPut, "/settings/interface", map[string]any{"app_theme": "neon"}).
		AssertInvalid("app_theme")
}

func TestReadersKeepTheirOwnPreferences(t *testing.T) {
	client, account := ownerClient(t)

	reader := joined(client, account, models.RoleRead)
	submit(t, reader.From("/settings/interface"), http.MethodPut, "/settings/interface", map[string]any{"app_theme": "light"}).
		AssertRedirect("/settings/interface")
	reader.Get("/settings/interface").AssertProp("preferences.app_theme", "light")
	client.Get("/settings/interface").AssertProp("preferences.app_theme", "auto")
}

func TestCommunicationLanguageBelongsToTheUser(t *testing.T) {
	client, account := ownerClient(t)
	client.Get("/settings/interface").AssertProp("preferences.language", "en")
	save := func(values map[string]any) {
		submit(t, client.From("/settings/interface"), http.MethodPut, "/settings/interface", values).AssertRedirect("/settings/interface").AssertProp("preferences.language", "cs")
	}
	save(map[string]any{"app_theme": "auto", "language": "cs"})
	save(map[string]any{"app_theme": "dark"})
	for _, invalid := range []any{nil, "sk", "de-AT"} {
		submit(t, client, http.MethodPut, "/settings/interface", map[string]any{"app_theme": "auto", "language": invalid}).AssertInvalid("language")
	}
	client.Get("/settings/interface").AssertProp("preferences.language", "cs")
	submit(t, client.From("/settings/interface"), http.MethodPut, "/settings/interface", map[string]any{"language": "de"}).AssertRedirect("/settings/interface").AssertProp("preferences.language", "de")
	joined(client, account, models.RoleRead).Get("/settings/interface").AssertProp("preferences.language", "en")
}

func TestInterfaceLanguageFollowsTheUserAcrossDevices(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Studio")
	logIn(t, client, user.Email)
	client.Get("/settings/interface").AssertProp("preferences.interface_language", nil)
	submit(t, client.From("/settings/interface"), http.MethodPut, "/settings/interface", map[string]any{"app_theme": "dark", "language": "cs", "interface_language": "en"}).AssertRedirect("/settings/interface")
	phone := client.NewBrowser()
	logIn(t, phone, user.Email)
	phone.Get("/dashboard").AssertProp("preferences.interface_language", "en").AssertSee(`data-language="en"`)
	submit(t, phone.From("/dashboard"), http.MethodPut, "/settings/interface", map[string]any{"interface_language": "cs"}).AssertRedirect("/dashboard").AssertProp("preferences.app_theme", "dark").AssertProp("preferences.language", "cs")
	submit(t, phone.From("/dashboard"), http.MethodPut, "/settings/interface", map[string]any{"interface_language": "de-AT"}).AssertProp("preferences.interface_language", "de-AT")
	submit(t, phone.From("/dashboard"), http.MethodPut, "/settings/interface", map[string]any{"interface_language": "cs"}).AssertProp("preferences.interface_language", "cs")
	for _, invalid := range []any{nil, "", "cz", "de", "de-CH"} {
		submit(t, client, http.MethodPut, "/settings/interface", map[string]any{"interface_language": invalid}).AssertInvalid("interface_language")
	}
	submit(t, client.From("/settings/interface"), http.MethodPut, "/settings/interface", map[string]any{"app_theme": "light"}).AssertProp("preferences.interface_language", "cs")
	joined(client, account, models.RoleRead).Get("/settings/interface").AssertProp("preferences.interface_language", nil)
}
