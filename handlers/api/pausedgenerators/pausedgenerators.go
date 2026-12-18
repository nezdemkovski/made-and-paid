package pausedgenerators

import (
	"context"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	return changes.Respond[models.Generator](r, "generator", actions.PauseGenerator, actions.GeneratorViewOf)
}

func Destroy(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ResumeForm]()
	if err != nil {
		return web.Fail(err)
	}
	resume := func(ctx context.Context, accountID, id int64) error {
		return actions.ResumeGenerator(ctx, accountID, id, form)
	}
	return changes.Respond[models.Generator](r, "generator", resume, actions.GeneratorViewOf)
}
