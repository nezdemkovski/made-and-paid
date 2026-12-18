package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

const regularDocuments models.DocumentType = "regular"

var invoiceDocumentFilters = append([]models.DocumentType{regularDocuments}, models.DocumentTypes...)

type InvoiceListQuery struct {
	CustomID     string               `json:"custom_id,omitempty"`
	Filter       models.InvoiceFilter `json:"filter,omitempty"`
	Status       models.InvoiceStatus `json:"status,omitempty"`
	DocumentType models.DocumentType  `json:"document_type,omitempty"`
	Number       string               `json:"number,omitempty"`
	Q            string               `json:"q,omitempty"`
	ContactID    int64                `json:"contact_id,omitempty"`
	TagID        int64                `json:"tag_id,omitempty"`
	models.ChangeWindow
}

func (q *InvoiceListQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Filter, rule.In(models.InvoiceFilters...)),
		rule.Field(&q.Status, rule.In(models.InvoiceStatuses...)),
		rule.Field(&q.DocumentType, rule.In(invoiceDocumentFilters...)),
	)
}

func InvoicePageOf(ctx context.Context, q InvoiceListQuery, page pagination.Page) (*pagination.Paginator[models.InvoiceListItem], error) {
	var filter *models.InvoiceFilter
	if q.Filter != "" {
		filter = &q.Filter
	}
	query := InvoicesForList(ctx, filter, DocumentListMatch{Search: q.Q, ContactIDs: withOne(nil, q.ContactID), TagIDs: withOne(nil, q.TagID)})
	if q.DocumentType == regularDocuments {
		query = query.WhereNe("document_type", models.DocumentTypeProforma)
	} else if q.DocumentType != "" {
		query = query.WhereEq("document_type", q.DocumentType)
	}
	query = query.WhereEqIf(q.Status != "", "status", q.Status).
		WhereEqIf(q.CustomID != "", "custom_id", q.CustomID).
		WhereEqIf(q.Number != "", "number", q.Number).
		Scope(models.ChangedWithin[models.Invoice](q.ChangeWindow))
	return PaginateInvoices(ctx, query.OrderByDesc("issued_on").OrderByDesc("id"), page)
}

type EstimateListQuery struct {
	CustomID     string                      `json:"custom_id,omitempty"`
	Filter       models.EstimateFilter       `json:"filter,omitempty"`
	Status       models.EstimateStatus       `json:"status,omitempty"`
	DocumentType models.EstimateDocumentType `json:"document_type,omitempty"`
	Number       string                      `json:"number,omitempty"`
	Q            string                      `json:"q,omitempty"`
	ContactID    int64                       `json:"contact_id,omitempty"`
	DealID       int64                       `json:"deal_id,omitempty"`
	TagID        int64                       `json:"tag_id,omitempty"`
	models.ChangeWindow
}

func (q *EstimateListQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Filter, rule.In(models.EstimateFilters...)),
		rule.Field(&q.Status, rule.In(models.EstimateOpen, models.EstimateOrdered, models.EstimateInvoiced, models.EstimateRejected)),
		rule.Field(&q.DocumentType, rule.In(models.EstimateDocumentTypes...)),
	)
}

func EstimatePageOf(ctx context.Context, q EstimateListQuery, page pagination.Page) (*pagination.Paginator[models.EstimateListItem], error) {
	query := EstimatesForList(ctx, q.Filter, q.DealID, DocumentListMatch{Search: q.Q, ContactIDs: withOne(nil, q.ContactID), TagIDs: withOne(nil, q.TagID)}).
		WhereEqIf(q.Status != "", "status", q.Status).
		WhereEqIf(q.DocumentType != "", "document_type", q.DocumentType).
		WhereEqIf(q.CustomID != "", "custom_id", q.CustomID).
		WhereEqIf(q.Number != "", "number", q.Number).
		Scope(models.ChangedWithin[models.Estimate](q.ChangeWindow))
	return PaginateEstimates(ctx, query.OrderByDesc("issued_on").OrderByDesc("id"), page)
}

