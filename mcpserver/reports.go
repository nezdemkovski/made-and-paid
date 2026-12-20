package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

func registerReports(ctx context.Context, server *mcp.Server) {
	if !models.Can(ctx, models.ViewSection(models.SectionReports)) {
		return
	}
	read(ctx, server, mcpscope.GetFinancialSummary, "Get income, expenses and result in company currency for one year, quarter or month.", actions.MCPFinancialSummaryOf)
	read(ctx, server, mcpscope.GetReportRankings, "Rank up to 25 customers, suppliers, debtors or creditors by annual net report amount. Partial payments do not reduce debtor or creditor rankings. Use invoice or expense remaining amounts for outstanding balances.", actions.MCPRankingsOf)
	read(ctx, server, mcpscope.GetGoalProgress, "Compare the year's income, expenses and profit with the saved plan.", actions.MCPGoalProgressOf)
	read(ctx, server, mcpscope.GetTagBreakdown, "Get income and expenses grouped by primary tag, including untagged amounts, for a year, quarter or month.", actions.MCPTagBreakdownOf)
	read(ctx, server, mcpscope.ListExports, "List recent report export metadata without file links or contents.", actions.MCPExportsOf)
	capabilities := actions.CurrentCapabilities(ctx)
	if capabilities.VATThreshold {
		read(ctx, server, mcpscope.GetVatThreshold, "Get annual VAT registration turnover, limits and threshold usage.", actions.MCPVATThresholdOf)
	}
	if capabilities.VATFilings {
		read(ctx, server, mcpscope.GetVatSummary, "Get the VAT statement for one month or quarter, the count of omitted documents and the filing issues that need manual handling.", actions.MCPVATSummaryOf)
	}
	if capabilities.IncomeTax {
		read(ctx, server, mcpscope.GetIncomeTaxEstimate, "Estimate yearly income tax, social insurance and health insurance for a supported year.", actions.MCPIncomeTaxEstimateOf)
	}
}
