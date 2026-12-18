package feature_test

import (
	"crypto/rand"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/webtest"
	"golang.org/x/oauth2"

	"app/database/factories"
	"app/mcpoauth"
	"app/models"
)

type mcpAuthorization struct {
	apiOwner
	resource string
	params   url.Values
	verifier string
}

func startMCPAuthorization(t *testing.T) mcpAuthorization {
	t.Helper()
	return startMCPAuthorizationFor(t, newAPIOwner(t))
}

func startMCPAuthorizationFor(t *testing.T, o apiOwner) mcpAuthorization {
	t.Helper()
	resource := o.guest.Get(mcpoauth.MetadataPath).AssertOK().JSON[struct {
		Resource string `json:"resource"`
	}]().Resource
	if u, err := url.Parse(resource); err != nil || u.Path != "/mcp" {
		t.Fatal(resource)
	}
	o.guest.Get("/.well-known/oauth-authorization-server").AssertOK().AssertJSONPath("code_challenge_methods_supported.0", "S256").
		AssertJSONPath("token_endpoint", resource+"/token").AssertJSONPath("revocation_endpoint", resource+"/revoke")
	v := oauth2.GenerateVerifier()
	return mcpAuthorization{o, resource, url.Values{"client_id": {mcpoauth.ClientID}, "redirect_uri": {mcpoauth.Callback}, "response_type": {"code"}, "resource": {resource}, "scope": {"company:read offline_access"}, "state": {rand.Text()}, "code_challenge": {oauth2.S256ChallengeFromVerifier(v)}, "code_challenge_method": {"S256"}}, v}
}

func (a mcpAuthorization) consent(t *testing.T, approve bool, companies ...map[string]any) url.Values {
	t.Helper()
	page := a.web.Get("/oauth/authorize?"+a.params.Encode()).AssertOK().AssertInertia("Auth/MCPConsent").AssertProp("offline", strings.Contains(a.params.Get("scope"), "offline_access"))
	nonce := page.Prop[string]("nonce")
	if len(companies) == 0 {
		companies = []map[string]any{{"account_id": a.account.ID, "scopes": strings.Fields(a.params.Get("scope"))}}
	}
	res := submit(t, asInertia(a.web), http.MethodPost, "/oauth/authorize", map[string]any{"nonce": nonce, "companies": companies, "approve": approve}).AssertStatus(409)
	u, err := url.Parse(res.Header.Get("X-Inertia-Location"))
	if err != nil || !strings.HasPrefix(u.String(), a.params.Get("redirect_uri")+"?") || u.Query().Get("state") != a.params.Get("state") {
		t.Fatal("wrong callback or state")
	}
	return u.Query()
}

func (a mcpAuthorization) exchange(t *testing.T, companies ...map[string]any) url.Values {
	t.Helper()
	code := a.consent(t, true, companies...).Get("code")
	if code == "" {
		t.Fatal("missing authorization code")
	}
	return url.Values{"client_id": {a.params.Get("client_id")}, "code": {code}, "grant_type": {"authorization_code"}, "redirect_uri": {a.params.Get("redirect_uri")}, "code_verifier": {a.verifier}, "resource": {a.resource}}
}

func (a mcpAuthorization) token(q url.Values) *webtest.Response {
	return a.guest.PostBody("/mcp/token", "application/x-www-form-urlencoded", []byte(q.Encode()))
}

func (a mcpAuthorization) call(token, name string) *webtest.Response {
	return a.guest.WithToken(token).WithHeader("Accept", "application/json, text/event-stream").PostBody("/mcp", "application/json", []byte(`{"jsonrpc":"2.0","method":"tools/call","id":1,"params":{"name":"`+name+`","arguments":{}}}`))
}

type delegatedPair struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
}

