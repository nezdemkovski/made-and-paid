package feature_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/jobs"
	"app/tests"
)

const registrationPath = "/mcp/register"

func TestMCPDynamicRegistrationSupportsPublicClientsAcrossRotation(t *testing.T) {
	a := startMCPAuthorization(t)
	a.guest.Get("/.well-known/oauth-authorization-server").AssertOK().
		AssertJSONPath("registration_endpoint", a.resource+"/register").
		AssertJSONPath("client_id_metadata_document_supported", true)
	const callback = "https://desk.example/oauth/callback"
	register := func() string {
		t.Helper()
		res := a.guest.PostJSON(registrationPath, map[string]any{
			"redirect_uris":              []string{callback},
			"client_name":                "Desk",
			"grant_types":                []string{"authorization_code", "refresh_token"},
			"response_types":             []string{"code"},
			"token_endpoint_auth_method": "none",
			"scope":                      "company:read offline_access",
		}).AssertCreated().AssertHeader("Cache-Control", "no-store").AssertHeaderContains("Content-Type", "application/json").
			AssertJSONPath("token_endpoint_auth_method", "none").AssertJSONPath("redirect_uris.0", callback).
			AssertJSONPath("client_name", "Desk").AssertJSONMissingPath("client_secret").AssertJSONMissingPath("access_token")
		id := res.JSON[struct {
			ClientID string `json:"client_id"`
		}]().ClientID
		if id == "" {
			t.Fatal("missing client ID")
		}
		return id
	}
	id, other := register(), register()
	if id == other {
		t.Fatal("expected independent client registrations")
	}
	a.guest.AssertDatabaseEmpty("mcp_grants")
	a.params.Set("client_id", id)
	a.params.Set("redirect_uri", callback)
	for field, invalid := range map[string]string{"scope": "contacts:read", "redirect_uri": callback + "/other", "code_challenge_method": "plain"} {
		saved := a.params.Get(field)
		a.params.Set(field, invalid)
		a.web.Get("/oauth/authorize?" + a.params.Encode()).AssertBadRequest()
		a.params.Set(field, saved)
	}
	a.web.Get("/oauth/authorize?"+a.params.Encode()).AssertOK().AssertProp("unverified", true).AssertProp("clientId", id).AssertProp("callback", callback)
	wrong := a.exchange(t)
	wrong.Set("client_id", other)
	a.token(wrong).AssertBadRequest().AssertJSONMissingPath("access_token")
	pair := a.grant(t, "company:read offline_access")
	if pair.Access == "" || pair.Refresh == "" {
		t.Fatal("missing delegated token pair")
	}
	a.assertCatalog(t, pair.Access, []string{"get_company_context"})
	refresh := a.refresh(pair.Refresh)
	refresh.Set("client_id", other)
	a.token(refresh).AssertBadRequest().AssertJSONMissingPath("access_token")
	refresh.Set("client_id", id)
	next := a.token(refresh).AssertOK().JSON[delegatedPair]()
	if next.Refresh == "" || next.Refresh == pair.Refresh {
		t.Fatal("refresh did not rotate")
	}
	a.call(pair.Access, "get_company_context").AssertUnauthorized()
	revoke := url.Values{"client_id": {other}, "token": {next.Access}}
	a.guest.PostBody("/mcp/revoke", "application/x-www-form-urlencoded", []byte(revoke.Encode()))
	a.call(next.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
	revoke.Set("client_id", id)
	a.guest.PostBody("/mcp/revoke", "application/x-www-form-urlencoded", []byte(revoke.Encode())).AssertOK()
	a.call(next.Access, "get_company_context").AssertUnauthorized()
	refresh.Set("refresh_token", next.Refresh)
	a.token(refresh).AssertBadRequest()
}

func TestMCPDynamicRegistrationDefaultsToPublicAuthentication(t *testing.T) {
	c := tests.New(t)
	c.PostBody(registrationPath, "application/json; charset=utf-8", []byte(`{"client_name":"Local client","redirect_uris":["http://127.0.0.1:35918/oauth/callback"]}`)).
		AssertCreated().AssertJSONPath("token_endpoint_auth_method", "none").AssertJSONMissingPath("client_secret")
}

func TestMCPDynamicRegistrationRejectsInvalidMetadata(t *testing.T) {
	const jsonType = "application/json"
	const valid = `{"client_name":"Desktop","redirect_uris":["https://desk.example/callback"]}`
	for _, tc := range []struct {
		name, path, contentType, body, code string
		status                              int
	}{
		{"query", registrationPath + "?scope=company:read", jsonType, valid, "invalid_client_metadata", http.StatusBadRequest},
		{"media", registrationPath, "text/plain", valid, "invalid_client_metadata", http.StatusBadRequest},
		{"oversized", registrationPath, jsonType, valid + strings.Repeat(" ", 16<<10), "invalid_client_metadata", http.StatusRequestEntityTooLarge},
		{"malformed", registrationPath, jsonType, valid + "{}", "invalid_client_metadata", http.StatusBadRequest},
		{"redirect", registrationPath, jsonType, strings.Replace(valid, "https://", "http://", 1), "invalid_redirect_uri", http.StatusBadRequest},
		{"grant", registrationPath, jsonType, strings.Replace(valid, "{", `{"grant_types":["client_credentials"],`, 1), "invalid_client_metadata", http.StatusBadRequest},
		{"scope", registrationPath, jsonType, strings.Replace(valid, "{", `{"scope":"company:*",`, 1), "invalid_client_metadata", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c := tests.New(t)
			c.PostBody(tc.path, tc.contentType, []byte(tc.body)).AssertStatus(tc.status).AssertHeader("Cache-Control", "no-store").
				AssertJSONPath("error", tc.code).AssertJSONMissingPath("client_id").AssertDontSee("desk.example")
			c.AssertDatabaseEmpty("mcp_clients")
		})
	}
}

