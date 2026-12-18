package contacts

import (
	"cmp"
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type DetailQuery struct {
	Year         int                         `json:"year,omitempty"`
	InvoiceScope actions.ContactInvoiceScope `json:"invoice_scope,omitempty"`
	ExpenseScope actions.ContactExpenseScope `json:"expense_scope,omitempty"`
}

func (q *DetailQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Year, rule.When(q.Year != 0, rule.Between(models.MinYear, models.MaxYear))),
		rule.Field(&q.InvoiceScope, rule.In(actions.ContactInvoiceScopes...)),
		rule.Field(&q.ExpenseScope, rule.In(actions.ContactExpenseScopes...)),
	)
}

func detailProps(r *web.Request, c models.Contact, props inertia.Props) error {
	changed := events.AccountChanged{AccountID: c.AccountID}
	q, err := r.Query[DetailQuery]()
	if err != nil {
		return err
	}
	if q.Year == 0 {
		q.Year = models.Today(r).Year
	}
	q.InvoiceScope = cmp.Or(q.InvoiceScope, actions.ContactInvoicesUnpaid)
	q.ExpenseScope = cmp.Or(q.ExpenseScope, actions.ContactExpensesUnpaid)
	if models.Can(r, models.ViewSection(actions.ContactOverviewSection(c))) {
		props["overview"] = inertia.Defer(func(ctx context.Context) (actions.ContactOverview, error) {
			return actions.ContactOverviewOf(ctx, c, q.Year)
		}).Live(changed)
	}
	props["deals"] = inertia.Defer(func(ctx context.Context) ([]actions.DealListItem, error) { return actions.ContactDealsOf(ctx, c) }).Live(changed)
	props["openTodos"] = inertia.Defer(func(ctx context.Context) ([]actions.TodoView, error) { return actions.ContactTodosOf(ctx, c) }).Live(changed)
	props["events"] = inertia.Defer(func(ctx context.Context) ([]models.EventView, error) {
		return actions.EventsOf(ctx, c.AccountID, actions.EventFilter{ContactID: c.ID})
	}).Live(changed)
	props["moreEvents"] = inertia.Defer(func(ctx context.Context) (bool, error) { return actions.MoreContactEvents(ctx, c) }).Live(changed)
	props["merge"] = inertia.Optional(func(ctx context.Context) (actions.ContactMerge, error) { return actions.ContactMergeOf(ctx, c) })
	query := r.URL.Query()
	eventPage := r.PageNamed("events_page", actions.EventsPerPage)
	props["eventPage"] = detailPanel(query.Has("events_page"), changed, func(ctx context.Context) (*pagination.Paginator[models.EventView], error) {
		return actions.ContactEventPageOf(ctx, c, eventPage)
	})
	if models.Can(r, models.ViewSection(models.SectionInvoices)) {
		props["invoiceSections"] = inertia.Defer(func(ctx context.Context) ([]actions.ContactInvoiceSection, error) {
			return actions.ContactInvoiceSectionsOf(ctx, c)
		}).Live(changed)
		props["estimateSection"] = inertia.Defer(func(ctx context.Context) (actions.ContactEstimateSection, error) {
			return actions.ContactEstimateSectionOf(ctx, c, actions.ContactPreviewSize)
		}).Live(changed)
		props["generators"] = inertia.Defer(func(ctx context.Context) (actions.ContactGenerators, error) {
			return actions.ContactGeneratorsOf(ctx, c)
		}).Live(changed)
		props["invoices"] = detailPanel(query.Has("invoice_scope"), changed, func(ctx context.Context) (actions.ContactInvoiceSection, error) {
			return actions.ContactInvoiceSectionOf(ctx, c, q.InvoiceScope, actions.ContactListLimit)
		})
		props["estimates"] = detailPanel(query.Has("estimates"), changed, func(ctx context.Context) (actions.ContactEstimateSection, error) {
			return actions.ContactEstimateSectionOf(ctx, c, actions.ContactListLimit)
		})
	}
	if models.Can(r, models.ViewSection(models.SectionExpenses)) {
		props["expenseSections"] = inertia.Defer(func(ctx context.Context) ([]actions.ContactExpenseSection, error) {
			return actions.ContactExpenseSectionsOf(ctx, c)
		}).Live(changed)
		props["expenses"] = detailPanel(query.Has("expense_scope"), changed, func(ctx context.Context) (actions.ContactExpenseSection, error) {
			return actions.ContactExpenseSectionOf(ctx, c, q.ExpenseScope, actions.ContactListLimit)
		})
	}
	return nil
}

func detailPanel[T any](expanded bool, changed events.AccountChanged, load func(context.Context) (T, error)) *inertia.Prop {
	if expanded {
		return inertia.Defer(load).Live(changed)
	}
	return inertia.Optional(load)
}
