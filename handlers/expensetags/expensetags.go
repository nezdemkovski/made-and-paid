package expensetags

import (
	"context"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.DocumentTagsForm]()
	if err != nil {
		return web.Fail(err)
	}
	return changes.Redirect[models.Expense](r, "expense", func(ctx context.Context, accountID, id int64) error {
		return actions.SetExpenseTags(ctx, accountID, id, form.Tags)
	}, "TAGS_SAVED", "expenses.show")
}
