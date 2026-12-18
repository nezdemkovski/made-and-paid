package estimatetags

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
	return changes.Redirect[models.Estimate](r, "estimate", func(ctx context.Context, accountID, id int64) error {
		return actions.SetEstimateTags(ctx, accountID, id, form.Tags)
	}, "TAGS_SAVED", "estimates.show")
}
