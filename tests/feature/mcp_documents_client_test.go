package feature_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"app/services"
)

const documentID = "https://chatgpt.com/oauth/client.json"
const documentCallback = "https://chatgpt.com/connector_platform_oauth_redirect"
const assistantDocument = `{"client_id":"https://chatgpt.com/oauth/client.json","client_name":"ChatGPT","redirect_uris":["https://chatgpt.com/connector_platform_oauth_redirect"],"token_endpoint_auth_method":"private_key_jwt","token_endpoint_auth_methods_supported":["none","private_key_jwt"],"grant_types":["authorization_code","refresh_token","urn:ietf:params:oauth:grant-type:jwt-bearer"],"response_types":["code"]}`

func TestMCPDocumentIdentityFollowsConsentAndRefresh(t *testing.T) {
	a := startMCPAuthorization(t)
	a.params.Set("client_id", documentID)
	a.params.Set("redirect_uri", documentCallback)
	calls := 0
	services.From(a.guest.Context()).FetchClientMetadata = func(ctx context.Context, id string) ([]byte, error) {
		calls++
		if id != documentID {
			return nil, fmt.Errorf("unexpected document")
		}
		return []byte(assistantDocument), nil
	}
	a.web.Get("/oauth/authorize?"+a.params.Encode()).AssertOK().AssertProp("clientId", documentID).AssertProp("unverified", true).AssertProp("clientName", "ChatGPT")
	pair := a.grant(t, "company:read contacts:write offline_access")
	if calls != 2 {
		t.Fatalf("expected one metadata lookup per consent, got %d", calls)
	}
	a.call(pair.Access, "get_company_context").AssertJSONPath("result.structuredContent.name", a.account.Name)
	a.web.Get("/settings/user/connected-apps").AssertOK().AssertProp("connections.0.client_name", "ChatGPT · chatgpt.com")
	draft := mcpResult(a.invoke(t, pair.Access, "create_contact", map[string]any{"request_id": "review", "input": map[string]any{"name": "Orion", "country": "CZ"}}))
	path := "/mcp/approvals/" + itoa(draft.ApprovalID)
	a.web.Get(path).AssertOK().AssertProp("approval.client_name", "ChatGPT · chatgpt.com")
	submit(t, a.web, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)
	q := a.refresh(pair.Refresh)
	q.Set("client_id", documentID)
	next := a.token(q).AssertOK().JSON[delegatedPair]()
	a.call(next.Access, "get_company_context").AssertOK()
	a.guest.PostBody("/mcp/revoke", "application/x-www-form-urlencoded", []byte(url.Values{"client_id": {documentID}, "token": {next.Access}}.Encode())).AssertOK()
	a.call(next.Access, "get_company_context").AssertUnauthorized()
	if calls != 2 {
		t.Fatal("unexpected network request outside consent")
	}
}

func TestMCPDocumentIdentityRequiresMatchingPublicMetadata(t *testing.T) {
	a := startMCPAuthorization(t)
	a.params.Set("client_id", documentID)
	a.params.Set("redirect_uri", documentCallback)
	doc := ""
	calls := 0
	services.From(a.guest.Context()).FetchClientMetadata = func(ctx context.Context, id string) ([]byte, error) { calls++; return []byte(doc), nil }
	for _, bad := range []string{"null", strings.Replace(assistantDocument, documentID, "https://other.example/app", 1), strings.Replace(assistantDocument, documentCallback, documentCallback+"/extra", 1), strings.Replace(assistantDocument, `"none",`, "", 1)} {
		doc = bad
		a.web.Get("/oauth/authorize?" + a.params.Encode()).AssertBadRequest()
	}
	if calls != 4 {
		t.Fatalf("unexpected fetch count %d", calls)
	}
	doc = assistantDocument
	for _, id := range []string{"https://localhost/client", "https://127.0.0.1/app", "https://app.example:8080/client", "https://app.example/metadata?q=1"} {
		a.params.Set("client_id", id)
		a.web.Get("/oauth/authorize?" + a.params.Encode()).AssertBadRequest()
	}
	if calls != 4 {
		t.Fatal("attempted lookup for an unsupported client ID")
	}
	a.guest.AssertDatabaseEmpty("mcp_grants")
}

func TestMCPDocumentIdentityMismatchRevokesExistingAccess(t *testing.T) {
	a := startMCPAuthorization(t)
	a.params.Set("client_id", documentID)
	a.params.Set("redirect_uri", documentCallback)
	doc := assistantDocument
	services.From(a.guest.Context()).FetchClientMetadata = func(ctx context.Context, id string) ([]byte, error) {
		if doc == "" {
			return nil, fmt.Errorf("offline")
		}
		return []byte(doc), nil
	}
	pair := a.grant(t, "company:read offline_access")
	path := "/oauth/authorize?" + a.params.Encode()
	doc = ""
	a.web.Get(path).AssertBadRequest()
	a.call(pair.Access, "get_company_context").AssertJSONPath("result.structuredContent.name", a.account.Name)
	doc = strings.Replace(assistantDocument, documentID, "https://other.example/app", 1)
	a.web.Get(path).AssertBadRequest()
	a.call(pair.Access, "get_company_context").AssertUnauthorized()
	q := a.refresh(pair.Refresh)
	q.Set("client_id", documentID)
	a.token(q).AssertUnauthorized().AssertJSONPath("error", "invalid_client").AssertJSONMissingPath("access_token")
}
