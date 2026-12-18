package actions

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
	"app/support/apierr"
)

type MCPExpenseQuery struct {
	MCPPageQuery
	Number string                      `json:"number,omitempty" jsonschema:"Exact expense number."`
	Status models.ExpenseDisplayStatus `json:"status,omitempty" jsonschema:"Payment status: open, overdue or paid. Open excludes overdue."`
}

type MCPExpense struct {
	ID            int64                       `json:"id"`
	Number        string                      `json:"number"`
	DocumentType  models.ExpenseDocumentType  `json:"document_type"`
	SupplierName  string                      `json:"supplier_name"`
	Status        models.ExpenseStatus        `json:"status"`
	DisplayStatus models.ExpenseDisplayStatus `json:"display_status"`
	IssuedOn      string                      `json:"issued_on"`
	DueOn         *string                     `json:"due_on,omitempty"`
	Currency      string                      `json:"currency"`
	Total         string                      `json:"total"`
	PaidAmount    string                      `json:"paid_amount"`
	Remaining     string                      `json:"remaining"`
}

type MCPExpenseDetail struct {
	MCPExpense
	Payments MCPPage[MCPExpensePayment] `json:"payments"`
}

type MCPExpensePayment struct {
	ID     int64  `json:"id"`
	PaidOn string `json:"paid_on"`
	Amount string `json:"amount"`
}

type MCPDocumentDetailQuery struct {
	MCPIDQuery
	MCPPageQuery
}

func mcpExpenseRows(accountID int64) *model.Builder[models.Expense] {
	return model.Query[models.Expense]().Scope(models.InAccount[models.Expense](accountID)).Scope(models.Issued[models.Expense])
}

func mcpExpenseFields(q *model.Builder[models.Expense]) *db.Query {
	return q.Select("id", "number", "document_type", "status", "currency", "supplier", "issued_on", "due_on", "total", "paid_amount", "remaining")
}

func mcpExpense(e models.Expense, today date.Date) MCPExpense {
	result := MCPExpense{ID: e.ID, Number: ValueOr(e.Number, ""), DocumentType: e.DocumentType, Status: e.Status,
		DisplayStatus: e.DisplayStatus(today), IssuedOn: e.IssuedOn.String(), Currency: e.Currency, Total: e.Total.String(), PaidAmount: e.PaidAmount.String(), Remaining: e.Remaining.String()}
	if e.Supplier != nil {
		result.SupplierName = e.Supplier.V.Name
	}
	if e.DueOn != nil {
		result.DueOn = new(e.DueOn.String())
	}
	return result
}

func MCPExpenses(ctx context.Context, accountID int64, input MCPExpenseQuery) (MCPPage[MCPExpense], error) {
	switch input.Status {
	case "", models.ExpenseDisplayOpen, models.ExpenseDisplayOverdue, models.ExpenseDisplayPaid:
	default:
		return MCPPage[MCPExpense]{}, apierr.BadRequest("INVALID_EXPENSE_STATUS", "Invalid expense status")
	}
	today := models.Today(ctx)
	q := mcpExpenseRows(accountID).Scope(models.ExpensesWithStatus(input.Status, today))
	if input.Number != "" {
		if utf8.RuneCountInString(input.Number) > 50 || strings.ContainsRune(input.Number, 0) {
			return MCPPage[MCPExpense]{}, apierr.BadRequest("INVALID_EXPENSE_NUMBER", "Invalid expense number")
		}
		q = q.WhereEq("number", input.Number)
	}
	rows, err := mcpRows[models.Expense](ctx, mcpExpenseFields(q).OrderByDesc("issued_on").OrderByDesc("id"), input.Page)
	if err != nil {
		return MCPPage[MCPExpense]{}, err
	}
	return mcpMapPage(rows, func(e models.Expense) MCPExpense { return mcpExpense(e, today) }), nil
}