func TestMCPDynamicRegistrationLimitsAttemptsBeforeCreatingClients(t *testing.T) {
	c := tests.New(t)
	c.Freeze()
	for range 10 {
		c.PostJSON(registrationPath, map[string]string{"client_name": "Missing callback"}).AssertBadRequest()
	}
	c.PostJSON(registrationPath, map[string]any{"redirect_uris": []string{"https://desk.example/callback"}}).AssertTooManyRequests()
	c.AssertDatabaseEmpty("mcp_clients")
}

func TestMCPDynamicRegistrationHonorsTheStaticAllowlist(t *testing.T) {
	a := registeredAuthorization(t, "["+readerClient+"]")
	a.guest.Get("/.well-known/oauth-authorization-server").AssertOK().AssertJSONMissingPath("registration_endpoint").AssertJSONMissingPath("client_id_metadata_document_supported")
	a.guest.PostJSON(registrationPath, map[string]any{"redirect_uris": []string{"https://desk.example/callback"}, "client_name": "Desk"}).AssertNotFound()
}

func TestMCPDynamicRegistrationExpiresUnusedClients(t *testing.T) {
	a := startMCPAuthorization(t)
	const callback = "https://example.org/cb"
	register := func() string {
		return a.guest.PostJSON(registrationPath, map[string]any{"redirect_uris": []string{callback}, "token_endpoint_auth_method": "none"}).AssertCreated().JSON[struct {
			ID string `json:"client_id"`
		}]().ID
	}
	unused, linked := register(), register()
	a.guest.Travel(91 * 24 * time.Hour)
	recent := register()
	a.params.Set("client_id", linked)
	a.params.Set("redirect_uri", callback)
	pair := a.grant(t, "company:read")

	a.guest.Attempt(jobs.PurgeExpiredMCPAccess{}).AssertSucceeded()
	a.guest.AssertDatabaseMissing("mcp_clients", db.Values{"id": unused})
	a.guest.AssertDatabaseHas("mcp_clients", db.Values{"id": linked})
	a.guest.AssertDatabaseHas("mcp_clients", db.Values{"id": recent})
	a.call(pair.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
}
