package expenses

import (
	"cmp"
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/pagination"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/handlers/documentforms"
	"app/handlers/documentlists"
	"app/models"
	"app/support/apierr"
	"app/support/toast"
)

const perPage = 40

type ExpenseListQuery struct {
	actions.DocumentListQuery
	Filter models.ExpenseFilter `json:"filter,omitempty"`
	Month  string               `json:"month,omitempty"`
	Sort   models.ExpenseSort   `json:"sort,omitempty"`
	Order  models.SortOrder     `json:"order,omitempty"`
}

func (q *ExpenseListQuery) Rules() validation.Rules {
	return validation.For(q,
		rule.Field(&q.Filter, rule.In(models.ExpenseFilters...)),
		rule.Field(&q.Month, rule.Regex(`^\d{4}-(0[1-9]|1[0-2])$`)),
		rule.Field(&q.Sort, rule.In(models.ExpenseSorts...)),
		rule.Field(&q.Order, rule.In(models.SortOrders...)),
		rule.Field(&q.Statuses, rule.Each(rule.In(models.ExpenseDisplayStatuses...))),
		rule.Field(&q.Documents, rule.Each(rule.In(models.ExpenseDocumentTypes...))),
	)
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[ExpenseListQuery]()
	if err != nil {
		return web.Fail(err)
	}

	accountID := models.CurrentAccountID(r)
	changed := events.AccountChanged{AccountID: accountID}
	filter := q.Filter
	var first date.Date
	var month *ExpenseMonth
	if parsed, err := date.Parse(q.Month + "-01"); q.Month != "" && err == nil {
		first, month, filter = parsed, monthOf(parsed), models.ExpenseFilterAll
	}
	match := q.Match(actions.ExpenseSearchDates)
	facets := actions.ExpenseFacetsOf(r, filter, match, first)
	page := r.Page(perPage)
	return inertia.Render("Expenses/Index", inertia.Props{
		"expenses": inertia.Lazy(func(ctx context.Context) (*pagination.Paginator[models.ExpenseView], error) {
			query := actions.ExpensesForList(ctx, filter, match)
			if month != nil {
				query = models.InMonth(query, first)
			}
			query = query.Scope(models.SortedNullsLast[models.Expense](q.Sort.Column(), q.Order))
			expenses, err := actions.PaginateExpenses(ctx, query, page)
			if err != nil {
				return nil, err
			}
			return expenses.WithQueryString().OnEachSide(4), nil
		}).Live(changed),
		"filters": withDefaults(q), "sortOptions": models.ExpenseSorts, "month": month,
		"tags": func(ctx context.Context) ([]models.TagRef, error) { return actions.TagsOf(ctx, accountID) },
		"summary": inertia.Lazy(func(ctx context.Context) (actions.ExpenseSummary, error) {
			return actions.ExpenseSummaryOf(ctx, match)
		}).Live(changed),
		"periodOptions": models.ListPeriodOptions(models.Today(r)), "moreOptions": actions.ExpenseMoreOptions,
		"facets":         inertia.Defer(facets.All).Live(changed),
		"contactMatches": documentlists.ContactMatches(r, facets.Contacts),
		"selection": inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.SearchSummary, error) {
			sel, err := r.Query[actions.SelectionQuery]()
			if err != nil {
				return actions.SearchSummary{}, err
			}
			return actions.ExpenseSelectionOf(ctx, sel.Selected)
		})),
	})
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.ExpensePrefillQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	if q.InboxFileID == 0 && q.FileID == 0 {
		return form(r, "Expenses/Create", inertia.Props{"values": func(ctx context.Context) (actions.ExpensePrefill, error) {
			return actions.ExpensePrefillOf(ctx, accountID, q)
		}}, nil)
	}

	values, err := actions.ExpensePrefillOf(r, accountID, q)
	if err != nil {
		return web.Fail(err)
	}
	return form(r, "Expenses/Create", inertia.Props{"values": values}, nil)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}
	var createdBy *int64
	if u := models.CurrentUser(r); u != nil {
		createdBy = &u.ID
	}
	id, err := actions.StoreExpense(r, models.CurrentAccountID(r), createdBy, form)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EXPENSE_CREATED")
	return web.RedirectRoute("expenses.show", "expense", id)
}

func Show(r *web.Request) *web.Response {
	view, err := r.Query[models.DocumentDialogQuery]()
	if err != nil {
		return web.Fail(err)
	}
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	payment, err := r.Query[actions.ExpensePaymentQuery]()
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Expenses/Show", inertia.Props{
		"paymentQuote": inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.ExpensePaymentQuote, error) {
			return actions.ExpensePaymentQuoteOf(ctx, expense, payment)
		})),
		"dialog": view.Dialog,
		"expense": inertia.Lazy(func(ctx context.Context) (actions.ExpenseDetail, error) {
			return actions.ExpenseDetailFrom(ctx, expense)
		}).Live(events.AccountChanged{AccountID: accountID}),
		"tags": func(ctx context.Context) ([]models.TagRef, error) {
			return actions.TagsOf(ctx, accountID)
		},
		"events": inertia.Lazy(func(ctx context.Context) ([]models.EventView, error) {
			return actions.EventsOf(ctx, accountID, actions.EventFilter{ExpenseID: expense.ID})
		}).Live(events.AccountChanged{AccountID: accountID}),
		"cashVoucher": inertia.Optional(func(ctx context.Context) (*actions.CashVoucher, error) {
			filter, err := r.Query[actions.CashVoucherQuery]()
			if err != nil {
				return nil, err
			}
			return filter.ExpenseCashVoucher(ctx, expense)
		}),
	})
}

func Edit(r *web.Request) *web.Response {
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	if refused, ok := errors.AsType[*apierr.Error](actions.AssertExpenseUnlocked(expense)); ok {
		refused.Flash(r)
		return web.RedirectRoute("expenses.show", &expense)
	}
	if expense.Draft {
		company, err := actions.CompanyOf(r, expense.AccountID)
		if err != nil {
			return web.Fail(err)
		}
		expense = actions.ExpenseForEdit(expense, company)
	}
	props := documentforms.EditProps("expense", expense, actions.ExpenseDetailFrom, actions.ExpenseValuesOf)
	props["editVersion"] = expense.EditVersion.String()
	return form(r, "Expenses/Edit", props, &expense)
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateExpense(r, models.CurrentAccountID(r), expense.ID, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EXPENSE_SAVED")
	return web.RedirectRoute("expenses.show", &expense)
}

func Destroy(r *web.Request) *web.Response {
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TrashExpense(r, models.CurrentAccountID(r), expense.ID); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EXPENSE_TRASHED")
	return web.RedirectRoute("expenses.index")
}

type ExpenseMonth struct {
	Value    string    `json:"value"`
	Year     int       `json:"year"`
	No       int       `json:"no"`
	From     date.Date `json:"from"`
	To       date.Date `json:"to"`
	Previous string    `json:"previous"`
	Next     string    `json:"next"`
}

func monthOf(first date.Date) *ExpenseMonth {
	next := first.AddMonths(1)
	return &ExpenseMonth{
		Value: first.Format("2006-01"), Year: first.Year, No: int(first.Month), From: first, To: next.AddDays(-1),
		Previous: first.AddMonths(-1).Format("2006-01"), Next: next.Format("2006-01"),
	}
}

func withDefaults(q ExpenseListQuery) ExpenseListQuery {
	q.Filter = cmp.Or(q.Filter, models.ExpenseFilterAll)
	q.Sort = cmp.Or(q.Sort, models.ExpenseSortIssuedOn)
	q.DocumentListQuery = q.Folded()
	return q
}
