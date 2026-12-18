package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

func registerSales(ctx context.Context, server *mcp.Server) {
	if !models.Can(ctx, models.ViewSection(models.SectionInvoices)) {
		return
	}
	read(ctx, server, mcpscope.ListEstimates, "List issued estimates and quotes by outcome, newest first.", actions.MCPEstimates)
	read(ctx, server, mcpscope.GetEstimate, "Get a quote's status, expiry, client name and total.", actions.MCPEstimateOf)
	read(ctx, server, mcpscope.ListInvoiceTemplates, "List invoice templates and recurring schedules by name.", actions.MCPInvoiceTemplates)
	read(ctx, server, mcpscope.GetInvoiceTemplate, "Get a template's total and recurring schedule if applicable.", actions.MCPInvoiceTemplateOf)
	read(ctx, server, mcpscope.ListDocumentDrafts, "List invoice and estimate drafts by last save, including autosaves.", actions.MCPDocumentDrafts)
	read(ctx, server, mcpscope.ListScheduledEmails, "List scheduled invoice and estimate delivery metadata in send order.", actions.MCPScheduledEmails)
	read(ctx, server, mcpscope.ListInventoryItems, "Search active stock and price list items, including stock quantity and sale value.", actions.MCPInventoryItems)
	read(ctx, server, mcpscope.GetInventoryItem, "Get a stock or price list item with valuation in company currency.", actions.MCPInventoryItemOf)
	read(ctx, server, mcpscope.ListInventoryMoves, "List stock movements by date, optionally filtered by item. Quantity is signed.", actions.MCPInventoryMoves)
	read(ctx, server, mcpscope.GetInventoryMove, "Get one stock movement with signed quantity and company-currency unit price.", actions.MCPInventoryMoveOf)
}
