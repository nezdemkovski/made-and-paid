package publicinvoicespayds

import (
	"go.laravel.com/web"

	"app/actions"
)

const spaydType = "application/x-shortpaymentdescriptor"

func Show(r *web.Request) *web.Response {
	i, err := actions.InvoiceByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	spayd, err := actions.InvoiceSpaydOf(r, i)
	if err != nil {
		return web.Fail(err)
	}
	if spayd == nil {
		return web.Fail(actions.ErrSpaydMissing)
	}
	return web.Text(*spayd).WithHeader("Content-Type", spaydType+"; charset=utf-8")
}
