package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"

	"app/models"
)

type DocumentListMatch struct {
	Search string

	ContactIDs []int64
	TagIDs     []int64
	Currencies []string
	Period     models.ListPeriod

	DateColumn string
	DateFrom   *date.Date
	DateTo     *date.Date

	AmountFrom     *numeric.Decimal
	AmountTo       *numeric.Decimal
	Statuses       []string
	Documents      []string
	PaymentMethods []models.PaymentMethod
	Countries      []string
	PaidAmount     PaidAmountFilter
	ReverseCharge  ThreeWay
	TaxDeductible  ThreeWay
	Attachment     AttachmentFilter
	Lock           LockState
}

func (f DocumentListMatch) apply[T any](ctx context.Context, q *model.Builder[T], tagged string) *model.Builder[T] {
	if len(f.ContactIDs) > 0 {
		q = q.WhereIn("contact_id", f.ContactIDs)
	}
	if len(f.TagIDs) > 0 {
		q = q.WhereRaw(tagged, db.In(f.TagIDs))
	}
	if f.AmountFrom != nil {
		q = q.WhereGe("total_local", *f.AmountFrom)
	}
	if f.AmountTo != nil {
		q = q.WhereLe("total_local", *f.AmountTo)
	}
	if len(f.Currencies) > 0 {
		q = q.WhereIn("currency", f.Currencies)
	}
	if f.Period != "" && f.DateColumn != "" {
		from, until := f.Period.Range(models.Today(ctx))
		q = q.WhereGe(f.DateColumn, from).WhereLt(f.DateColumn, until)
	}
	if f.DateFrom != nil && f.DateColumn != "" {
		q = q.WhereGe(f.DateColumn, *f.DateFrom)
	}
	if f.DateTo != nil && f.DateColumn != "" {
		q = q.WhereLe(f.DateColumn, *f.DateTo)
	}
	if len(f.Countries) > 0 {
		q = q.WhereRaw(partyColumn(q)+"->>'country' in (?)", db.In(f.Countries))
	}
	return q
}

func partyColumn[T any](*model.Builder[T]) string {
	var zero T
	if _, ok := any(zero).(models.Expense); ok {
		return "supplier"
	}
	return "client"
}

func statusesFilter[T any](q *model.Builder[T], where string, args []any) *model.Builder[T] {
	if where == "" {
		return q
	}
	return q.WhereRaw(where, args...)
}

func InvoicesForList(ctx context.Context, filter *models.InvoiceFilter, match DocumentListMatch) *model.Builder[models.Invoice] {
	q := matchingInvoices(ctx, match)
	if filter == nil {
		return q.WhereEq("draft", false)
	}
	where, args := filter.Condition(models.CurrentAccountID(ctx), models.Today(ctx))
	return q.WhereRaw(where, args...)
}

func matchingInvoices(ctx context.Context, match DocumentListMatch) *model.Builder[models.Invoice] {
	q := model.Query[models.Invoice]().Scope(models.InAccount[models.Invoice](models.CurrentAccountID(ctx))).WhereNull("deleted_at")
	if match.Search != "" {
		q = q.Scope(models.InvoicesMatching(match.Search))
	}
	return invoiceListFilters(ctx, match.apply(ctx, q, InvoiceTagged), match)
}

func invoiceListFilters(ctx context.Context, q *model.Builder[models.Invoice], f DocumentListMatch) *model.Builder[models.Invoice] {
	where, args := invoiceStatusesWhere(f.Statuses, models.Today(ctx))
	q = statusesFilter(q, where, args)
	if len(f.Documents) > 0 {
		q = q.WhereIn("document_type", f.Documents)
	}
	if len(f.PaymentMethods) > 0 {
		q = q.WhereIn("payment_method", f.PaymentMethods)
	}
	switch f.PaidAmount {
	case PaidAmountLess:
		q = q.WhereRaw("paid_amount <> 0 and paid_amount < total - advances_total")
	case PaidAmountMore:
		q = q.WhereRaw("paid_amount > total - advances_total")
	}
	q = lockFilter(q, f.Lock)
	return threeWay(q, "transferred_tax_liability", f.ReverseCharge)
}

