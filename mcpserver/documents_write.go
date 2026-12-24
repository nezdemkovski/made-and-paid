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
	confirm(ctx, server, mcpscope.SaveInvoiceDraft, `Save only a draft. Use a unique request_id and one inner input. Create {"contact_id":7,"lines":[{"name":"Design","quantity":"1","unit_price":"100","vat_rate":"0"}]}, copy {"from_invoice_id":42}, or edit {"invoice_id":51,"note":"Updated"}. Choose at most one of invoice_id, from_invoice_id, from_estimate_id, from_generator_id, proforma_id or correction_of. Omitted fields use company defaults, source prefill or existing draft values. Omitted lines inherit on copy or edit. Supplied lines replace all lines. Copy with dates {"from_invoice_id":42,"issued_on":"2026-02-01","due_on":"2026-02-15"}. These dates override prefill. Taxable fulfilment follows the new issue date unless taxable_fulfillment_due is explicit. Check preview_invoice before saving if unsure.`, actions.SaveMCPInvoiceDraft)
	confirm(ctx, server, mcpscope.SaveEstimateDraft, "Create or edit a draft estimate without issuing it. Supply lines to replace all lines.", actions.SaveMCPEstimateDraft)
	confirmWithPreview(ctx, server, mcpscope.IssueInvoice, "Issue a saved draft, assign its number, apply stock changes and any fiscalization settings. Does not email the invoice. Check preview_invoice for fiscalization and tell the user in chat before fiscalised issuance that data will go to the tax authority. When preview_invoice returns tax_number_due, warn before issuing that this invoice cannot later be exported as XRechnung or ZUGFeRD. The supplier can add a Steuernummer or VAT ID before issue.", actions.MCPIssueInvoiceDraft, actions.MCPPreviewIssueInvoice)
	confirmWithPreview(ctx, server, mcpscope.IssueEstimate, "Issue a saved draft estimate and assign its number. Does not email the estimate.", actions.MCPIssueEstimateDraft, actions.MCPPreviewIssueEstimate)
	confirmWithPreview(ctx, server, mcpscope.SaveInvoiceTemplate, "Create, copy or edit an invoice template. Copies omit schedules and automatic emails. To start automatic invoicing provide recurring=true, contact_id and start_on. Existing schedules are preserved on edits unless explicitly changed.", actions.MCPSaveInvoiceTemplate, actions.MCPPreviewInvoiceTemplate)
	confirmWithPreview(ctx, server, mcpscope.SetRecurringInvoiceSchedule, "Pause or resume automatic invoicing, including automatic emails if enabled. A resumed schedule can issue immediately.", actions.MCPSetRecurringInvoiceSchedule, actions.MCPPreviewInvoiceSchedule)
}
