package bulkexpenses

import (
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/lang"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	return Apply(r, func(form actions.BulkForm, result actions.BulkResult) *web.Response {
		inertia.Flash(r, "bulkResult", result)
		toast.FlashWith(r, "BULK_DONE", map[string]any{"action": form.Action, "done": len(result.Done), "skipped": len(result.Skipped)})
		return web.Back()
	})
}

func Apply(r *web.Request, respond func(actions.BulkForm, actions.BulkResult) *web.Response) *web.Response {
	form, err := r.Validate[actions.BulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(actions.ExpenseBulkActions, form.Action) {
		return web.Invalid("action", lang.Get(r, "validation.bulk_action"))
	}
	if !form.Action.Locking() {
		if err := auth.Authorize(r, models.ChangeSection(models.SectionExpenses)); err != nil {
			return web.Fail(err)
		}
	}
	result, err := actions.BulkExpenses(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	return respond(form, result)
}