func TestMCPOAuthDelegatesOneCompanyAndRevokesReusedRefreshTokens(t *testing.T) {
	a := startMCPAuthorization(t)
	q := a.exchange(t)
	pair := a.token(q).AssertOK().AssertHeader("Cache-Control", "no-store").JSON[delegatedPair]()
	if pair.Access == "" || pair.Refresh == "" {
		t.Fatal("missing access or refresh token")
	}
	a.call(pair.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
	a.call(pair.Access, "create_contact").AssertJSONPath("error.code", -32602)
	a.guest.WithToken(pair.Access).Get("/api/user").AssertUnauthorized()
	a.call(accessToken(t, a.guest, issueCredential(t, a.web, "Other")), "get_company_context").AssertUnauthorized()
	refresh := a.refresh(pair.Refresh)
	next := a.token(refresh).AssertOK().JSON[delegatedPair]()
	if next.Refresh == "" || next.Refresh == pair.Refresh {
		t.Fatal("refresh did not rotate")
	}
	a.call(next.Access, "get_company_context").AssertOK()
	a.token(refresh).AssertBadRequest().AssertJSONPath("error", "invalid_grant")
	a.call(next.Access, "get_company_context").AssertUnauthorized()
	refresh.Set("refresh_token", next.Refresh)
	a.token(refresh).AssertBadRequest().AssertJSONPath("error", "invalid_grant")
}

func TestMCPOAuthRejectsChangedBindingsAndDeniedRequests(t *testing.T) {
	a := startMCPAuthorization(t)
	for k, v := range map[string]string{"code_challenge_method": "plain", "code_challenge": "", "resource": a.resource + "/other", "redirect_uri": mcpoauth.Callback + "/other", "client_id": "different", "scope": "mcp:write"} {
		original := a.params.Get(k)
		a.params.Set(k, v)
		a.web.Get("/oauth/authorize?" + a.params.Encode()).AssertBadRequest()
		a.params.Set(k, original)
	}
	if a.consent(t, false).Get("error") != "access_denied" {
		t.Fatal("missing denial")
	}
	a.web.AssertDatabaseCount("mcp_grants", 0)
}

func TestMCPOAuthCodeReplayRevokesOnlyTheCompromisedGrant(t *testing.T) {
	a := startMCPAuthorization(t)
	exchange := a.exchange(t)
	first := a.token(exchange).AssertOK().JSON[delegatedPair]()
	second := a.grant(t, "company:read offline_access")
	a.call(first.Access, "get_company_context").AssertOK()

	a.token(exchange).AssertBadRequest().AssertJSONPath("error", "invalid_grant").
		AssertJSONMissingPath("access_token").AssertJSONMissingPath("refresh_token")
	a.call(first.Access, "get_company_context").AssertUnauthorized()
	a.token(a.refresh(first.Refresh)).AssertBadRequest().AssertJSONPath("error", "invalid_grant")

	a.call(second.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
	rotated := a.token(a.refresh(second.Refresh)).AssertOK().JSON[delegatedPair]()
	a.call(rotated.Access, "get_company_context").AssertOK()
}

func TestMCPOAuthExplicitRevocation(t *testing.T) {
	a := startMCPAuthorization(t)
	pair := a.token(a.exchange(t)).AssertOK().JSON[delegatedPair]()
	revoke := url.Values{"token": {pair.Access}, "client_id": {mcpoauth.ClientID}}
	a.guest.PostBody("/mcp/revoke", "application/x-www-form-urlencoded", []byte(revoke.Encode())).AssertOK()
	a.call(pair.Access, "get_company_context").AssertUnauthorized()
	a.token(a.refresh(pair.Refresh)).AssertBadRequest().AssertJSONPath("error", "invalid_grant")
}

func TestMCPOAuthGrantTracksLivePermissionsAndCannotSurviveRejoining(t *testing.T) {
	a := startMCPAuthorization(t)
	a.account = memberOf(a.guest, a.user, models.RoleWrite, "Selected company")
	a.params.Set("scope", "company:read invoices:read contacts:read")
	pair := a.token(a.exchange(t)).AssertOK().JSON[delegatedPair]()
	if pair.Refresh != "" {
		t.Fatal("unexpected offline access")
	}
	a.call(pair.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
	a.call(pair.Access, "list_invoices").AssertOK().AssertJSONCount("result.structuredContent.invoices", 0)
	q := db.Table("memberships").WhereEq("account_id", a.account.ID).WhereEq("user_id", a.user.ID)
	if _, err := q.Update(a.guest.Context(), db.Values{"sections": `["expenses"]`}); err != nil {
		t.Fatal(err)
	}
	a.call(pair.Access, "list_invoices").AssertJSONPath("error.code", -32602).AssertJSONMissingPath("result")
	a.call(pair.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
	if _, err := q.Delete(a.guest.Context()); err != nil {
		t.Fatal(err)
	}
	a.call(pair.Access, "get_company_context").AssertUnauthorized()
	a.guest.AssertDatabaseCount("mcp_sessions", 0)
	a.guest.Create(factories.Invitation.For(&a.account).State(factories.Member(a.user, models.RoleWrite)))
	a.call(pair.Access, "get_company_context").AssertUnauthorized()
	fresh := a.grant(t, "company:read")
	a.call(fresh.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
}

func TestMCPOAuthRequiresCurrentConsentAndMembership(t *testing.T) {
	a := startMCPAuthorization(t)
	_, foreign := strangerWithAccount(a.guest.NewBrowser())
	path := "/oauth/authorize?" + a.params.Encode()
	nonce := a.web.Get(path).AssertOK().Prop[string]("nonce")
	decide := func(id int64) *webtest.Response {
		return submit(t, a.web, http.MethodPost, "/oauth/authorize", map[string]any{"nonce": nonce, "approve": true, "companies": []any{map[string]any{"account_id": id, "scopes": strings.Fields(a.params.Get("scope"))}}})
	}
	decide(foreign.ID).AssertForbidden()
	decide(a.account.ID).AssertForbidden()
	nonce = a.web.Get(path).AssertOK().Prop[string]("nonce")
	a.guest.TravelTo(date.Now(a.guest.Context()).Add(11 * time.Minute))
	decide(a.account.ID).AssertForbidden()
	a.guest.AssertDatabaseCount("mcp_grants", 0)
}

func TestMCPOAuthGrantExpiryAndChallengeReplay(t *testing.T) {
	a := startMCPAuthorization(t)
	q := a.exchange(t)
	pair := a.token(q).AssertOK().JSON[delegatedPair]()
	if a.consent(t, true).Get("error") != "invalid_request" {
		t.Fatal("a repeated challenge must be rejected")
	}
	a.guest.AssertDatabaseCount("mcp_grants", 1)
	a.guest.TravelTo(date.Now(a.guest.Context()).Add(31 * 24 * time.Hour))
	a.call(pair.Access, "get_company_context").AssertUnauthorized()
	a.token(a.refresh(pair.Refresh)).AssertBadRequest().AssertJSONPath("error", "invalid_grant")
}

func TestMCPOAuthExchangeEnforcesAuthorizationBindings(t *testing.T) {
	for _, tc := range []struct {
		name, field, value string
		status             int
		problem            string
	}{
		{"missing resource", "resource", "", http.StatusBadRequest, "invalid_target"},
		{"different resource", "resource", "https://other.example.test/mcp", http.StatusBadRequest, "invalid_target"},
		{"changed callback", "redirect_uri", mcpoauth.Callback + "/other", http.StatusBadRequest, "invalid_grant"},
		{"unknown client", "client_id", "different", http.StatusUnauthorized, "invalid_client"},
		{"wrong verifier", "code_verifier", oauth2.GenerateVerifier(), http.StatusBadRequest, "invalid_grant"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a := startMCPAuthorization(t)
			q := a.exchange(t)
			if tc.value == "" {
				q.Del(tc.field)
			} else {
				q.Set(tc.field, tc.value)
			}
			a.token(q).AssertStatus(tc.status).AssertJSONPath("error", tc.problem).
				AssertJSONMissingPath("access_token").AssertJSONMissingPath("refresh_token")
		})
	}
}
