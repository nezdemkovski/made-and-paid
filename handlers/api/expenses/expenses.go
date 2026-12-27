package expenses

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.ExpenseListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.ExpensePageOf(r, q, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.ExpensePrefillQuery]()
	if err != nil {
		return web.Fail(err)
	}
	values, err := actions.ExpensePrefillOf(r, models.CurrentAccountID(r), q)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(values)
}

func Show(r *web.Request) *web.Response {
	return apiresponse.Show(r, "expense", actions.ExpenseDetailFrom)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreExpense(r, models.CurrentAccountID(r), &models.CurrentUser(r).ID, form)
	if err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, id, web.Created, actions.ExpenseDetailOf)
}

func Update(r *web.Request) *web.Response {
	var form actions.ExpenseForm
	if err := r.ValidateInto(&form, form.ChangeRules()...); err != nil {
		return web.Fail(err)
	}
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeExpense(r, models.CurrentAccountID(r), expense.ID, form); err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, expense.ID, web.JSON, actions.ExpenseDetailOf)
}

func Destroy(r *web.Request) *web.Response {
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TrashExpense(r, models.CurrentAccountID(r), expense.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
