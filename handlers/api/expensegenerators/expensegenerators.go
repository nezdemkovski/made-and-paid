package expensegenerators

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.ExpenseGeneratorListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.ExpenseGeneratorPageOf(r, models.CurrentAccountID(r), q, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}

func Show(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.ExpenseGenerator](r)
	if err != nil {
		return web.Fail(err)
	}
	return view(r, generator.ID, http.StatusOK)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExpenseGeneratorForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreExpenseGenerator(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	return view(r, id, http.StatusCreated)
}

func Update(r *web.Request) *web.Response {
	var form actions.ExpenseGeneratorForm
	if err := r.ValidateInto(&form, form.ChangeRules()...); err != nil {
		return web.Fail(err)
	}
	generator, err := actions.FromRoute[models.ExpenseGenerator](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeExpenseGenerator(r, models.CurrentAccountID(r), generator.ID, form); err != nil {
		return web.Fail(err)
	}
	return view(r, generator.ID, http.StatusOK)
}

func Destroy(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.ExpenseGenerator](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteExpenseGenerator(r, models.CurrentAccountID(r), generator.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

func view(r *web.Request, id int64, status int) *web.Response {
	g, err := actions.ExpenseGeneratorViewOf(r, models.CurrentAccountID(r), id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(g).WithStatus(status)
}
