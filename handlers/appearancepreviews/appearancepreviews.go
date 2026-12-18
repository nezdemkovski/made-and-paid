package appearancepreviews

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.AppearanceForm]()
	if err != nil {
		return web.Fail(err)
	}
	html, err := actions.AppearancePreviewHTML(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	return web.HTML(string(html))
}
