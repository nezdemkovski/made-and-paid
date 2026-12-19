package publicinvoicespayds

import (
	"go.laravel.com/web"

	"app/actions"
	"app/support/tax/countries/cz/spayd"
)

const spaydType = "application/x-shortpaymentdescriptor"

func Show(r *web.Request) *web.Response {
	i, err := actions.InvoiceByToken(r, r.PathValue("token"))
	if err != nil {
		return web.Fail(err)
	}
	code, err := actions.InvoicePaymentCodeOf(r, i)
	if err != nil {
		return web.Fail(err)
	}
	if code == nil || code.Format != spayd.Format {
		return web.Fail(actions.ErrSpaydMissing)
	}
	return web.Text(code.Text).WithHeader("Content-Type", spaydType+"; charset=utf-8")
}
