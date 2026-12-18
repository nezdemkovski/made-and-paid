package estimateemails

import (
	"net/http"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.MessageForm]()
	if err != nil {
		return web.Fail(err)
	}
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	m, err := actions.SendEstimateMessage(r, models.CurrentAccountID(r), estimate.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(m).WithStatus(http.StatusCreated)
}
