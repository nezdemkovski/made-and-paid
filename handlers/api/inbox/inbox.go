package inbox

import (
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Destroy(r *web.Request) *web.Response {
	if err := actions.EmptyInbox(r, models.CurrentAccountID(r)); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}
