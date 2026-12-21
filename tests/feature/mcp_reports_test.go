package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestMCPReportFiguresUseTheCompanyLedgerAndLeaveSettingsUntouched(t *testing.T) {
	s := newInvoicesAPI(t)
	becomeVatPayer(t, s.web)
	invoice := s.create(t, map[string]any{"tags": []string{"Maintenance"}, "lines": []any{line("Support", "1", "100", "21")}})
	s.api.PostJSON(s.on(invoice.ID, "/payments"), map[string]any{"amount": "121"}).AssertCreated()
	other, _ := strangerWithAccount(s.guest.NewBrowser())
	sell(t, other, asseco(t, other).ID, "2026-11-02", "9999", nil)
	_, reader := mcpMember(t, s.apiOwner, models.RoleRead, models.SectionReports)
	year := map[string]any{"year": 2026}
	period := map[string]any{"year": 2026, "month": 11, "basis": "issued"}
	mcpCall(t, reader, "get_financial_summary", period).
		AssertJSONPath("result.structuredContent.currency", "CZK").AssertJSONPath("result.structuredContent.from", "2026-11-01").
		AssertJSONPath("result.structuredContent.income", "100.00").AssertJSONPath("result.structuredContent.result", "100.00")
	mcpCall(t, reader, "get_tag_breakdown", period).
		AssertJSONPath("result.structuredContent.items.0.name", "Maintenance").AssertJSONPath("result.structuredContent.items.0.income", "100.00")
	mcpCall(t, reader, "get_goal_progress", year).
		AssertJSONPath("result.structuredContent.planned", false).AssertJSONPath("result.structuredContent.income.actual", "100.00").AssertDontSee("note")
	mcpCall(t, reader, "get_report_rankings", map[string]any{"year": 2026, "kind": "customers"}).
		AssertJSONCount("result.structuredContent.rows", 1).AssertJSONPath("result.structuredContent.rows.0.name", s.buyer.Name).AssertDontSee(*s.buyer.Email).AssertDontSee("contact_id")
	mcpCall(t, reader, "get_vat_threshold", year).
		AssertJSONPath("result.structuredContent.limit", "2000000.00").AssertJSONPath("result.structuredContent.amount", "100.00")
	mcpCall(t, reader, "get_income_tax_estimate", year).
		AssertJSONPath("result.structuredContent.income", "100.00").AssertJSONPath("result.structuredContent.profit", "40.00").
		AssertJSONCount("result.structuredContent.rows", 3).AssertDontSee("spouse").AssertDontSee("children")
	sell(t, s.web, asseco(t, s.web).ID, "2026-11-03", "500", nil)
	mcpCall(t, reader, "get_vat_summary", map[string]any{"year": 2026, "quarter": 4}).
		AssertJSONPath("result.structuredContent.output_vat", "21.00").AssertJSONPath("result.structuredContent.documents", 2).
		AssertJSONCount("result.structuredContent.issues", 1).AssertJSONPath("result.structuredContent.issues.0.code", "exempt_supply").
		AssertJSONPath("result.structuredContent.issues.0.omitted", false).AssertJSONPath("result.structuredContent.issues.0.count", 1).
		AssertJSONCount("result.structuredContent.issues.0.documents", 0).AssertDontSee("excluded_expenses")
	for _, table := range []string{"tax_years", "tax_settings", "report_settings"} {
		s.guest.AssertDatabaseMissing(table, db.Values{"account_id": s.account.ID})
	}
}

func TestMCPReportDiscoveryAndInvocationRequireIssuerCapabilitiesAndReports(t *testing.T) {
	for _, tc := range []struct{ country, currency string }{{"DE", "EUR"}, {"US", "USD"}} {
		t.Run(tc.country, func(t *testing.T) {
			s := newInvoicesAPI(t)
			api := mcpClient(t, s.web, s.account)
			companyIn(t, s.web, s.account, tc.country)
			s.create(t, map[string]any{"currency": tc.currency, "lines": []any{line("Support", "1", "123.45", "0")}})
			discovery := mcpRequest(t, api, "tools/list", map[string]any{}).AssertOK()
			for _, tool := range []string{"get_vat_threshold", "get_vat_summary", "get_income_tax_estimate"} {
				discovery.AssertDontSee(tool)
				mcpCall(t, api, tool, map[string]any{"year": 2026}).AssertJSONPath("error.code", -32602)
			}
			mcpCall(t, api, "get_financial_summary", map[string]any{"year": 2026, "basis": "issued"}).
				AssertJSONPath("result.structuredContent.currency", tc.currency).AssertJSONPath("result.structuredContent.income", "123.45")
		})
	}
	o := newAPIOwner(t)
	_, reader := mcpMember(t, o, models.RoleRead, models.SectionInvoices)
	discovery := mcpRequest(t, reader, "tools/list", map[string]any{}).AssertOK()
	for _, tool := range []string{"get_financial_summary", "get_tag_breakdown", "get_report_rankings", "get_goal_progress", "list_exports", "get_vat_threshold", "get_vat_summary", "get_income_tax_estimate"} {
		discovery.AssertDontSee(tool)
		mcpCall(t, reader, tool, map[string]any{}).AssertJSONPath("error.code", -32602)
	}
}

func TestMCPReportsRejectAmbiguousPeriodsAndUnavailableTaxYears(t *testing.T) {
	o := newAPIOwner(t)
	api := mcpClient(t, o.web, o.account)
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"get_income_tax_estimate", map[string]any{"year": 2024}},
		{"get_vat_summary", map[string]any{"year": 2026}},
		{"get_financial_summary", map[string]any{"year": 2026, "month": 1, "quarter": 1, "basis": "paid"}},
		{"get_tag_breakdown", map[string]any{"year": 2026, "basis": "invalid"}},
		{"get_report_rankings", map[string]any{"year": 2026, "kind": "invalid"}},
		{"get_goal_progress", map[string]any{"year": 0}},
	} {
		mcpCall(t, api, tc.name, tc.args).AssertJSONPath("result.isError", true).AssertJSONMissingPath("result.structuredContent")
	}
}

func TestMCPReportExportsOnlyReturnMetadata(t *testing.T) {
	client, account := exportsOwner(t)
	_, invoices := twoExportedInvoices(t, client)
	export := exported(t, client, map[string]any{"kind": "invoices", "format": "csv", "ids": idsOf(invoices)})
	api := mcpClient(t, client, account)
	mcpCall(t, api, "list_exports", map[string]any{}).AssertJSONCount("result.structuredContent.items", 1).
		AssertJSONPath("result.structuredContent.items.0.id", export.ID).AssertJSONPath("result.structuredContent.items.0.format", "csv").
		AssertDontSee(export.FileName).AssertDontSee("filters").AssertDontSee("author").AssertDontSee("file_id")
}
