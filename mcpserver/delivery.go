package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

func registerDelivery(ctx context.Context, server *mcp.Server) {
	if !models.Can(ctx, models.ChangeSection(models.SectionInvoices)) {
		return
	}
	confirmWithPreview(ctx, server, mcpscope.RecordInvoicePayment, "Book a payment against an invoice with an explicit date and account. Returns the payment ID. The configured proforma follow-up may issue a document.", actions.MCPRecordInvoicePayment, actions.MCPInvoicePaymentPreview)
	confirmWithPreview(ctx, server, mcpscope.IssuePaymentTaxDocument, "Issue a tax document for one eligible advance payment of a VAT payer.", actions.MCPIssuePaymentTaxDocument, actions.MCPTaxPaymentPreview)
	confirmWithPreview(ctx, server, mcpscope.SendDocumentEmail, "Queue an email for one invoice or estimate using the company's delivery window. Returns the email ID.", actions.MCPSendDocumentEmail, actions.MCPMailPreview)
	confirm(ctx, server, mcpscope.MarkDocumentSent, "Mark an invoice or estimate delivered externally without sending an email. Choose exactly one document.", actions.MCPMarkSent)
	confirm(ctx, server, mcpscope.SetEstimateOutcome, "Record or reverse the customer's acceptance or rejection of an estimate.", actions.MCPSetEstimateOutcome)
}
