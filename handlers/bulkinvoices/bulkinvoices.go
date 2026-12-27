package bulkinvoices

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/toast"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.BulkForm]()
	if err != nil {
		return web.Fail(err)
	}
	if !form.Action.Locking() {
		if err := auth.Authorize(r, models.ChangeSection(models.SectionInvoices)); err != nil {
			return web.Fail(err)
		}
	}
	result, err := actions.BulkInvoices(r, models.CurrentAccountID(r), form)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "bulkResult", result.Translated(r))
	toast.FlashWith(r, "BULK_DONE", map[string]any{"action": form.Action, "done": len(result.Done), "skipped": len(result.Skipped)})
	return web.Back()
}
