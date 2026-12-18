package actions

import (
	"context"

	"go.laravel.com/db"

	"app/mcpscope"
	"app/models"
)

type MCPLedgerAccount struct {
	ID            int64                  `json:"id"`
	Name          string                 `json:"name"`
	Kind          models.BankAccountKind `json:"kind"`
	Active        bool                   `json:"active"`
	Currency      string                 `json:"currency"`
	Balance       string                 `json:"balance"`
	MovementCount int                    `json:"movement_count"`
}

func mcpLedger(a LedgerAccount) MCPLedgerAccount {
	return MCPLedgerAccount{ID: a.ID, Name: a.Name, Kind: a.Kind, Active: a.Active, Currency: a.Currency, Balance: a.Balance.String(), MovementCount: a.MovementCount}
}

func MCPLedgerAccounts(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPLedgerAccount], error) {
	q := db.Table("bank_accounts").WhereEq("account_id", accountID).
		Select("id", "name", "kind", "active", "currency", "is_default").
		OrderByDesc("kind").OrderByDesc("active").OrderByDesc("is_default").OrderBy("id")
	rows, err := mcpRows[models.BankAccount](ctx, q, input.Page)
	if err != nil {
		return MCPPage[MCPLedgerAccount]{}, err
	}
	accounts, err := withLedgerUsage(ctx, accountID, rows.Items)
	if err != nil {
		return MCPPage[MCPLedgerAccount]{}, err
	}
	return mcpMapPage(MCPPage[LedgerAccount]{Items: accounts, Page: rows.Page, HasMore: rows.HasMore}, mcpLedger), nil
}

func MCPLedgerAccountOf(ctx context.Context, accountID int64, input MCPIDQuery) (MCPLedgerAccount, error) {
	a, err := Find[models.BankAccount](ctx, accountID, input.ID)
	if err != nil {
		return MCPLedgerAccount{}, err
	}
	account, err := LedgerAccountOf(ctx, a)
	if err != nil {
		return MCPLedgerAccount{}, err
	}
	return mcpLedger(account), nil
}

type MCPBankMovementQuery struct {
	MCPPageQuery
	BankAccountID *int64 `json:"bank_account_id,omitempty" jsonschema:"Ledger account ID to limit the list."`
	UnpairedOnly  bool   `json:"unpaired_only,omitempty" jsonschema:"Return only imported transactions still awaiting a match."`
}

type MCPBankMovement struct {
	ID            int64                 `json:"id"`
	BankAccountID int64                 `json:"bank_account_id"`
	Currency      string                `json:"currency"`
	Origin        models.MovementOrigin `json:"origin"`
	PaidOn        string                `json:"paid_on"`
	Amount        string                `json:"amount"`
	Unpaired      bool                  `json:"unpaired"`
	Document      *MovementDocument     `json:"document,omitempty"`
}

func MCPBankMovements(ctx context.Context, accountID int64, input MCPBankMovementQuery) (MCPPage[MCPBankMovement], error) {
	q := db.Table("bank_movements").
		Join("bank_accounts", "bank_accounts.id", "=", "bank_movements.bank_account_id").
		WhereEq("bank_movements.account_id", accountID).WhereEq("bank_accounts.account_id", accountID).
		Select("bank_movements.id", "bank_movements.bank_account_id", "bank_accounts.currency", "bank_movements.origin", "bank_movements.paid_on", "bank_movements.amount", "bank_movements.pairing_state", "bank_movements.matched_invoice_payment_id", "bank_movements.matched_expense_payment_id").
		OrderByDesc("bank_movements.paid_on").OrderByDesc("bank_movements.id")
	if input.BankAccountID != nil {
		q = q.WhereEq("bank_movements.bank_account_id", *input.BankAccountID)
	}
	if input.UnpairedOnly {
		q = onlyUnpairedMovements(q)
	}
	rows, err := mcpRows[movementRow](ctx, q, input.Page)
	if err != nil {
		return MCPPage[MCPBankMovement]{}, err
	}
	return mcpMapPage(rows, func(row movementRow) MCPBankMovement { return mcpMovement(row.view()) }), nil
}

func mcpMovement(m Movement) MCPBankMovement {
	return MCPBankMovement{ID: m.ID, BankAccountID: m.BankAccountID, Currency: m.Currency, Origin: m.Origin, PaidOn: m.PaidOn.String(), Amount: m.Amount.String(), Unpaired: m.Unpaired}
}

func MCPBankMovementOf(ctx context.Context, accountID int64, input MCPIDQuery) (MCPBankMovement, error) {
	m, err := MovementOf(ctx, accountID, input.ID)
	if err != nil {
		return MCPBankMovement{}, err
	}
	result := mcpMovement(m)
	if m.Document == nil {
		return result, nil
	}
	var visible bool
	switch m.Document.Type {
	case models.PaymentDocumentInvoice:
		if !mcpscope.Has(ctx, mcpscope.InvoicesRead) || !models.Can(ctx, models.ViewSection(models.SectionInvoices)) {
			return result, nil
		}
		visible, err = mcpInvoiceRows(accountID).WhereEq("id", m.Document.ID).Exists(ctx)
	case models.PaymentDocumentExpense:
		if !mcpscope.Has(ctx, mcpscope.ExpensesRead) {
			return result, nil
		}
		visible, err = mcpExpenseRows(accountID).WhereEq("id", m.Document.ID).Exists(ctx)
	}
	if err != nil {
		return MCPBankMovement{}, err
	}
	if visible {
		result.Document = m.Document
	}
	return result, nil
}
