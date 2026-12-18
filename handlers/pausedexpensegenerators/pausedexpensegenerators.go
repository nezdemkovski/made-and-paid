package pausedexpensegenerators

import (
	"context"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Redirect[models.ExpenseGenerator](r, "expense_generator", actions.PauseExpenseGenerator, "GENERATOR_PAUSED", "expense-generators.show")
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ResumeForm]()
	if err != nil {
		return web.Fail(err)
	}
	resume := func(ctx context.Context, accountID, id int64) error {
		return actions.ResumeExpenseGenerator(ctx, accountID, id, form)
	}
	return changes.Redirect[models.ExpenseGenerator](r, "expense_generator", resume, "GENERATOR_RESUMED", "expense-generators.show")
}
