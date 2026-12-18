package mcpserver

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"app/actions"
	"app/mcpscope"
	"app/models"
)

func registerSpend(ctx context.Context, server *mcp.Server) {
	if !models.Can(ctx, models.ViewSection(models.SectionExpenses)) {
		return
	}
	read(ctx, server, mcpscope.ListExpenses, "List issued expenses by number or payment status. Amounts are in each document's currency.", actions.MCPExpenses)
	read(ctx, server, mcpscope.GetExpense, "Read an expense and a page of its payments in the document currency.", actions.MCPExpenseOf)
	read(ctx, server, mcpscope.ListRecurringExpenses, "List recurring expense schedules, active first.", actions.MCPRecurringExpenses)
	read(ctx, server, mcpscope.GetRecurringExpense, "Read the terms, amount and next date of a recurring expense.", actions.MCPRecurringExpenseOf)
	read(ctx, server, mcpscope.ListInboxFiles, "List inbox file metadata without contents, paths or private notes.", actions.MCPInboxFiles)
	read(ctx, server, mcpscope.ListLedgerAccounts, "List bank and cash accounts with balances and movement counts.", actions.MCPLedgerAccounts)
	read(ctx, server, mcpscope.GetLedgerAccount, "Read one bank or cash account balance and movement count.", actions.MCPLedgerAccountOf)
	read(ctx, server, mcpscope.ListBankMovements, "List bank or cash movements by ledger account, optionally limited to unpaired imports.", actions.MCPBankMovements)
	read(ctx, server, mcpscope.GetBankMovement, "Read one movement and its linked document when accessible.", actions.MCPBankMovementOf)
}
