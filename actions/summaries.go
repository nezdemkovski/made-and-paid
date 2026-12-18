package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

const summaryMonths = 12

type DraftCount struct {
	Count int `json:"count"`
}

type EstimateSummary struct {
	All      models.SummaryCard `json:"all"`
	Active   models.SummaryCard `json:"active"`
	Ordered  models.SummaryCard `json:"ordered"`
	Invoiced models.SummaryCard `json:"invoiced"`
	Expired  models.SummaryCard `json:"expired"`
	Rejected models.SummaryCard `json:"rejected"`
	Drafts   DraftCount         `json:"drafts"`
}

type ExpenseSummaryMonths struct {
	Current  string `json:"current"`
	Previous string `json:"previous"`
}

type ExpenseSummary struct {
	All       models.SummaryCard   `json:"all"`
	ThisMonth models.SummaryCard   `json:"this_month"`
	LastMonth models.SummaryCard   `json:"last_month"`
	Unpaid    models.SummaryCard   `json:"unpaid"`
	Overdue   models.SummaryCard   `json:"overdue"`
	Unlocked  models.SummaryCard   `json:"unlocked"`
	Paid      models.SummaryCard   `json:"paid"`
	Months    ExpenseSummaryMonths `json:"months"`
}

type summaryCard[F any] struct {
	card   *models.SummaryCard
	filter F
	recent bool
}

func EstimateSummaryOf(ctx context.Context, dealID int64, match DocumentListMatch) (EstimateSummary, error) {
	var s EstimateSummary
	err := fillSummary(ctx, match, func(filter models.EstimateFilter) *model.Builder[models.Estimate] {
		return EstimatesForList(ctx, filter, dealID, match)
	}, []summaryCard[models.EstimateFilter]{
		{&s.All, models.EstimateFilterAll, true},
		{&s.Active, models.EstimateFilterActive, false},
		{&s.Ordered, models.EstimateFilterOrdered, false},
		{&s.Invoiced, models.EstimateFilterInvoiced, true},
		{&s.Expired, models.EstimateFilterExpired, true},
		{&s.Rejected, models.EstimateFilterRejected, true},
	})
	if err != nil {
		return s, err
	}
	s.Drafts.Count, err = model.Query[models.Estimate]().WhereEq("account_id", models.CurrentAccountID(ctx)).WhereEq("draft", true).WhereNull("deleted_at").Count(ctx)
	return s, err
}

func ExpenseSummaryOf(ctx context.Context, match DocumentListMatch) (ExpenseSummary, error) {
	today := models.Today(ctx)
	first := date.Date{Year: today.Year, Month: today.Month, Day: 1}
	s := ExpenseSummary{Months: ExpenseSummaryMonths{Current: first.Format("2006-01"), Previous: first.AddMonths(-1).Format("2006-01")}}
	err := fillSummary(ctx, match, func(filter models.ExpenseFilter) *model.Builder[models.Expense] {
		return ExpensesForList(ctx, filter, match)
	}, []summaryCard[models.ExpenseFilter]{
		{&s.All, models.ExpenseFilterAll, true},
		{&s.ThisMonth, models.ExpenseFilterThisMonth, false},
		{&s.LastMonth, models.ExpenseFilterLastMonth, false},
		{&s.Unpaid, models.ExpenseFilterUnpaid, false},
		{&s.Overdue, models.ExpenseFilterOverdue, false},
		{&s.Unlocked, models.ExpenseFilterUnlocked, false},
		{&s.Paid, models.ExpenseFilterPaid, true},
	})
	return s, err
}

func fillSummary[T any, F any](ctx context.Context, match DocumentListMatch, list func(F) *model.Builder[T], cards []summaryCard[F]) error {
	defaultPeriod := match.Period == "" && match.DateFrom == nil && match.DateTo == nil
	for _, c := range cards {
		var err error
		if *c.card, err = summaryCardOf(ctx, list(c.filter), c.recent && defaultPeriod, "total_local"); err != nil {
			return err
		}
	}
	return nil
}

func summaryCardOf[T any](ctx context.Context, q *model.Builder[T], recent bool, amount string) (models.SummaryCard, error) {
	if recent {
		q = q.WhereGe("issued_on", models.Today(ctx).AddMonths(-summaryMonths))
	}
	row, err := q.Select().SelectRaw("count(*) as count, coalesce(sum(" + amount + "), 0.00) as amount").First[summaryRow](ctx)
	return models.SummaryCard{Count: row.Count, Amount: row.Amount}, err
}

type summaryRow struct {
	Count  int             `db:"count"`
	Amount numeric.Decimal `db:"amount"`
}
