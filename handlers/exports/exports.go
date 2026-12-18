package exports

import (
	"context"
	"errors"
	"net/http"

	"go.laravel.com/inertia"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/events"
	"app/jobs"
	"app/models"
	"app/support/toast"
)

type CreateQuery struct {
	Kind      models.ExportKind `json:"kind"`
	IDs       actions.IDList    `json:"ids"`
	ContactID int64             `json:"contact_id,omitempty"`
}

func Index(r *web.Request) *web.Response {
	exports, err := actions.ExportsOf(r, models.CurrentAccountID(r), false)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Exports/Index", inertia.Props{"exports": inertia.Live(exports, events.AccountChanged{AccountID: models.CurrentAccountID(r)})})
}

func Create(r *web.Request) *web.Response {
	q := CreateQuery{Kind: models.ExportInvoices, IDs: actions.IDList{}}
	if err := r.QueryInto(&q, rule.Field(&q.Kind, rule.In(models.ExportKinds...))); err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	options := actions.ExportOptionsOf(r, q.Kind)
	if q.ContactID != 0 {
		if c, err := actions.Find[models.Contact](r, accountID, q.ContactID); err == nil {
			options.ContactID = &c.ID
		} else if !errors.Is(err, actions.ErrContactNotFound) {
			return web.Fail(err)
		}
	}
	return inertia.Render("Exports/Create", inertia.Props{
		"options": options,
		"ids":     q.IDs,
		"contacts": func(ctx context.Context) ([]actions.ContactOption, error) {
			return actions.ContactOptionsOf(ctx, accountID)
		},
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[actions.ExportForm]()
	if err != nil {
		return web.Fail(err)
	}
	accountID, userID := models.CurrentAccountID(r), models.CurrentUser(r).ID
	if actions.QueueableExport(form.Format) {
		e, err := jobs.EnqueueExport(r, accountID, userID, form)
		if err != nil {
			return web.Fail(err)
		}
		inertia.Flash(r, "createdExport", e)
		toast.Flash(r, "EXPORT_QUEUED")
		return web.RedirectRoute("exports.index")
	}
	e, err := actions.CreateExport(r, accountID, &userID, form)
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "createdExport", e)
	toast.FlashWith(r, "EXPORT_CREATED", map[string]any{"file_name": e.FileName, "count": e.Count})
	return web.RedirectRoute("exports.index")
}

func Show(r *web.Request) *web.Response {
	e, err := actions.FromRoute[models.Export](r)
	if err != nil {
		return web.Fail(err)
	}
	if e.Section() != models.SectionReports {
		return web.Abort(http.StatusNotFound)
	}
	return actions.ExportFileResponse(r, e)
}
