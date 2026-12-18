package generatorduplicates

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.DuplicateGenerator(r, models.CurrentAccountID(r), generator.ID)
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "GENERATOR_DUPLICATED")
	return web.RedirectRoute("generators.show", "generator", id)
}