func MCPExpenseOf(ctx context.Context, accountID int64, input MCPDocumentDetailQuery) (MCPExpenseDetail, error) {
	e, err := mcpExpenseFields(mcpExpenseRows(accountID)).WhereEq("id", input.ID).First[models.Expense](ctx)
	if err != nil {
		return MCPExpenseDetail{}, notFound[models.Expense](err)
	}
	payments, err := mcpRows[models.ExpensePayment](ctx, db.Table("expense_payments").WhereEq("expense_id", e.ID).
		Select("id", "paid_on", "amount").OrderByDesc("paid_on").OrderByDesc("id"), input.Page)
	if err != nil {
		return MCPExpenseDetail{}, err
	}
	return MCPExpenseDetail{MCPExpense: mcpExpense(e, models.Today(ctx)), Payments: mcpMapPage(payments, func(p models.ExpensePayment) MCPExpensePayment {
		return MCPExpensePayment{ID: p.ID, PaidOn: p.PaidOn.String(), Amount: p.Amount.String()}
	})}, nil
}

type MCPRecurringExpense struct {
	ID               int64                 `json:"id"`
	Name             string                `json:"name"`
	Active           bool                  `json:"active"`
	Draft            bool                  `json:"draft" jsonschema:"Whether the schedule creates draft expenses."`
	Currency         string                `json:"currency"`
	Total            string                `json:"total"`
	StartOn          string                `json:"start_on"`
	EndOn            *string               `json:"end_on,omitempty"`
	LastDayInMonth   bool                  `json:"last_day_in_month"`
	PeriodCount      int                   `json:"period_count"`
	PeriodUnit       models.RecurrenceUnit `json:"period_unit"`
	Due              int                   `json:"due" jsonschema:"Days until payment is due."`
	NextOccurrenceOn *string               `json:"next_occurrence_on,omitempty"`
	Occurrences      int                   `json:"occurrences"`
}

func mcpRecurringExpenseRows(accountID int64) *db.Query {
	return ExpenseGeneratorsForList(accountID).
		Select("id", "name", "active", "draft", "currency", "last_day_in_month", "period_count", "period_unit", "due", "occurrences", "start_on", "end_on", "next_occurrence_on", "total")
}

func MCPRecurringExpenses(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPRecurringExpense], error) {
	rows, err := mcpRows[models.ExpenseGenerator](ctx, mcpRecurringExpenseRows(accountID), input.Page)
	if err != nil {
		return MCPPage[MCPRecurringExpense]{}, err
	}
	return mcpMapPage(rows, mcpRecurringExpense), nil
}

func MCPRecurringExpenseOf(ctx context.Context, accountID int64, input MCPIDQuery) (MCPRecurringExpense, error) {
	g, err := mcpRecurringExpenseRows(accountID).WhereEq("id", input.ID).First[models.ExpenseGenerator](ctx)
	if err != nil {
		return MCPRecurringExpense{}, notFound[models.ExpenseGenerator](err)
	}
	return mcpRecurringExpense(g), nil
}

func mcpRecurringExpense(g models.ExpenseGenerator) MCPRecurringExpense {
	result := MCPRecurringExpense{ID: g.ID, Name: g.Name, Active: g.Active, Draft: g.Draft,
		Currency: g.Currency, Total: g.Total.String(), StartOn: g.StartOn.String(),
		LastDayInMonth: g.LastDayInMonth, PeriodCount: g.PeriodCount, PeriodUnit: g.PeriodUnit, Due: g.Due, Occurrences: g.Occurrences}
	if g.EndOn != nil {
		result.EndOn = new(g.EndOn.String())
	}
	if g.NextOccurrenceOn != nil {
		result.NextOccurrenceOn = new(g.NextOccurrenceOn.String())
	}
	return result
}

type MCPInboxFile struct {
	ID        int64                  `json:"id"`
	Name      string                 `json:"name"`
	MimeType  string                 `json:"mime_type"`
	Size      int64                  `json:"size"`
	Status    models.InboxFileStatus `json:"status" db:"inbox_status"`
	CreatedAt time.Time              `json:"created_at"`
}

func MCPInboxFiles(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPInboxFile], error) {
	return mcpRows[MCPInboxFile](ctx, InboxFilesOf(accountID).Select("id", "name", "mime_type", "size", "inbox_status", "created_at"), input.Page)
}
