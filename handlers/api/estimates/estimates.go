package estimates

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apiresponse"
	"app/models"
)

const perPage = 40

func Index(r *web.Request) *web.Response {
	q, err := r.Query[actions.EstimateListQuery]()
	if err != nil {
		return web.Fail(err)
	}
	page, err := actions.EstimatePageOf(r, q, r.Page(perPage))
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(page.WithQueryString())
}

func Create(r *web.Request) *web.Response {
	q, err := r.Query[actions.EstimatePrefillQuery]()
	if err != nil {
		return web.Fail(err)
	}
	p, err := actions.EstimatePrefillOf(r, models.CurrentAccountID(r), q)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(p)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.EstimateForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreEstimate(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, id, web.Created, actions.EstimateDetailOf)
}

func Show(r *web.Request) *web.Response {
	return apiresponse.Show(r, "estimate", actions.EstimateDetailFrom)
}

func Update(r *web.Request) *web.Response {
	accountID := models.CurrentAccountID(r)
	var form actions.EstimateForm
	if err := r.ValidateInto(&form, form.ChangeRules()...); err != nil {
		return web.Fail(err)
	}
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeEstimate(r, accountID, estimate.ID, form); err != nil {
		return web.Fail(err)
	}
	return apiresponse.Detail(r, estimate.ID, web.JSON, actions.EstimateDetailOf)
}

func Destroy(r *web.Request) *web.Response {
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.TrashEstimate(r, models.CurrentAccountID(r), estimate.ID); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
