package actions

import (
	"context"
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

const (
	EventsPerPage     = 15
	documentEventsMax = 50
	contactEventsMax  = 6
)

type EventRefs struct {
	Payment         *PaymentSnapshot
	RemovedPayments []PaymentSnapshot
	InvoiceID       *int64
	ExpenseID       *int64
	EstimateID      *int64
	ContactID       *int64
	Detail          *string
}

type EventFilter struct {
	InvoiceID  int64
	ExpenseID  int64
	EstimateID int64
	ContactID  int64
	Category   models.EventCategory
	Since      *time.Time
}

type EventListQuery struct {
	Category  models.EventCategory `json:"category,omitempty"`
	ContactID int64                `json:"contact_id,omitempty"`
	Since     *time.Time           `json:"since,omitempty"`
}

func (q *EventListQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Category, rule.In(models.EventCategories...)))
}

func (q EventListQuery) Filter() EventFilter {
	return EventFilter{Category: q.Category, ContactID: q.ContactID, Since: q.Since}
}

func LogEvent(ctx context.Context, accountID int64, name models.EventName, refs EventRefs) error {
	err := db.Table("events").Insert(ctx, db.Values{
		"actor":      db.NewJSON(eventActor(ctx, accountID)),
		"account_id": accountID, "name": name, "invoice_id": refs.InvoiceID, "expense_id": refs.ExpenseID,
		"estimate_id": refs.EstimateID, "contact_id": refs.ContactID, "detail": refs.Detail, "created_at": date.Now(ctx),
	})
	if err != nil {
		return err
	}
	if _, err := settleTodos(ctx, accountID); err != nil {
		return err
	}
	if err := enqueueWebhooks(ctx, accountID, name, refs); err != nil {
		return err
	}
	return announceChange(ctx, accountID)
}

func EventPageOf(ctx context.Context, accountID int64, f EventFilter, page pagination.Page) (*pagination.Paginator[models.EventView], error) {
	return eventQuery(ctx, accountID, f).Paginate[models.EventView](ctx, page)
}

func EventsOf(ctx context.Context, accountID int64, f EventFilter) ([]models.EventView, error) {
	limit := documentEventsMax
	if f.ContactID != 0 {
		limit = contactEventsMax
	}
	return eventQuery(ctx, accountID, f).Limit(limit).Get[models.EventView](ctx)
}

func ContactEventPageOf(ctx context.Context, c models.Contact, page pagination.Page) (*pagination.Paginator[models.EventView], error) {
	return eventQuery(ctx, c.AccountID, EventFilter{ContactID: c.ID}).Paginate[models.EventView](ctx, page)
}

func MoreContactEvents(ctx context.Context, c models.Contact) (bool, error) {
	n, err := visibleEvents(ctx, c.AccountID).WhereEq("events.contact_id", c.ID).Count(ctx)
	return n > contactEventsMax, err
}

func visibleEvents(ctx context.Context, accountID int64) *db.Query {
	m, ok := models.CurrentMembership(ctx)
	q := db.Table("events").WhereEq("events.account_id", accountID)
	if !ok || m.AccountID != accountID {
		return q.WhereRaw("false")
	}
	if CurrentCapabilities(ctx).Fiscalization != FiscalizationEET {
		q = q.WhereNotIn("events.name", []models.EventName{models.EventEetSaleRecorded, models.EventEetSaleRejected, models.EventEetSaleCancelled, models.EventEetCertificateRenewed})
	}
	if !m.CanView(models.SectionInvoices) {
		q = q.WhereNotIn("events.name", models.InvoiceEvents).WhereNotIn("events.name", models.EstimateEvents)
	}
	if !m.CanView(models.SectionExpenses) {
		q = q.WhereNotIn("events.name", models.ExpenseEvents)
	}
	return q
}

func eventQuery(ctx context.Context, accountID int64, f EventFilter) *db.Query {
	q := visibleEvents(ctx, accountID).
		LeftJoin("invoices", "invoices.id", "=", "events.invoice_id").
		LeftJoin("expenses", "expenses.id", "=", "events.expense_id").
		LeftJoin("estimates", "estimates.id", "=", "events.estimate_id").
		LeftJoin("contacts", "contacts.id", "=", "events.contact_id").
		Select("events.id", "events.actor", "events.name", "events.detail", "events.created_at", "events.invoice_id", "events.expense_id",
			"events.estimate_id", "events.contact_id").
		SelectRaw("invoices.number as invoice_number, expenses.number as expense_number, estimates.number as estimate_number, " +
			"contacts.name as contact_name, coalesce(invoices.total, expenses.total) as document_total, " +
			"coalesce(invoices.currency, expenses.currency) as document_currency")
	for column, id := range map[string]int64{"invoice_id": f.InvoiceID, "expense_id": f.ExpenseID, "estimate_id": f.EstimateID, "contact_id": f.ContactID} {
		if id != 0 {
			q = q.WhereEq("events."+column, id)
		}
	}
	if f.Since != nil {
		q = q.WhereGt("events.created_at", *f.Since)
	}
	notChanges := append(append([]models.EventName{}, models.PaymentEvents...), models.DeletedEvents...)
	switch f.Category {
	case models.EventsPayments:
		q = q.WhereIn("events.name", models.PaymentEvents)
	case models.EventsDeleted:
		q = q.WhereIn("events.name", models.DeletedEvents)
	case models.EventsChanges:
		q = q.WhereNotIn("events.name", notChanges)
	}
	return q.OrderByDesc("events.created_at").OrderByDesc("events.id")
}

func invoiceEvent(ctx context.Context, i models.Invoice, name models.EventName, detail *string) error {
	return LogEvent(ctx, i.AccountID, name, EventRefs{InvoiceID: &i.ID, ContactID: i.ContactID, Detail: detail})
}

func expenseEvent(ctx context.Context, e models.Expense, name models.EventName, detail *string) error {
	return LogEvent(ctx, e.AccountID, name, EventRefs{ExpenseID: &e.ID, ContactID: e.ContactID, Detail: detail})
}

func estimateEvent(ctx context.Context, e models.Estimate, name models.EventName) error {
	return LogEvent(ctx, e.AccountID, name, EventRefs{EstimateID: &e.ID, ContactID: e.ContactID})
}

func statementEvent(ctx context.Context, accountID int64, account models.BankAccount, r StatementResult) error {
	raw, err := json.Marshal(map[string]any{
		"account": account.Name, "imported": r.Imported, "duplicates": r.Duplicates, "paired": r.Paired, "unpaired": r.Unpaired,
	})
	if err != nil {
		return err
	}
	detail := string(raw)
	return LogEvent(ctx, accountID, models.EventBankStatementImported, EventRefs{Detail: &detail})
}
