package invoicebundles

import (
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/jobs"
	"app/models"
	"app/support/toast"
)

type PrintForm struct {
	IDs []int64 `json:"ids"`
}

func (f *PrintForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IDs, rule.Required, rule.Min(1), rule.Max(actions.MaxBulkDocuments)))
}

func Index(r *web.Request) *web.Response {
	bundles, err := actions.ExportsOf(r, models.CurrentAccountID(r), true)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Exports/Index", inertia.Props{"exports": inertia.Live(bundles, events.AccountChanged{AccountID: models.CurrentAccountID(r)}), "invoiceBundles": true})
}

func Store(r *web.Request) *web.Response {
	f, err := r.Validate[PrintForm]()
	if err != nil {
		return web.Fail(err)
	}
	e, err := jobs.EnqueueExport(r, models.CurrentAccountID(r), models.CurrentUser(r).ID, actions.ExportForm{
		Kind: models.ExportInvoices, Format: models.ExportPdf,
		ExportFilters: models.ExportFilters{IDs: f.IDs, InvoiceBundle: true},
	})
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "createdExport", e)
	toast.Flash(r, "EXPORT_QUEUED")
	return web.RedirectRoute("invoice-bundles.index")
}

func Show(r *web.Request) *web.Response {
	e, err := actions.FromRoute[models.Export](r)
	if err != nil {
		return web.Fail(err)
	}
	if e.Section() != models.SectionInvoices {
		return web.Abort(http.StatusNotFound)
	}
	return actions.ExportFileResponse(r, e)
}
