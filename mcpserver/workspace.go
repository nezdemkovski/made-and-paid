package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

func registerWorkspace(ctx context.Context, server *mcp.Server) {
	read(ctx, server, mcpscope.ListEvents, "List recent events visible in your sections, newest first. Excludes free-form details.", actions.MCPEvents)
	read(ctx, server, mcpscope.ListTasks, "List unresolved tasks visible in your sections, newest first.", actions.MCPTasks)
	if models.Can(ctx, models.ViewSection(models.SectionContacts)) {
		read(ctx, server, mcpscope.GetContact, "Get an active contact's billing identity and address.", actions.MCPContactOf)
		read(ctx, server, mcpscope.ListDeals, "List deals by pipeline and status. Values use each deal's currency.", actions.MCPDeals)
		read(ctx, server, mcpscope.GetDeal, "Get one deal and its pending next step.", actions.MCPDealOf)
		if models.Can(ctx, models.ViewSection(models.SectionInvoices)) {
			read(ctx, server, mcpscope.ListLatelyUninvoicedContacts, "Find regular customers overdue for a new invoice. Average net amount is in company currency.", actions.MCPUninvoicedContacts)
		}
	}
	if models.Can(ctx, models.ViewSection(models.SectionSettings)) {
		read(ctx, server, mcpscope.ListPaymentAccounts, "List active bank account labels and currencies without banking credentials.", actions.MCPPaymentAccounts)
		read(ctx, server, mcpscope.ListNumberSeries, "List configured document numbering series and default flags.", actions.MCPNumberSeriesList)
		read(ctx, server, mcpscope.ListTags, "List available document tags in alphabetical order.", actions.MCPTags)
		read(ctx, server, mcpscope.ListExchangeRates, "List fixed exchange rates in local currency per unit of foreign currency.", actions.MCPExchangeRates)
	}
}
