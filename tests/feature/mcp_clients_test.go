package feature_test

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
	"golang.org/x/crypto/bcrypt"

	"app/database/factories"
	"app/mcpoauth"
	"app/mcpoauth/clients"
	"app/models"
	"app/tests"
)

const readerClient = `{"client_id":"reader","name":"Reading app","redirect_uris":["https://reader.example/return"],"scopes":["company:read","offline_access"]}`

func registeredAuthorization(t *testing.T, registrations string) mcpAuthorization {
	t.Helper()
	client := tests.New(t, laraveltest.Env(map[string]string{"MCP_CLIENTS": registrations}))
	user := client.Create(factories.User)
	account := memberOf(client, user, models.RoleOwner, "Books")
	a := startMCPAuthorizationFor(t, apiOwner{guest: client, web: client.ActingAs(&user), user: user, account: account})
	a.params.Set("client_id", "reader")
	a.params.Set("redirect_uri", "https://reader.example/return")
	a.params.Set("prompt", "consent")
	return a
}

func TestMCPRegisteredClientChecksIdentityRedirectAndPermissions(t *testing.T) {
	a := registeredAuthorization(t, "["+readerClient+"]")
	a.guest.Get("/.well-known/oauth-authorization-server").AssertOK().AssertJSONCount("scopes_supported", 2).AssertJSONCount("token_endpoint_auth_methods_supported", 1).AssertJSONPath("token_endpoint_auth_methods_supported.0", "none").AssertDontSee("reader.example")
	a.guest.Get(mcpoauth.MetadataPath).AssertOK().AssertJSONCount("scopes_supported", 1).AssertJSONPath("scopes_supported.0", "company:read")
	for key, value := range map[string]string{"client_id": mcpoauth.ClientID, "scope": "company:read invoices:read", "redirect_uri": "https://reader.example/return/", "prompt": "none"} {
		saved := a.params.Get(key)
		a.params.Set(key, value)
		a.web.Get("/oauth/authorize?" + a.params.Encode()).AssertBadRequest()
		a.params.Set(key, saved)
	}
	a.web.Get("/oauth/authorize?"+a.params.Encode()).AssertOK().AssertProp("clientName", "Reading app").AssertProp("callback", "https://reader.example/return")
	pair := a.token(a.exchange(t)).AssertOK().JSON[delegatedPair]()
	a.assertCatalog(t, pair.Access, []string{"get_company_context"})
}

