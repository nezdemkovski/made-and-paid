package actions

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/pagination"

	"app/mcpscope"
	"app/models"
	"app/support/apierr"
)

type MCPContactDetail struct {
	MCPContact
	Street *string `json:"street,omitempty"`
	City   *string `json:"city,omitempty"`
	Zip    *string `json:"zip,omitempty"`
}

func MCPContactOf(ctx context.Context, accountID int64, input MCPIDQuery) (MCPContactDetail, error) {
	r, err := db.Table("contacts").WhereEq("account_id", accountID).WhereEq("id", input.ID).WhereEq("archived", false).
		Select("id", "name", "country", "identities", "vat_no", "full_name", "street", "city", "zip").First[mcpContactRow](ctx)
	if err != nil {
		return MCPContactDetail{}, notFound[models.Contact](err)
	}
	return MCPContactDetail{MCPContact: r.contact(), Street: r.Street, City: r.City, Zip: r.Zip}, nil
}

type MCPUninvoicedContact struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	LastIssuedOn    string `json:"last_issued_on"`
	DaysSince       int    `json:"days_since"`
	AverageInterval int    `json:"average_interval"`
	AverageAmount   string `json:"average_amount"`
	Currency        string `json:"currency"`
}

func MCPUninvoicedContacts(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPUninvoicedContact], error) {
	page, err := mcpPage(input.Page)
	if err != nil {
		return MCPPage[MCPUninvoicedContact]{}, err
	}
	limit := page.Size + 1
	rows, err := latelyUninvoiced(ctx, accountID, &limit, page.Offset())
	if err != nil {
		return MCPPage[MCPUninvoicedContact]{}, err
	}
	currency := CountryCurrency(currentCountry(ctx))
	contacts := pagination.NewSimple(rows, page)
	result := MCPPage[UninvoicedContact]{Items: contacts.Items(), Page: page.Number, HasMore: contacts.HasMorePages() && page.Number < mcpMaxPage}
	return mcpMapPage(result, func(c UninvoicedContact) MCPUninvoicedContact {
		return MCPUninvoicedContact{ID: c.ID, Name: c.Name, LastIssuedOn: c.LastIssuedOn, DaysSince: c.DaysSince, AverageInterval: c.AverageInterval, AverageAmount: c.AverageAmount.String(), Currency: currency}
	}), nil
}

type MCPDealQuery struct {
	Page       int               `json:"page,omitempty"`
	DealFlowID int64             `json:"deal_flow_id,omitempty" jsonschema:"Filter by sales pipeline ID."`
	Status     models.DealStatus `json:"status,omitempty" jsonschema:"Filter by open, won or lost."`
}

type MCPDeal struct {
	ID          int64             `json:"id"`
	Name        string            `json:"name"`
	Status      models.DealStatus `json:"status"`
	ContactID   int64             `json:"contact_id"`
	DealFlowID  int64             `json:"deal_flow_id"`
	DealStageID int64             `json:"deal_stage_id"`
	Amount      *string           `json:"amount,omitempty"`
	Currency    string            `json:"currency"`
}

type MCPDealDetail struct {
	MCPDeal
	NextStepID *int64  `json:"next_step_id,omitempty"`
	NextStep   *string `json:"next_step,omitempty"`
	DueOn      *string `json:"due_on,omitempty"`
}

func mcpDeals(accountID int64) *db.Query {
	return db.Table("deals").WhereEq("account_id", accountID).
		Select("id", "name", "status", "contact_id", "deal_flow_id", "deal_stage_id", "currency").SelectRaw("amount::text as amount")
}

func MCPDeals(ctx context.Context, accountID int64, input MCPDealQuery) (MCPPage[MCPDeal], error) {
	q := mcpDeals(accountID)
	if input.Status != "" {
		if !slices.Contains(models.DealStatuses, input.Status) {
			return MCPPage[MCPDeal]{}, apierr.BadRequest("INVALID_DEAL_STATUS", "Unknown deal status")
		}
		q = q.WhereEq("status", input.Status)
	}
	if input.DealFlowID != 0 {
		q = q.WhereEq("deal_flow_id", input.DealFlowID)
	}
	return mcpRows[MCPDeal](ctx, q.OrderByDesc("id"), input.Page)
}

