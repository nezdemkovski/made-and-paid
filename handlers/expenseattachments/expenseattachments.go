package expenseattachments

import (
	"context"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.FileUpload]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := changes.Apply[models.Expense](r, "expense", func(ctx context.Context, accountID, id int64) error {
		return actions.AttachToExpense(ctx, accountID, id, form.File)
	})
	if err != nil {
		return web.Fail(err)
	}
	toast.FlashWith(r, "ATTACHMENT_ADDED", map[string]any{"name": form.File.Name})
	return web.RedirectRoute("expenses.show", "expense", id)
}

func Destroy(r *web.Request) *web.Response {
	return changes.Redirect[models.Expense](r, "expense", func(ctx context.Context, accountID, id int64) error {
		file, err := actions.FromRoute[models.File](r)
		if err != nil {
			return err
		}
		return actions.DetachFromExpense(ctx, accountID, id, file.ID)
	}, "ATTACHMENT_REMOVED", "expenses.show")
}