type ExpenseListQuery struct {
	CustomID         string                      `json:"custom_id,omitempty"`
	Filter           models.ExpenseFilter        `json:"filter,omitempty"`
	Status           models.ExpenseDisplayStatus `json:"status,omitempty"`
	DocumentType     models.ExpenseDocumentType  `json:"document_type,omitempty"`
	Month            string                      `json:"month,omitempty"`
	Number           string                      `json:"number,omitempty"`
	PaymentReference string                      `json:"payment_reference,omitempty"`
	Q                string                      `json:"q,omitempty"`
	ContactID        int64                       `json:"contact_id,omitempty"`
	TagID            int64                       `json:"tag_id,omitempty"`
	models.ChangeWindow
}

func (q *ExpenseListQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Filter, rule.In(models.ExpenseFilters...)),
		rule.Field(&q.Status, rule.In(models.ExpenseDisplayStatuses...)),
		rule.Field(&q.DocumentType, rule.In(models.ExpenseDocumentTypes...)),
		rule.Field(&q.Month, rule.Regex(`^\d{4}-(0[1-9]|1[0-2])$`)),
	)
}

func ExpensePageOf(ctx context.Context, q ExpenseListQuery, page pagination.Page) (*pagination.Paginator[models.ExpenseView], error) {
	query := ExpensesForList(ctx, q.Filter, DocumentListMatch{Search: q.Q, ContactIDs: withOne(nil, q.ContactID), TagIDs: withOne(nil, q.TagID)}).
		Scope(models.ExpensesWithStatus(q.Status, models.Today(ctx)))
	if first, err := date.Parse(q.Month + "-01"); q.Month != "" && err == nil {
		query = models.InMonth(query, first)
	}
	query = query.WhereEqIf(q.DocumentType != "", "document_type", q.DocumentType).
		WhereEqIf(q.CustomID != "", "custom_id", q.CustomID).
		WhereEqIf(q.Number != "", "number", q.Number).
		WhereEqIf(q.PaymentReference != "", "payment_reference", q.PaymentReference).
		Scope(models.ChangedWithin[models.Expense](q.ChangeWindow))
	return PaginateExpenses(ctx, query.OrderByDesc("issued_on").OrderByDesc("id"), page)
}

type GeneratorListQuery struct {
	Recurring *bool  `json:"recurring,omitempty"`
	Q         string `json:"q,omitempty"`
	ContactID int64  `json:"contact_id,omitempty"`
	models.ChangeWindow
}

func GeneratorPageOf(ctx context.Context, accountID int64, q GeneratorListQuery, page pagination.Page) (*pagination.Paginator[models.GeneratorView], error) {
	query := GeneratorsForList(accountID, q.Recurring, q.Q).
		WhereEqIf(q.ContactID != 0, "contact_id", q.ContactID)
	list, err := query.Scope(models.ChangedWithin[models.Generator](q.ChangeWindow)).Paginate(ctx, page)
	if err != nil {
		return nil, err
	}
	views, err := GeneratorViews(ctx, accountID, list.Items())
	if err != nil {
		return nil, err
	}
	return pagination.New(views, list.Total(), page), nil
}

type ExpenseGeneratorListQuery struct {
	Active    *bool `json:"active,omitempty"`
	ContactID int64 `json:"contact_id,omitempty"`
	models.ChangeWindow
}

func ExpenseGeneratorPageOf(ctx context.Context, accountID int64, q ExpenseGeneratorListQuery, page pagination.Page) (*pagination.Paginator[models.ExpenseGeneratorView], error) {
	query := ExpenseGeneratorsForList(accountID).
		WhereEqIf(q.Active != nil, "active", q.Active).
		WhereEqIf(q.ContactID != 0, "contact_id", q.ContactID)
	list, err := query.Scope(models.ChangedWithin[models.ExpenseGenerator](q.ChangeWindow)).Paginate(ctx, page)
	if err != nil {
		return nil, err
	}
	views, err := ExpenseGeneratorViews(ctx, accountID, list.Items())
	if err != nil {
		return nil, err
	}
	return pagination.New(views, list.Total(), page), nil
}