func EstimatesForList(ctx context.Context, filter models.EstimateFilter, dealID int64, match DocumentListMatch) *model.Builder[models.Estimate] {
	q := model.Query[models.Estimate]().Scope(models.InAccount[models.Estimate](models.CurrentAccountID(ctx))).
		Scope(models.EstimatesIn(filter, models.Today(ctx)))
	if match.Search != "" {
		q = q.Scope(models.EstimatesMatching(match.Search))
	}
	if dealID != 0 {
		q = q.WhereEq("deal_id", dealID)
	}
	q = match.apply(ctx, q, EstimateTagged)
	where, args := estimateStatusesWhere(match.Statuses, models.Today(ctx))
	q = statusesFilter(q, where, args)
	return attachmentFilter(q, models.CurrentAccountID(ctx), match.Attachment)
}

func ExpensesForList(ctx context.Context, filter models.ExpenseFilter, match DocumentListMatch) *model.Builder[models.Expense] {
	q := model.Query[models.Expense]().Scope(models.InAccount[models.Expense](models.CurrentAccountID(ctx))).
		Scope(models.ExpensesIn(filter, models.Today(ctx))).Scope(models.ExpensesMatching(match.Search))
	q = match.apply(ctx, q, ExpenseTagged)
	where, args := expenseStatusesWhere(match.Statuses, models.Today(ctx))
	q = statusesFilter(q, where, args)
	if len(match.Documents) > 0 {
		q = q.WhereIn("document_type", match.Documents)
	}
	if len(match.PaymentMethods) > 0 {
		q = q.WhereIn("payment_method", match.PaymentMethods)
	}
	switch match.PaidAmount {
	case PaidAmountLess:
		q = q.WhereRaw("paid_amount <> 0 and paid_amount < total")
	case PaidAmountMore:
		q = q.WhereRaw("paid_amount > total")
	}
	q = lockFilter(q, match.Lock)
	q = threeWay(q, "transferred_tax_liability", match.ReverseCharge)
	q = threeWay(q, "tax_deductible", match.TaxDeductible)
	return attachmentFilter(q, models.CurrentAccountID(ctx), match.Attachment)
}

func PaginateInvoices(ctx context.Context, q *model.Builder[models.Invoice], page pagination.Page) (*pagination.Paginator[models.InvoiceListItem], error) {
	p, err := q.Paginate(ctx, page)
	if err != nil {
		return nil, err
	}
	tags, err := InvoiceTagsOf(ctx, idsOf(p.Items(), func(i models.Invoice) int64 { return i.ID })...)
	if err != nil {
		return nil, err
	}
	followups, err := InvoiceFollowupsOf(ctx, models.CurrentAccountID(ctx), p.Items())
	if err != nil {
		return nil, err
	}
	sales, err := invoiceEetSales(ctx, idsOf(p.Items(), func(i models.Invoice) int64 { return i.ID })...)
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	return p.Map(func(i models.Invoice) models.InvoiceListItem {
		item := i.ListItem(today, followups[i.ID])
		item.Tags = tags[i.ID]
		if sale, ok := sales[i.ID]; ok {
			item.EetSale = &sale
		}
		return item
	}), nil
}

func PaginateEstimates(ctx context.Context, q *model.Builder[models.Estimate], page pagination.Page) (*pagination.Paginator[models.EstimateListItem], error) {
	p, err := q.Paginate(ctx, page)
	if err != nil {
		return nil, err
	}
	tags, err := EstimateTagsOf(ctx, idsOf(p.Items(), func(e models.Estimate) int64 { return e.ID })...)
	if err != nil {
		return nil, err
	}
	today, location := models.Today(ctx), models.AccountLocation(ctx)
	return p.Map(func(e models.Estimate) models.EstimateListItem {
		item := e.ListItem(today, location)
		item.Tags = tags[e.ID]
		return item
	}), nil
}

func PaginateExpenses(ctx context.Context, q *model.Builder[models.Expense], page pagination.Page) (*pagination.Paginator[models.ExpenseView], error) {
	p, err := q.Paginate(ctx, page)
	if err != nil {
		return nil, err
	}
	tags, err := ExpenseTagsOf(ctx, idsOf(p.Items(), func(e models.Expense) int64 { return e.ID })...)
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	return p.Map(func(e models.Expense) models.ExpenseView {
		view := e.View(today)
		view.Tags = tags[e.ID]
		return view
	}), nil
}
