package estimateemails

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.EmailForm]()
	if err != nil {
		return web.Fail(err)
	}
	estimate, err := actions.FromRoute[models.Estimate](r)
	if err != nil {
		return web.Fail(err)
	}
	m, err := actions.SendEstimateEmail(r, models.CurrentAccountID(r), estimate.ID, form)
	if err != nil {
		return web.Fail(err)
	}
	code, params := m.SentToast()
	toast.FlashWith(r, code, params)
	return web.RedirectRoute("estimates.show", &estimate)
}
