package feature_test

import (
	"net/http"
	"testing"
	"time"

	"app/models"
)

func TestMCPCompaniesKeepPermissionsAndActivitySeparate(t *testing.T) {
	a := startMCPAuthorization(t)
	other := memberOf(a.guest, a.user, models.RoleWrite, "Second company")
	a.params.Set("scope", "company:read contacts:write offline_access")
	exchange := a.exchange(t,
		map[string]any{"account_id": a.account.ID, "scopes": []string{"company:read", "contacts:write", "offline_access"}},
		map[string]any{"account_id": other.ID, "scopes": []string{"company:read", "offline_access"}},
	)
	pair := a.token(exchange).AssertOK().JSON[delegatedPair]()
	a.assertCatalog(t, pair.Access, []string{"list_companies", "get_company_context", "create_contact", "update_contact"})
	a.call(pair.Access, "list_companies").AssertOK().AssertJSONPath("result.structuredContent.companies.1.name", other.Name)
	args := func(id int64, params map[string]any) map[string]any {
		return map[string]any{"company_id": id, "params": params}
	}
	read := func(id int64) map[string]any { return args(id, map[string]any{}) }
	a.invoke(t, pair.Access, "get_company_context", read(other.ID)).AssertOK().AssertJSONPath("result.structuredContent.name", other.Name)
	proposal := map[string]any{"request_id": "new-contact", "input": map[string]any{"name": "Orion", "country": "CZ"}}
	a.invoke(t, pair.Access, "create_contact", args(other.ID, proposal)).AssertOK().AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "Tool unavailable for this company. Check list_companies.")
	a.guest.AssertDatabaseEmpty("mcp_requests")
	a.guest.AssertDatabaseMissing("contacts", map[string]any{"name": "Orion"})
	a.invoke(t, pair.Access, "create_contact", args(a.account.ID, proposal)).AssertOK()
	a.guest.AssertDatabaseCount("mcp_requests", 1)
	const path = "/settings/user/connected-apps"
	page := asInertia(a.web).Get(path).AssertOK().AssertPropCount("connections", 2)

	for _, c := range page.Prop[[]map[string]any]("connections") {
		op := c["activity"].([]any)[0].(map[string]any)["operation"]
		if c["company"] == a.account.Name {
			if op != "create_contact" {
				t.Fatal("missing contact activity")
			}
			submit(t, a.web, http.MethodDelete, path+"/"+c["id"].(string), nil).AssertRedirect(path)
		} else if op != "get_company_context" {
			t.Fatal("unexpected company activity")
		}
	}
	a.guest.AssertDatabaseEmpty("mcp_requests")
	check := func(token string) {
		a.assertCatalog(t, token, []string{"list_companies", "get_company_context"})
		a.invoke(t, token, "get_company_context", read(a.account.ID)).AssertOK().AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "Tool unavailable for this company. Check list_companies.")
		a.call(token, "get_company_context").AssertOK().AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", `validating "arguments": validating root: required: missing properties: ["company_id" "params"]`)
		a.invoke(t, token, "get_company_context", read(other.ID)).AssertOK().AssertJSONPath("result.structuredContent.name", other.Name)
	}
	check(pair.Access)
	check(a.token(a.refresh(pair.Refresh)).AssertOK().JSON[delegatedPair]().Access)
}

func TestMCPCompaniesApplyCountryRoleAndExpiryIndependently(t *testing.T) {
	a := startMCPAuthorization(t)
	other := memberOf(a.guest, a.user, models.RoleRead, "North")
	companyIn(t, a.web, a.account, "CZ")
	companyIn(t, a.web, other, "DE")
	a.params.Set("scope", "company:read taxes:read contacts:write offline_access")
	exchange := a.exchange(t,
		map[string]any{"account_id": a.account.ID, "scopes": []string{"company:read", "taxes:read", "contacts:write"}},
		map[string]any{"account_id": other.ID, "scopes": []string{"company:read", "taxes:read", "contacts:write", "offline_access"}},
	)
	pair := a.token(exchange).AssertOK().JSON[delegatedPair]()
	a.assertCatalog(t, pair.Access, []string{"list_companies", "get_company_context", "get_vat_threshold", "get_vat_summary", "get_income_tax_estimate", "create_contact", "update_contact"})
	a.call(pair.Access, "list_companies").AssertOK().AssertJSONPath("result.structuredContent.companies.1.tools", []string{"get_company_context"})
	a.invoke(t, pair.Access, "get_vat_threshold", map[string]any{"company_id": other.ID, "params": map[string]any{"year": 2026}}).AssertOK().AssertJSONPath("result.isError", true).AssertJSONPath("result.content.0.text", "Tool unavailable for this company. Check list_companies.")
	a.guest.Travel(16 * time.Minute)
	refreshed := a.token(a.refresh(pair.Refresh)).AssertOK().JSON[delegatedPair]()
	a.assertCatalog(t, refreshed.Access, []string{"list_companies", "get_company_context"})
	a.call(refreshed.Access, "list_companies").AssertOK().AssertJSONPath("result.structuredContent.companies.0.name", other.Name).AssertJSONMissingPath("result.structuredContent.companies.1")
}