func TestMCPConfidentialClientRequiresBasicAuthForExchangeRefreshAndRevocation(t *testing.T) {
	secret := rand.Text()
	hash, err := bcrypt.GenerateFromPassword([]byte(secret), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	a := registeredAuthorization(t, fmt.Sprintf(`[%s,{"client_id":"private","name":"Private app","redirect_uris":["https://private.example/callback"],"scopes":["company:read","offline_access"],"secret_hash":%q}]`, readerClient, hash))
	a.params.Set("client_id", "private")
	a.params.Set("redirect_uri", "https://private.example/callback")
	a.guest.Get("/.well-known/oauth-authorization-server").AssertOK().AssertJSONCount("token_endpoint_auth_methods_supported", 2).AssertJSONPath("token_endpoint_auth_methods_supported.0", "client_secret_basic").AssertDontSee(string(hash))
	a.web.Get("/oauth/authorize?"+a.params.Encode()).AssertOK().AssertProp("clientName", "Private app").AssertDontSee(string(hash))
	q := a.exchange(t)
	post := func(path, password string, form url.Values) *webtest.Response {
		return a.guest.WithHeader("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte("private:"+password))).PostBody(path, "application/x-www-form-urlencoded", []byte(form.Encode()))
	}
	a.token(q).AssertJSONPath("error", "invalid_client").AssertJSONMissingPath("access_token")
	q.Set("client_secret", secret)
	a.token(q).AssertJSONPath("error", "invalid_client").AssertDontSee(secret)
	q.Del("client_secret")
	q.Del("client_id")
	post("/mcp/token", rand.Text(), q).AssertUnauthorized().AssertJSONPath("error", "invalid_client")
	pair := post("/mcp/token", secret, q).AssertOK().AssertHeader("Cache-Control", "no-store").JSON[delegatedPair]()
	a.call(pair.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
	ctx := a.guest.Context()
	sessions, err := db.Table("mcp_sessions").Pluck[string](ctx, "payload")
	if err != nil || len(sessions) == 0 {
		t.Fatal("missing encrypted OAuth sessions", err)
	}
	for _, payload := range sessions {
		raw, err := crypt.DecryptString(ctx, payload)
		if err != nil || strings.Contains(raw, string(hash)) || strings.Contains(raw, secret) {
			t.Fatal("unexpected OAuth credentials in persisted session")
		}
	}
	refresh := url.Values{"client_id": {"private"}, "grant_type": {"refresh_token"}, "refresh_token": {pair.Refresh}, "resource": {a.resource}}
	a.token(refresh).AssertJSONPath("error", "invalid_client").AssertJSONMissingPath("access_token")
	refresh.Del("client_id")
	next := post("/mcp/token", secret, refresh).AssertOK().JSON[delegatedPair]()
	revoke := url.Values{"token": {next.Access}, "client_id": {"private"}}
	a.guest.PostBody("/mcp/revoke", "application/x-www-form-urlencoded", []byte(revoke.Encode())).AssertJSONPath("error", "invalid_client")
	a.call(next.Access, "get_company_context").AssertOK()
	revoke.Del("client_id")
	post("/mcp/revoke", secret, revoke).AssertOK()
	a.call(next.Access, "get_company_context").AssertUnauthorized()
}

func TestMCPRestrictedClientCannotUseOldAccessOrRefreshTokens(t *testing.T) {
	a := registeredAuthorization(t, "["+readerClient+"]")
	pair := a.token(a.exchange(t)).AssertOK().JSON[delegatedPair]()
	ctx := a.guest.Context()
	for _, raw := range []string{strings.Replace(readerClient, "company:read", "contacts:read", 1), strings.Replace(readerClient, "reader", "other", 1)} {
		registry, err := clients.Parse("[" + raw + "]")
		if err != nil {
			t.Fatal(err)
		}
		server := mcpoauth.New(config.From(ctx).App, registry)
		protected := server.Protect(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { t.Fatal("accepted a token from a disabled client or scope") }))
		request := httptest.NewRequestWithContext(ctx, http.MethodPost, "/mcp", nil)
		request.Header.Set("Authorization", "Bearer "+pair.Access)
		response := httptest.NewRecorder()
		protected.ServeHTTP(response, request)
		if response.Code != http.StatusUnauthorized {
			t.Fatal(response.Code)
		}
		refresh := url.Values{"client_id": {"reader"}, "grant_type": {"refresh_token"}, "refresh_token": {pair.Refresh}, "resource": {a.resource}}
		request = httptest.NewRequestWithContext(ctx, http.MethodPost, "/mcp/token", strings.NewReader(refresh.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response = httptest.NewRecorder()
		server.Token(response, request)
		if response.Code != http.StatusBadRequest && response.Code != http.StatusUnauthorized {
			t.Fatal(response.Code)
		}
	}
}

func TestMCPRegisteredClientsCannotExchangeOrRevokeEachOthersTokens(t *testing.T) {
	other := strings.Replace(readerClient, `"reader"`, `"other"`, 1)
	a := registeredAuthorization(t, "["+readerClient+","+other+"]")
	q := a.exchange(t)
	q.Set("client_id", "other")
	a.token(q).AssertBadRequest().AssertJSONMissingPath("access_token")
	pair := a.grant(t, "company:read offline_access")
	refresh := a.refresh(pair.Refresh)
	refresh.Set("client_id", "other")
	a.token(refresh).AssertBadRequest().AssertJSONMissingPath("access_token")
	revoke := url.Values{"client_id": {"other"}, "token": {pair.Access}}
	a.guest.PostBody("/mcp/revoke", "application/x-www-form-urlencoded", []byte(revoke.Encode()))
	a.call(pair.Access, "get_company_context").AssertOK()
}

func TestMCPRolloutLeavesMachineCredentialsAvailable(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("enabled=%t", enabled), func(t *testing.T) {
			env := map[string]string{}
			if !enabled {
				env["MCP_ENABLED"] = "false"
			}
			c := tests.New(t, laraveltest.Env(env)).WithoutRedirects()
			user := c.Create(factories.User)
			memberOf(c, user, models.RoleOwner, "Moje firma")
			if res := c.PostJSON("/api/oauth/token", map[string]any{}); res.Status == http.StatusNotFound {
				t.Fatal("the REST token endpoint is missing")
			}
			for _, res := range []*webtest.Response{
				c.Get("/.well-known/oauth-authorization-server"),
				c.Get("/.well-known/oauth-protected-resource/mcp"),
				c.PostJSON("/mcp/register", map[string]any{}),
				c.PostJSON("/mcp/token", map[string]any{}),
				c.PostJSON("/mcp/revoke", map[string]any{}),
				c.PostJSON("/mcp", map[string]any{}),
				c.ActingAs(&user).Get("/oauth/authorize"),
				c.ActingAs(&user).Get("/settings/user/connected-apps"),
			} {
				if got := res.Status == http.StatusNotFound; got == enabled {
					t.Errorf("%s answered %d with MCP enabled %t", res.Request.URL.Path, res.Status, enabled)
				}
			}
		})
	}
}
