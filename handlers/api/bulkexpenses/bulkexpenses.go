package bulkexpenses

import (
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/bulkexpenses"
)

func Store(r *web.Request) *web.Response {
	return bulkexpenses.Apply(r, func(_ actions.BulkForm, result actions.BulkResult) *web.Response {
		return web.JSON(result)
	})
}
