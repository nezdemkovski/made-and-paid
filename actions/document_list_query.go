package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type DocumentListQuery struct {
	Q              string                 `json:"q,omitempty"`
	ContactID      int64                  `json:"contact_id,omitempty"`
	TagID          int64                  `json:"tag_id,omitempty"`
	ContactIDs     []int64                `json:"contact_ids,omitempty"`
	TagIDs         []int64                `json:"tag_ids,omitempty"`
	Currency       string                 `json:"currency,omitempty"`
	Currencies     []string               `json:"currencies,omitempty"`
	Period         models.ListPeriod      `json:"period,omitempty"`
	DateBasis      models.DateColumn      `json:"date_basis,omitempty"`
	DateFrom       *date.Date             `json:"date_from,omitempty"`
	DateTo         *date.Date             `json:"date_to,omitempty"`
	AmountFrom     *numeric.Decimal       `json:"amount_from,omitempty"`
	AmountTo       *numeric.Decimal       `json:"amount_to,omitempty"`
	Statuses       []string               `json:"statuses,omitempty"`
	Documents      []string               `json:"documents,omitempty"`
	PaymentMethods []models.PaymentMethod `json:"payment_methods,omitempty"`
	Countries      []string               `json:"countries,omitempty"`
	PaidAmount     PaidAmountFilter       `json:"paid_amount,omitempty"`
	ReverseCharge  ThreeWay               `json:"reverse_charge,omitempty"`
	TaxDeductible  ThreeWay               `json:"tax_deductible,omitempty"`
	Attachment     AttachmentFilter       `json:"attachment,omitempty"`
	Lock           LockState              `json:"lock,omitempty"`
}

func (q *DocumentListQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.ContactIDs, rule.Max(50)),
		rule.Field(&q.TagIDs, rule.Max(50)),
		rule.Field(&q.Currency, rule.In(models.Currencies...)),
		rule.Field(&q.Currencies, rule.Each(rule.In(models.Currencies...))),
		rule.Field(&q.Period, rule.In(models.ListPeriods...)),
		rule.Field(&q.DateBasis, rule.In(models.DateIssued, models.DateTaxable, models.DatePaid, models.DateReceived, models.DateExpires)),
		rule.Field(&q.Statuses, rule.Max(10), rule.Each(rule.Max(20))),
		rule.Field(&q.Documents, rule.Max(10), rule.Each(rule.Max(20))),
		rule.Field(&q.PaymentMethods, rule.Each(rule.In(models.PaymentMethods...))),
		rule.Field(&q.Countries, rule.Max(50), rule.Each(rule.Size(2))),
		rule.Field(&q.PaidAmount, rule.In(PaidAmountFilters...)),
		rule.Field(&q.ReverseCharge, rule.In(ThreeWays...)),
		rule.Field(&q.TaxDeductible, rule.In(ThreeWays...)),
		rule.Field(&q.Attachment, rule.In(AttachmentFilters...)),
		rule.Field(&q.Lock, rule.In(LockStates...)),
	)
}

func (q DocumentListQuery) Folded() DocumentListQuery {
	q.ContactIDs, q.ContactID = withOne(q.ContactIDs, q.ContactID), 0
	q.TagIDs, q.TagID = withOne(q.TagIDs, q.TagID), 0
	q.Currencies, q.Currency = withOne(q.Currencies, q.Currency), ""
	return q
}

func withOne[T comparable](list []T, one T) []T {
	var zero T
	if one == zero || slices.Contains(list, one) {
		return list
	}
	return append(slices.Clone(list), one)
}

func (q DocumentListQuery) Match(bases []models.DateColumn) DocumentListMatch {
	basis := models.DateIssued
	if slices.Contains(bases, q.DateBasis) {
		basis = q.DateBasis
	}
	q = q.Folded()
	return DocumentListMatch{
		Search: q.Q, ContactIDs: q.ContactIDs, TagIDs: q.TagIDs, Currencies: q.Currencies, Period: q.Period, DateColumn: dateColumnOf(basis),
		DateFrom: q.DateFrom, DateTo: q.DateTo,
		AmountFrom: q.AmountFrom, AmountTo: q.AmountTo, Statuses: q.Statuses, Documents: q.Documents,
		PaymentMethods: q.PaymentMethods, Countries: q.Countries, PaidAmount: q.PaidAmount,
		ReverseCharge: q.ReverseCharge, TaxDeductible: q.TaxDeductible, Attachment: q.Attachment, Lock: q.Lock,
	}
}

type ListMoreOptions struct {
	Statuses       []string               `json:"statuses"`
	Documents      []string               `json:"documents,omitempty"`
	Amount         bool                   `json:"amount"`
	PaymentMethods []models.PaymentMethod `json:"payment_methods,omitempty"`
	Countries      bool                   `json:"countries"`
	PaidAmounts    []PaidAmountFilter     `json:"paid_amounts,omitempty"`
	ReverseCharge  []ThreeWay             `json:"reverse_charge,omitempty"`
	TaxDeductible  []ThreeWay             `json:"tax_deductible,omitempty"`
	Attachments    []AttachmentFilter     `json:"attachments,omitempty"`
	Locks          []LockState            `json:"locks,omitempty"`
	DateBases      []models.DateColumn    `json:"date_bases"`
}

var (
	yesOrNo     = []ThreeWay{ThreeWayYes, ThreeWayNo}
	paidAmounts = []PaidAmountFilter{PaidAmountLess, PaidAmountMore}
	withWithout = []AttachmentFilter{AttachmentWith, AttachmentWithout}
	locks       = []LockState{LockUnlocked, LockLocked}

	InvoiceMoreOptions = ListMoreOptions{
		Statuses: strs(models.ExportInvoiceStatuses), Documents: strs(models.DocumentTypes),
		Amount: true, PaymentMethods: models.PaymentMethods, Countries: true, PaidAmounts: paidAmounts,
		ReverseCharge: yesOrNo, Locks: locks, DateBases: InvoiceSearchDates,
	}
	EstimateMoreOptions = ListMoreOptions{
		Statuses: strs(EstimateStatuses), Amount: true, Countries: true, Attachments: withWithout,
		DateBases: EstimateSearchDates,
	}
	ExpenseMoreOptions = ListMoreOptions{
		Statuses: strs(models.ExpenseDisplayStatuses), Documents: strs(models.ExpenseDocumentTypes),
		Amount: true, PaymentMethods: models.PaymentMethods, Countries: true, PaidAmounts: paidAmounts,
		ReverseCharge: yesOrNo, TaxDeductible: yesOrNo, Attachments: withWithout, Locks: locks, DateBases: ExpenseSearchDates,
	}
)

type SelectionQuery struct {
	Selected []int64 `json:"selected"`
}

func (q *SelectionQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Selected, rule.Max(500)))
}

func selectionOf[T any](ctx context.Context, ids []int64) (SearchSummary, error) {
	if len(ids) == 0 {
		return SearchSummary{Amount: numeric.MustParse("0.00")}, nil
	}
	return model.Query[T]().Scope(models.InAccount[T](models.CurrentAccountID(ctx))).Scope(models.Issued[T]).
		WhereIn("id", ids).Select().
		SelectRaw("count(*) as total, coalesce(sum(total_local), 0.00) as amount").First[SearchSummary](ctx)
}

func InvoiceSelectionOf(ctx context.Context, ids []int64) (SearchSummary, error) {
	return selectionOf[models.Invoice](ctx, ids)
}

func ExpenseSelectionOf(ctx context.Context, ids []int64) (SearchSummary, error) {
	return selectionOf[models.Expense](ctx, ids)
}
