package billingpropagation

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type PropagationQuery struct {
	Since *date.Date `json:"since,omitempty"`
}

type PropagationForm struct {
	Since date.Date `json:"since"`
}

func (f *PropagationForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Since, rule.Required))
}

func Edit(r *web.Request) *web.Response {
	q, err := r.Query[PropagationQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	supplier, err := actions.SupplierOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	since := models.Today(r)
	if q.Since != nil {
		since = *q.Since
	}
	var counts *actions.BillingPropagationCounts
	if q.Since != nil {
		c, err := actions.BillingPropagationCountsOf(r, accountID, since)
		if err != nil {
			return web.Fail(err)
		}
		counts = &c
	}
	return inertia.Render("BillingPropagation/Edit", inertia.Props{"supplier": supplier, "since": since, "counts": counts})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[PropagationForm]()
	if err != nil {
		return web.Fail(err)
	}
	n, err := actions.PropagateBillingDetails(r, models.CurrentAccountID(r), form.Since)
	if err != nil {
		return web.Fail(err)
	}
	toast.FlashWith(r, "BILLING_PROPAGATED", map[string]any{"count": n})
	return web.RedirectRoute("company-settings.show")
}
