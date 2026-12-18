package expenseattachments

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	f, err := actions.AttachmentFromRoute(r, actions.ExpenseFiles(expense.ID))
	if err != nil {
		return web.Fail(err)
	}
	return actions.FileResponse(r, f)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.FileUpload]()
	if err != nil {
		return web.Fail(err)
	}
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	if err := actions.AttachToExpense(r, accountID, expense.ID, form.File); err != nil {
		return web.Fail(err)
	}
	d, err := actions.ExpenseDetailOf(r, accountID, expense.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(d).WithStatus(http.StatusCreated)
}

func Destroy(r *web.Request) *web.Response {
	expense, err := actions.FromRoute[models.Expense](r)
	if err != nil {
		return web.Fail(err)
	}
	file, err := actions.FromRoute[models.File](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DetachFromExpense(r, models.CurrentAccountID(r), expense.ID, file.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
