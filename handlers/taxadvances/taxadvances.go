package taxadvances

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Update(r *web.Request) *web.Response {
	year, err := actions.YearFromRoute(r, "year")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.TaxAdvancesForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveTaxAdvances(r, models.CurrentAccountID(r), year, form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "TAX_ADVANCES_SAVED")
	return web.RedirectRoute("taxes.index", "year", year)
}
