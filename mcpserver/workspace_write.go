package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

func registerChanges(ctx context.Context, server *mcp.Server) {
	if models.Can(ctx, models.ChangeSection(models.SectionContacts)) {
		confirm(ctx, server, mcpscope.CreateContact, "Create a billing contact. Existing registration numbers in the same country are rejected.", actions.MCPCreateContact)
		confirmWithPreview(ctx, server, mcpscope.UpdateContact, "Change only the specified contact billing fields. Use an empty string to clear an optional text value.", actions.MCPUpdateContact, actions.MCPPreviewContactUpdate)
		confirm(ctx, server, mcpscope.CreateDeal, "Open a deal in the first stage of a sales pipeline for the selected contact.", actions.MCPCreateDeal)
		confirm(ctx, server, mcpscope.MoveDeal, "Move a deal to another stage in its current pipeline.", actions.MCPMoveDeal)
		confirm(ctx, server, mcpscope.AddDealNextStep, "Schedule a single pending follow-up for a deal and return the step ID.", actions.MCPAddDealNextStep)
		confirm(ctx, server, mcpscope.CompleteDealNextStep, "Mark the specified step of a deal complete on the company business date.", actions.MCPCompleteDealNextStep)
	}
	if membership, ok := models.CurrentMembership(ctx); ok && membership.CanResolveTodos() {
		confirmWithPreview(ctx, server, mcpscope.ResolveTask, "Resolve a visible task. An unmatched imported payment will be dismissed.", actions.MCPResolveTask, actions.MCPTaskPreview(false))
		confirmWithPreview(ctx, server, mcpscope.ReopenTask, "Reopen a resolved task. A dismissed bank movement will become unpaired.", actions.MCPReopenTask, actions.MCPTaskPreview(true))
	}
	if models.Can(ctx, models.ChangeSection(models.SectionInvoices)) {
		confirm(ctx, server, mcpscope.CreateInventoryItem, "Create a stock or price list item in company currency. Stock starts at zero. Use record_inventory_move for receipts.", actions.MCPCreateInventoryItem)
		confirm(ctx, server, mcpscope.UpdateInventoryItem, "Change item details and local prices without altering stock quantity.", actions.MCPUpdateInventoryItem)
		confirm(ctx, server, mcpscope.RecordInventoryMove, "Book a dated receipt or issue for one stock item. Foreign prices require a unit price in company currency too.", actions.MCPRecordInventoryMove)
	}
}
