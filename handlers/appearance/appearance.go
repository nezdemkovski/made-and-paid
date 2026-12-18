package appearance

import (
	"cmp"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type ShowQuery struct {
	Tab models.AppearanceTab `json:"tab,omitempty"`
}

func (q *ShowQuery) Rules() validation.Rules {
	return validation.For(q, rule.Field(&q.Tab, rule.In(models.AppearanceTabs...)))
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[ShowQuery]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	a, err := actions.AppearanceOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	images, err := actions.AppearanceImagesOf(r, a)
	if err != nil {
		return web.Fail(err)
	}
	slug, err := actions.AccountSlugOf(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	themes, err := actions.ThemeOptions(r, accountID)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Appearance/Show", inertia.Props{
		"tab":        cmp.Or(q.Tab, models.AppearanceTabLook),
		"appearance": a, "logo": images.Logo, "signature": images.Signature, "slug": slug,
		"themes": themes, "headerCovers": models.HeaderCovers, "supplierTitles": models.SupplierTitles,
		"invoiceQrMessages": models.InvoiceQrMessages, "expenseQrMessages": models.ExpenseQrMessages, "webinvoiceHistories": models.WebinvoiceHistories,
	})
}

func Update(r *web.Request) *web.Response {
	q, err := r.Query[ShowQuery]()
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[actions.AppearanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SaveAppearance(r, models.CurrentAccountID(r), form); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "APPEARANCE_SAVED")
	if q.Tab == models.AppearanceTabOptions {
		return web.RedirectRoute("appearance.show", "tab", string(q.Tab))
	}
	return web.RedirectRoute("appearance.show")
}