func MCPDealOf(ctx context.Context, accountID int64, input MCPIDQuery) (MCPDealDetail, error) {
	d, err := mcpDeals(accountID).WhereEq("id", input.ID).First[MCPDeal](ctx)
	if err != nil {
		return MCPDealDetail{}, notFound[models.Deal](err)
	}
	steps, err := db.Table("deal_next_steps").WhereEq("deal_id", d.ID).WhereNull("completed_on").OrderBy("due_on").OrderBy("id").Limit(1).
		SelectRaw("id, name, due_on::text as due_on").Get[struct {
		ID    int64
		Name  string
		DueOn string
	}](ctx)
	result := MCPDealDetail{MCPDeal: d}
	if len(steps) > 0 {
		result.NextStepID = &steps[0].ID
		result.NextStep = &steps[0].Name
		result.DueOn = &steps[0].DueOn
	}
	return result, err
}

type MCPEvent struct {
	ID         int64            `json:"id"`
	Name       models.EventName `json:"name"`
	CreatedAt  time.Time        `json:"created_at"`
	InvoiceID  *int64           `json:"invoice_id,omitempty"`
	ExpenseID  *int64           `json:"expense_id,omitempty"`
	EstimateID *int64           `json:"estimate_id,omitempty"`
}

func MCPEvents(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPEvent], error) {
	q := visibleEvents(ctx, accountID)
	if !mcpscope.Has(ctx, mcpscope.InvoicesRead) {
		q = q.WhereNotIn("name", models.InvoiceEvents).WhereNotIn("name", models.EstimateEvents)
	}
	if !mcpscope.Has(ctx, mcpscope.ExpensesRead) {
		q = q.WhereNotIn("name", models.ExpenseEvents)
	}
	if !mcpscope.Has(ctx, mcpscope.BankingRead) {
		q = q.WhereNe("name", models.EventBankStatementImported)
	}
	if !mcpscope.Has(ctx, mcpscope.ContactsRead) {
		q = q.WhereNotIn("name", []models.EventName{models.EventContactCreated, models.EventContactUpdated, models.EventContactDeleted})
	}
	if !mcpscope.Has(ctx, mcpscope.SettingsRead) {
		q = q.WhereNotIn("name", []models.EventName{models.EventSmtpDisabled, models.EventBillingPropagated, models.EventEetCertificateRenewed})
	}
	q = q.Select("id", "name", "created_at", "invoice_id", "expense_id", "estimate_id").Latest().OrderByDesc("id")
	return mcpRows[MCPEvent](ctx, q, input.Page)
}

type MCPTask struct {
	ID             int64               `json:"id"`
	Kind           models.TodoKind     `json:"kind"`
	Category       models.TodoCategory `json:"category"`
	CreatedAt      time.Time           `json:"created_at"`
	InvoiceID      *int64              `json:"invoice_id,omitempty"`
	ExpenseID      *int64              `json:"expense_id,omitempty"`
	DealNextStepID *int64              `json:"deal_next_step_id,omitempty"`
	BankMovementID *int64              `json:"bank_movement_id,omitempty"`
}

func mcpTaskKinds(ctx context.Context, accountID int64) []models.TodoKind {
	kinds := visibleTodoKinds(ctx, accountID)
	return slices.DeleteFunc(kinds, func(kind models.TodoKind) bool {
		switch kind {
		case models.TodoUnpairedPayment:
			return !mcpscope.Has(ctx, mcpscope.BankingRead)
		case models.TodoExpenseDue, models.TodoRecurringExpense:
			return !mcpscope.Has(ctx, mcpscope.ExpensesRead)
		case models.TodoInvoiceOverdue, models.TodoProformaPaid, models.TodoEetSaleRejected, models.TodoEetSaleUnsent:
			return !mcpscope.Has(ctx, mcpscope.InvoicesRead)
		case models.TodoDealNextStep:
			return !mcpscope.Has(ctx, mcpscope.DealsRead)
		case models.TodoEetCertificate:
			return !mcpscope.Has(ctx, mcpscope.SettingsRead)
		default:
			return true
		}
	})
}

func MCPTasks(ctx context.Context, accountID int64, input MCPPageQuery) (MCPPage[MCPTask], error) {
	q := db.Table("todos").WhereEq("account_id", accountID).WhereIn("kind", mcpTaskKinds(ctx, accountID)).WhereNull("resolved_at").
		Select("id", "kind", "category", "created_at", "invoice_id", "expense_id", "deal_next_step_id", "bank_movement_id").Latest().OrderByDesc("id")
	return mcpRows[MCPTask](ctx, q, input.Page)
}
