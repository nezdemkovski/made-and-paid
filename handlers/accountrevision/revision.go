package accountrevision

import (
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	revision, err := actions.CurrentAccountRevision(r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(revision).WithHeader("Cache-Control", "private, no-store")
}
