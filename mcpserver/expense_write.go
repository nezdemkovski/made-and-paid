package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

func registerExpenses(ctx context.Context, server *mcp.Server) {
	if !models.Can(ctx, models.ViewSection(models.SectionExpenses)) {
		return
	}
	read(ctx, server, mcpscope.PreviewExpense, "Calculate an expense without saving it. Provide issued_on and lines. Uses company defaults for omitted currency and VAT price mode.", actions.MCPPreviewExpense)
	if !models.Can(ctx, models.ChangeSection(models.SectionExpenses)) {
		return
	}
	confirmWithPreview(ctx, server, mcpscope.CreateExpense, "Record an expense and receive any inventory lines into stock. Provide issued_on and lines.", actions.MCPCreateExpense, actions.MCPPreviewExpense)
	confirmWithPreview(ctx, server, mcpscope.UpdateExpense, "Change supplied expense fields only. Sending lines replaces all lines and updates any stock movements.", actions.MCPUpdateExpense, actions.MCPPreviewExpenseUpdate)
	confirmWithPreview(ctx, server, mcpscope.RecordExpensePayment, "Book a payment against one expense and debit the selected account. Supply account_amount for a different bank currency.", actions.MCPRecordExpensePayment, actions.MCPPreviewExpensePayment)
	confirm(ctx, server, mcpscope.SaveRecurringExpense, "Save recurring expense terms. New schedules require name, contact_id, start_on and lines. They are active and can create an expense immediately. Omitted fields on edits stay unchanged.", actions.MCPSaveRecurringExpense)
	confirm(ctx, server, mcpscope.SetRecurringExpenseSchedule, "Pause or resume recurring expenses, optionally restarting on a specific date.", actions.MCPSetRecurringExpenseSchedule)
	confirm(ctx, server, mcpscope.UpdateInboxNote, "Replace a note on a file still in the inbox.", actions.MCPUpdateInboxNote)
	confirm(ctx, server, mcpscope.AttachInboxFileToExpense, "Move one file from the inbox to an unlocked expense.", actions.MCPAttachInboxFile)
}
