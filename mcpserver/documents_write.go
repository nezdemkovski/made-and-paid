package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

func registerDocuments(ctx context.Context, server *mcp.Server) {
	if !models.Can(ctx, models.ViewSection(models.SectionInvoices)) {
		return
	}
	read(ctx, server, mcpscope.PreviewInvoice, "Calculate a draft invoice from company defaults, one source or an existing draft. No document is saved.", actions.MCPPreviewInvoice)
	read(ctx, server, mcpscope.PreviewEstimate, "Calculate a draft estimate from company defaults, a copy or an existing draft. No document is saved.", actions.MCPPreviewEstimate)
	if !models.Can(ctx, models.ChangeSection(models.SectionInvoices)) {
		return
	}
	confirmWithPreview(ctx, server, mcpscope.SaveInvoiceDraft, "Create or edit a draft invoice without issuing it. Use one source at most. Supply lines to replace all lines.", actions.SaveMCPInvoiceDraft, actions.MCPPreviewInvoice)
	confirmWithPreview(ctx, server, mcpscope.SaveEstimateDraft, "Create or edit a draft estimate without issuing it. Supply lines to replace all lines.", actions.SaveMCPEstimateDraft, actions.MCPPreviewEstimate)
	confirmWithPreview(ctx, server, mcpscope.IssueInvoice, "Issue a saved draft, assign its number, apply stock changes and any fiscalization settings. Does not email the invoice.", actions.MCPIssueInvoiceDraft, actions.MCPPreviewIssueInvoice)
	confirmWithPreview(ctx, server, mcpscope.IssueEstimate, "Issue a saved draft estimate and assign its number. Does not email the estimate.", actions.MCPIssueEstimateDraft, actions.MCPPreviewIssueEstimate)
	confirmWithPreview(ctx, server, mcpscope.SaveInvoiceTemplate, "Create, copy or edit an invoice template. Copies omit schedules and automatic emails. To start automatic invoicing provide recurring=true, contact_id and start_on. Existing schedules are preserved on edits unless explicitly changed.", actions.MCPSaveInvoiceTemplate, actions.MCPPreviewInvoiceTemplate)
	confirmWithPreview(ctx, server, mcpscope.SetRecurringInvoiceSchedule, "Pause or resume automatic invoicing, including automatic emails if enabled. A resumed schedule can issue immediately.", actions.MCPSetRecurringInvoiceSchedule, actions.MCPPreviewInvoiceSchedule)
}
