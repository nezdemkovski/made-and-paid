package mcpserver

import (
	"context"
	"errors"
	"slices"

	mcpauth "github.com/modelcontextprotocol/go-sdk/auth"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

type catalogKey struct{}
type registration struct {
	company mcpscope.Company
	catalog map[string]map[int64]mcpscope.Company
}

type companyList struct {
	Companies []companyInfo `json:"companies"`
}
type companyInfo struct {
	ID      int64    `json:"company_id"`
	Name    string   `json:"name"`
	Country string   `json:"country"`
	Tools   []string `json:"tools"`
}
type companyInput[T any] struct {
	CompanyID int64 `json:"company_id" jsonschema:"ID from list_companies. Ask the user when the company is ambiguous."`
	Params    T     `json:"params" jsonschema:"Arguments for this company."`
}

func registerCompanyTools(ctx context.Context, server *mcp.Server, companies []mcpscope.Company) {
	catalog := map[string]map[int64]mcpscope.Company{}
	var choices []companyInfo
	for _, company := range companies {
		m := company.Membership
		scope := context.WithValue(ctx, catalogKey{}, registration{company, catalog})
		scoped := mcpscope.WithScopes(models.WithMembership(scope, m), company.Scopes)
		registerTools(actions.WithAccountCountry(scoped, company.Country), server)
		choices = append(choices, companyInfo{ID: m.AccountID, Name: company.Name, Country: company.Country, Tools: []string{}})
	}
	for i := range choices {
		for name, allowed := range catalog {
			if _, ok := allowed[choices[i].ID]; ok {
				choices[i].Tools = append(choices[i].Tools, name)
			}
		}
		slices.Sort(choices[i].Tools)
	}
	mcp.AddTool(server, &mcp.Tool{Name: string(mcpscope.ListCompanies), Description: "List connected companies and available tools for each. Use the matching company_id on every call. Ask which company if uncertain.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}}, func(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, companyList, error) {
		return nil, companyList{choices}, nil
	})
}

func addCompanyTool[In, Out any](server *mcp.Server, reg registration, tool *mcp.Tool, run mcp.ToolHandlerFor[In, Out]) {
	allowed := reg.catalog[tool.Name]
	if allowed == nil {
		allowed = map[int64]mcpscope.Company{}
		reg.catalog[tool.Name] = allowed
	}
	allowed[reg.company.Membership.AccountID] = reg.company
	if len(allowed) > 1 {
		return
	}
	mcp.AddTool(server, tool, func(ctx context.Context, req *mcp.CallToolRequest, in companyInput[In]) (*mcp.CallToolResult, Out, error) {
		var zero Out
		company, ok := allowed[in.CompanyID]
		if !ok {
			return nil, zero, errors.New("Tool unavailable for this company. Check list_companies.")
		}
		scoped, err := actions.EnterAccountAs(mcpscope.WithScopes(ctx, company.Scopes), company.Membership, models.CurrentUser(ctx))
		if err != nil || actions.CountAPIRequest(scoped, in.CompanyID) != nil {
			return nil, zero, errors.New("Unable to open company")
		}
		if mcpscope.Writes(company.Scopes) {
			scoped = actions.WithMCPWriteGrant(scoped, mcpauth.TokenInfoFromContext(ctx).Extra["grant"].(string))
		}
		return run(scoped, req, in.Params)
	})
}
