package actions

import (
	"context"
	"slices"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

const (
	quickSearchLimit  = 5
	quickSearchMinLen = 2
)

type LockState string

const (
	LockAll      LockState = "all"
	LockUnlocked LockState = "unlocked"
	LockLocked   LockState = "locked"
)

var LockStates = []LockState{LockAll, LockUnlocked, LockLocked}

type ThreeWay string

const (
	ThreeWayAll ThreeWay = "all"
	ThreeWayYes ThreeWay = "yes"
	ThreeWayNo  ThreeWay = "no"
)

var ThreeWays = []ThreeWay{ThreeWayAll, ThreeWayYes, ThreeWayNo}

type PaidAmountFilter string

const (
	PaidAmountAll  PaidAmountFilter = "all"
	PaidAmountLess PaidAmountFilter = "less"
	PaidAmountMore PaidAmountFilter = "more"
)

var PaidAmountFilters = []PaidAmountFilter{PaidAmountAll, PaidAmountLess, PaidAmountMore}

type AttachmentFilter string

const (
	AttachmentAll     AttachmentFilter = "all"
	AttachmentWith    AttachmentFilter = "with"
	AttachmentWithout AttachmentFilter = "without"
)

var AttachmentFilters = []AttachmentFilter{AttachmentAll, AttachmentWith, AttachmentWithout}

var (
	InvoiceSearchDates  = []models.DateColumn{models.DateIssued, models.DateTaxable, models.DatePaid}
	EstimateSearchDates = []models.DateColumn{models.DateIssued, models.DateExpires}
	ExpenseSearchDates  = []models.DateColumn{models.DateIssued, models.DateReceived, models.DateTaxable, models.DatePaid}
	EstimateStatuses    = []models.EstimateDisplayStatus{
		models.EstimateDisplayOpen, models.EstimateDisplaySent, models.EstimateDisplayExpired, models.EstimateDisplayOrdered,
		models.EstimateDisplayInvoiced, models.EstimateDisplayRejected,
	}
)

type SearchSummary struct {
	Total  int             `json:"total" db:"total"`
	Amount numeric.Decimal `json:"amount" db:"amount"`
}

func lockFilter[T any](q *model.Builder[T], state LockState) *model.Builder[T] {
	switch state {
	case LockLocked:
		return q.WhereNotNull("locked_at")
	case LockUnlocked:
		return q.WhereNull("locked_at")
	}
	return q
}

func threeWay[T any](q *model.Builder[T], column string, v ThreeWay) *model.Builder[T] {
	switch v {
	case ThreeWayYes:
		return q.WhereEq(column, true)
	case ThreeWayNo:
		return q.WhereEq(column, false)
	}
	return q
}

func attachmentFilter[T any](q *model.Builder[T], accountID int64, f AttachmentFilter) *model.Builder[T] {
	switch f {
	case AttachmentWith:
		return q.HasWhere("attachments", models.InAccount[models.File](accountID))
	case AttachmentWithout:
		return q.DoesntHaveWhere("attachments", models.InAccount[models.File](accountID))
	}
	return q
}

type QuickResults struct {
	Invoices  []models.InvoiceListItem  `json:"invoices"`
	Estimates []models.EstimateListItem `json:"estimates"`
	Expenses  []models.ExpenseView      `json:"expenses"`
	Contacts  []ContactOption           `json:"contacts"`
}

func QuickSearch(ctx context.Context, accountID int64, term string, sections []models.Section) (QuickResults, error) {
	out := QuickResults{Invoices: []models.InvoiceListItem{}, Estimates: []models.EstimateListItem{}, Expenses: []models.ExpenseView{}, Contacts: []ContactOption{}}
	term = strings.TrimSpace(term)
	if len([]rune(term)) < quickSearchMinLen {
		return out, nil
	}
	today, location := models.Today(ctx), models.AccountLocation(ctx)
	match := DocumentListMatch{Search: term}
	if slices.Contains(sections, models.SectionInvoices) {
		invoices, err := InvoicesForList(ctx, nil, match).OrderByDesc("issued_on").OrderByDesc("id").Limit(quickSearchLimit).Get(ctx)
		if err != nil {
			return out, err
		}
		tags, err := InvoiceTagsOf(ctx, idsOf(invoices, func(i models.Invoice) int64 { return i.ID })...)
		if err != nil {
			return out, err
		}
		followups, err := InvoiceFollowupsOf(ctx, accountID, invoices)
		if err != nil {
			return out, err
		}
		for _, i := range invoices {
			item := i.ListItem(today, followups[i.ID])
			item.Tags = tags[i.ID]
			out.Invoices = append(out.Invoices, item)
		}
		estimates, err := EstimatesForList(ctx, models.EstimateFilterAll, 0, match).OrderByDesc("issued_on").OrderByDesc("id").Limit(quickSearchLimit).Get(ctx)
		if err != nil {
			return out, err
		}
		estimateTags, err := EstimateTagsOf(ctx, idsOf(estimates, func(e models.Estimate) int64 { return e.ID })...)
		if err != nil {
			return out, err
		}
		for _, e := range estimates {
			item := e.ListItem(today, location)
			item.Tags = estimateTags[e.ID]
			out.Estimates = append(out.Estimates, item)
		}
	}
	if slices.Contains(sections, models.SectionExpenses) {
		expenses, err := ExpensesForList(ctx, models.ExpenseFilterAll, match).OrderByDesc("issued_on").OrderByDesc("id").Limit(quickSearchLimit).Get(ctx)
		if err != nil {
			return out, err
		}
		tags, err := ExpenseTagsOf(ctx, idsOf(expenses, func(e models.Expense) int64 { return e.ID })...)
		if err != nil {
			return out, err
		}
		for _, e := range expenses {
			view := e.View(today)
			view.Tags = tags[e.ID]
			out.Expenses = append(out.Expenses, view)
		}
	}
	if slices.Contains(sections, models.SectionContacts) {
		contacts, err := model.Query[models.Contact]().Scope(models.InAccount[models.Contact](accountID)).
			Scope(models.ContactsMatching(term)).OrderByRaw("lower(name)").OrderBy("id").
			Limit(quickSearchLimit).Select(contactOptionColumns...).Get[ContactOption](ctx)
		if err != nil {
			return out, err
		}
		out.Contacts = contacts
	}
	return out, nil
}
