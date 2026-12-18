package generators

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.GeneratorListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.GeneratorPageOf(r, models.CurrentAccountID(r), q, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}

func Show(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, generator.ID, http.StatusOK, actions.GeneratorViewOf)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.GeneratorForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreGenerator(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, id, http.StatusCreated, actions.GeneratorViewOf)
}

func Update(r *web.Request) *web.Response {
	changes, err := r.Validate[actions.GeneratorChanges]()
	if err != nil {
		return web.Fail(err)
	}
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeGenerator(r, models.CurrentAccountID(r), generator.ID, changes); err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, generator.ID, http.StatusOK, actions.GeneratorViewOf)
}

func Destroy(r *web.Request) *web.Response {
	generator, err := actions.FromRoute[models.Generator](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteGenerator(r, models.CurrentAccountID(r), generator.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
