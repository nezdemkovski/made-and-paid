package feature_test

import (
	"net/http"
	"testing"
	"time"

	"go.laravel.com/db"

	"app/actions"
	"app/jobs"
	"app/mcpoauth"
	"app/models"
)

func TestConnectedAppsRevokesOneCompanyAndLeavesOthersAndAPICredentialsIntact(t *testing.T) {
	a := startMCPAuthorization(t)
	api := accessToken(t, a.guest, issueCredential(t, a.web, "Store"))
	first := a.grant(t, "company:read offline_access")
	const path = "/settings/user/connected-apps"
	page := asInertia(a.web).Get(path).AssertOK().AssertInertia("User/ConnectedApps").
		AssertProp("connections.0.company", a.account.Name).
		AssertProp("connections.0.client", mcpoauth.ClientID).
		AssertProp("connections.0.client_name", "MCP Inspector").
		AssertProp("connections.0.scopes", []string{"company:read", "offline_access"}).
		AssertProp("connections.0.last_used_at", nil)
	id := page.Prop[string]("connections.0.id")
	if id == "" || page.Prop[string]("connections.0.created_at") == "" || page.Prop[string]("connections.0.expires_at") == "" {
		t.Fatal("incomplete connection details")
	}
	a.guest.AssertDatabaseHas("user_events", db.Values{"user_id": a.user.ID, "kind": actions.MCPAppConnected, "detail": mcpoauth.ClientID})

	target := path + "/" + id
	other, _ := strangerWithAccount(a.guest.NewBrowser())
	asInertia(other).Get(path).AssertOK().AssertProp("connections", []any{})
	submit(t, other, http.MethodDelete, target, nil).AssertNotFound()
	a.call(first.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
	if asInertia(a.web).Get(path).Prop[string]("connections.0.last_used_at") == "" {
		t.Fatal("missing last use")
	}

	a.account = memberOf(a.guest, a.user, models.RoleRead, "Client")
	second := a.grant(t, "company:read")
	if len(asInertia(a.web).Get(path).Prop[[]map[string]any]("connections")) != 2 {
		t.Fatal("missing connection from a different company")
	}
	submit(t, a.web, http.MethodDelete, target, nil).AssertRedirect(path).AssertFlash("toast.code", "MCP_APP_DISCONNECTED")
	a.guest.AssertDatabaseHas("user_events", db.Values{"user_id": a.user.ID, "kind": actions.MCPAppDisconnected, "detail": mcpoauth.ClientID})
	a.guest.AssertDatabaseMissing("mcp_sessions", db.Values{"grant_id": page.Prop[string]("connections.0.grant_id")})
	a.call(first.Access, "get_company_context").AssertUnauthorized()
	a.token(a.refresh(first.Refresh)).AssertBadRequest().AssertJSONPath("error", "invalid_grant")
	a.call(second.Access, "get_company_context").AssertOK().AssertJSONPath("result.structuredContent.name", a.account.Name)
	a.guest.WithToken(api).Get("/api/user").AssertOK()
	submit(t, a.web, http.MethodDelete, target, nil).AssertNotFound()
	asInertia(a.web).Get(path).AssertProp("connections.0.company", a.account.Name).AssertPropMissing("connections.1")
}

func TestConnectedAppsHidesUnusedCodesRevokedFamiliesAndExpiredGrants(t *testing.T) {
	a := startMCPAuthorization(t)
	const path = "/settings/user/connected-apps"
	a.exchange(t)
	asInertia(a.web).Get(path).AssertProp("connections", []any{})
	pair := a.grant(t, "company:read offline_access")
	q := a.refresh(pair.Refresh)
	a.token(q).AssertOK()
	a.token(q).AssertBadRequest()
	asInertia(a.web).Get(path).AssertProp("connections", []any{})
	a.grant(t, "company:read")
	asInertia(a.web).Get(path).AssertProp("connections.0.company", a.account.Name)
	a.guest.Travel(16 * time.Minute)
	asInertia(a.web).Get(path).AssertProp("connections", []any{})
}

func TestExpiredMCPReviewsAreClearedWithoutForgettingCompletedRequests(t *testing.T) {
	a := startMCPAuthorization(t)
	pair := a.grant(t, "mail:send offline_access")
	short := a.grant(t, "company:read")
	input := pendingEmailInput(t, a)
	propose := func(id string) actions.MCPResult {
		return mcpResult(a.invoke(t, pair.Access, "send_document_email", map[string]any{"request_id": id, "input": input}).AssertJSONMissingPath("result.isError"))
	}
	complete := propose("first")
	path := "/mcp/approvals/" + itoa(complete.ApprovalID)
	submit(t, a.web, http.MethodPatch, path, map[string]any{"approve": true}).AssertRedirect(path)
	created := propose("first")
	pending := propose("second")
	a.guest.Attempt(jobs.PurgeExpiredMCPAccess{}).AssertSucceeded()
	a.web.Get("/mcp/approvals/" + itoa(pending.ApprovalID)).AssertOK()
	a.guest.Travel(11 * time.Minute)
	a.guest.Attempt(jobs.PurgeExpiredMCPAccess{}).AssertSucceeded()
	a.guest.AssertDatabaseHas("mcp_requests", db.Values{"id": pending.ApprovalID, "review": nil})
	if created.ID == 0 || propose("first").ID != created.ID {
		t.Fatal("lost the original result")
	}
	a.guest.Travel(6 * time.Minute)
	a.guest.Attempt(jobs.PurgeExpiredMCPAccess{}).AssertSucceeded()
	a.guest.AssertDatabaseCount("mcp_grants", 1)
	a.call(short.Access, "get_company_context").AssertUnauthorized()
	a.token(a.refresh(pair.Refresh)).AssertOK()
	a.guest.Travel(31 * 24 * time.Hour)
	a.guest.Attempt(jobs.PurgeExpiredMCPAccess{}).AssertSucceeded()
	for _, table := range []string{"mcp_grants", "mcp_sessions", "mcp_challenges", "mcp_requests"} {
		a.guest.AssertDatabaseEmpty(table)
	}
}

func TestConnectedAppCanOnlyLoseScopesAcrossRefresh(t *testing.T) {
	a := startMCPAuthorization(t)
	pair := a.grant(t, "company:read contacts:write mail:send offline_access")
	const path = "/settings/user/connected-apps"
	for range 12 {
		a.call(pair.Access, "get_company_context").AssertOK()
	}
	page := asInertia(a.web).Get(path).AssertOK()
	target := path + "/" + page.Prop[string]("connections.0.id")
	if len(page.Prop[[]any]("connections.0.activity")) != 10 {
		t.Fatal("expected ten recent calls")
	}
	page.AssertProp("connections.0.activity.0.operation", "get_company_context").AssertProp("connections.0.activity.0.success", true)
	other, _ := strangerWithAccount(a.guest.NewBrowser())
	body := map[string]any{"scopes": []string{"company:read", "offline_access"}}
	submit(t, other, http.MethodPatch, target, body).AssertNotFound()
	draft := a.invoke(t, pair.Access, "send_document_email", map[string]any{"request_id": "before", "input": pendingEmailInput(t, a)})
	review := mcpResult(draft)
	if review.ApprovalID == 0 {
		t.Fatal("expected approval")
	}
	submit(t, a.web, http.MethodPatch, target, body).AssertRedirect(path)
	a.call(pair.Access, "create_contact").AssertJSONPath("error.code", -32602)
	a.call(pair.Access, "get_company_context").AssertJSONPath("result.structuredContent.name", a.account.Name)
	a.guest.AssertDatabaseHas("user_events", db.Values{"user_id": a.user.ID, "kind": actions.MCPAccessRestricted, "detail": mcpoauth.ClientID})
	a.guest.AssertDatabaseMissing("mcp_requests", db.Values{"id": review.ApprovalID})
	next := a.token(a.refresh(pair.Refresh)).AssertOK().JSON[delegatedPair]()
	a.call(next.Access, "create_contact").AssertJSONPath("error.code", -32602)
	a.call(next.Access, "get_company_context").AssertJSONPath("result.structuredContent.name", a.account.Name)
	submit(t, a.web, http.MethodPatch, target, map[string]any{"scopes": []string{"company:read", "contacts:write"}}).AssertInvalid("scopes")
	a.call(next.Access, "create_contact").AssertJSONPath("error.code", -32602)
	submit(t, a.web, http.MethodPatch, target, map[string]any{"scopes": []string{"company:read"}}).AssertRedirect(path)
	a.token(a.refresh(next.Refresh)).AssertBadRequest()
}

func TestCompanyOwnerCanDisconnectAllAssistantsWithoutRevivingTokens(t *testing.T) {
	a := startMCPAuthorization(t)
	pair := a.grant(t, "company:read offline_access")
	target := "/settings/assistant-access/" + itoa(a.account.ID)
	reader, readerToken := mcpMember(t, a.apiOwner, models.RoleRead, models.SectionInvoices)
	submit(t, reader, http.MethodPatch, target, map[string]any{"enabled": false}).AssertNotFound()
	mcpRequest(t, readerToken, "tools/list", map[string]any{}).AssertOK()
	other, _ := strangerWithAccount(a.guest.NewBrowser())
	off := map[string]any{"enabled": false}
	submit(t, other, http.MethodPatch, target, off).AssertNotFound()
	a.call(pair.Access, "get_company_context").AssertOK()
	submit(t, a.web, http.MethodPatch, target, map[string]any{}).AssertInvalid("enabled")
	a.call(pair.Access, "get_company_context").AssertOK()
	submit(t, a.web, http.MethodPatch, target, off).AssertRedirect("/settings/members")
	mcpRequest(t, readerToken, "tools/list", map[string]any{}).AssertUnauthorized()
	a.guest.AssertDatabaseHas("user_events", db.Values{"user_id": a.user.ID, "kind": actions.MCPCompanyDisabled, "detail": a.account.Name})
	a.call(pair.Access, "get_company_context").AssertUnauthorized()
	a.token(a.refresh(pair.Refresh)).AssertBadRequest()
	a.web.Get("/oauth/authorize?"+a.params.Encode()).AssertOK().AssertProp("companies", []any{})
	submit(t, a.web, http.MethodPatch, target, map[string]any{"enabled": true}).AssertRedirect("/settings/members")
	a.call(pair.Access, "get_company_context").AssertUnauthorized()
	a.grant(t, "company:read")
}

func TestAssistantConsentCannotAddUnrequestedPermissions(t *testing.T) {
	a := startMCPAuthorization(t)
	for _, scopes := range [][]string{{"contacts:write"}, {"offline_access"}, {"company:read", "company:read"}, {}} {
		nonce := a.web.Get("/oauth/authorize?" + a.params.Encode()).AssertOK().Prop[string]("nonce")
		submit(t, a.web, http.MethodPost, "/oauth/authorize", map[string]any{"nonce": nonce, "approve": true, "companies": []any{map[string]any{"account_id": a.account.ID, "scopes": scopes}}}).AssertInvalid("scopes")
	}
	a.guest.AssertDatabaseEmpty("mcp_grants")
}

func TestAssistantConsentNeedsADecisionAndACompanyToApprove(t *testing.T) {
	a := startMCPAuthorization(t)
	nonce := a.web.Get("/oauth/authorize?" + a.params.Encode()).AssertOK().Prop[string]("nonce")
	submit(t, a.web, http.MethodPost, "/oauth/authorize", map[string]any{"nonce": nonce}).AssertInvalid("approve")
	submit(t, a.web, http.MethodPost, "/oauth/authorize", map[string]any{"nonce": nonce, "approve": true, "companies": []any{}}).AssertInvalid("companies")
	a.guest.AssertDatabaseEmpty("mcp_grants")
	a.grant(t, "company:read")
}

func pendingEmailInput(t *testing.T, a mcpAuthorization) map[string]any {
	t.Helper()
	invoice := issue(t, a.web, invoiceForm(asseco(t, a.web).ID, nil))
	return map[string]any{"invoice_id": invoice.ID, "to": "buyer@example.com", "subject": "Services", "body": "Your invoice", "attach_pdf": false}
}

func TestApprovalOnlyGrantKeepsReadsWithoutInheritingDirectWrites(t *testing.T) {
	a := startMCPAuthorization(t)
	pair := a.grant(t, "company:read contacts:write offline_access")
	if _, err := db.Table("mcp_grant_companies").WhereEq("direct_writes", true).Update(a.guest.Context(), db.Values{"direct_writes": false}); err != nil {
		t.Fatal(err)
	}
	a.call(pair.Access, "get_company_context").AssertJSONPath("result.structuredContent.name", a.account.Name)
	a.invoke(t, pair.Access, "create_contact", map[string]any{"request_id": "old", "input": map[string]any{"name": "North", "country": "CZ"}}).AssertJSONPath("error.code", -32602)
	a.web.Get("/settings/user/connected-apps").AssertProp("connections.0.scopes", []string{"company:read", "offline_access"})
	a.guest.AssertDatabaseEmpty("contacts")
}
