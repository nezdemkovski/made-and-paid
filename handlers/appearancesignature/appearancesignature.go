package appearancesignature

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

type Image struct {
	File *web.Upload `json:"file"`
}

func (f *Image) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.File, rule.Required, rule.Image, rule.Max(actions.AppearanceImageKilobytes)))
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Image]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.SetAppearanceSignature(r, models.CurrentAccountID(r), form.File); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "SIGNATURE_SAVED")
	return web.RedirectRoute("appearance.show")
}

func Destroy(r *web.Request) *web.Response {
	if err := actions.RemoveAppearanceSignature(r, models.CurrentAccountID(r)); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "SIGNATURE_REMOVED")
	return web.RedirectRoute("appearance.show")
}
