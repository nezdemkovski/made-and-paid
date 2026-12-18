package exchangerates

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/changes"
	"app/models"
	"app/support/toast"
)

func Index(r *web.Request) *web.Response {
	rates, err := actions.ExchangeRatesOf(r, models.CurrentAccountID(r))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("ExchangeRates/Index", inertia.Props{"rates": rates.Rates, "available": rates.Available})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExchangeRateForm]()
	if err != nil {
		return web.Fail(err)
	}
	id, err := actions.StoreExchangeRate(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "createdSettingId", id)
	toast.Flash(r, "EXCHANGE_RATE_CREATED")
	return web.RedirectRoute("exchange-rates.index")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExchangeRateChange]()
	if err != nil {
		return web.Fail(err)
	}
	_, err = changes.Apply[models.ExchangeRate](r, "exchange_rate", func(ctx context.Context, accountID, id int64) error {
		return actions.ChangeExchangeRate(ctx, accountID, id, form)
	})
	if err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EXCHANGE_RATE_SAVED")
	return web.RedirectRoute("exchange-rates.index")
}

func Destroy(r *web.Request) *web.Response {
	if _, err := changes.Apply[models.ExchangeRate](r, "exchange_rate", actions.DeleteExchangeRate); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "EXCHANGE_RATE_DELETED")
	return web.RedirectRoute("exchange-rates.index")
}
