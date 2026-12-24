package vatstatements

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/models"
)

type VatYearQuery struct {
	Year int `json:"year,omitempty"`
}

func (q *VatYearQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Year, rule.When(q.Year != 0, rule.Between(models.MinYear, models.MaxYear))))
}

func Index(r *web.Request) *web.Response {
	q, err := r.Query[VatYearQuery]()
	if err != nil {
		return web.Fail(err)
	}
	if q.Year == 0 {
		q.Year = models.Today(r).Year
	}
	accountID := models.CurrentAccountID(r)
	changed := events.AccountChanged{AccountID: accountID}
	return inertia.Render("VatStatements/Index", inertia.Props{
		"vatYear": inertia.Lazy(func(ctx context.Context) (actions.VatYear, error) { return actions.VatYearOf(ctx, accountID, q.Year) }).Live(changed),
		"profile": inertia.Lazy(func(ctx context.Context) (actions.VatFilingProfileView, error) {
			return actions.VatFilingProfileOf(ctx, accountID)
		}).Live(changed),
		"taxpayerTypes": models.TaxpayerTypes,
	})
}

func UpdateTravellerRefunds(r *web.Request) *web.Response {
	year, err := actions.YearFromRoute(r, "year")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.TravellerRefundForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveTravellerRefunds(r, models.CurrentAccountID(r), year, form); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("vat-statements.index", "year", year)
}

func UpdateVATSettlement(r *web.Request) *web.Response {
	year, err := actions.YearFromRoute(r, "year")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.VATSettlementForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveVATSettlement(r, models.CurrentAccountID(r), year, form); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("vat-statements.index", "year", year)
}

func UpdateVATSupplement(r *web.Request) *web.Response {
	year, err := actions.YearFromRoute(r, "year")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.VATSupplementForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveVATSupplement(r, models.CurrentAccountID(r), year, form); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("vat-statements.index", "year", year)
}
