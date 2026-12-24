package vatfilings

import (
	"bytes"
	"net/http"
	"slices"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type PeriodQuery struct {
	QuarterlyConfirmed bool   `json:"quarterly_confirmed"`
	Period             string `json:"period"`
}

func Show(r *web.Request) *web.Response {
	year, err := actions.YearFromRoute(r, "year")
	if err != nil {
		return web.Fail(err)
	}
	kind := models.VatFileKind(r.PathValue("kind"))
	if !slices.Contains(models.VatFileKinds, kind) && kind != models.VatFileOverview {
		return web.Abort(http.StatusNotFound)
	}
	q, err := r.Query[PeriodQuery]()
	if err != nil {
		return web.Fail(err)
	}
	file, err := actions.VatFileOf(r, models.CurrentAccountID(r), year, q.Period, kind, q.QuarterlyConfirmed)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(file.Name, bytes.NewReader(file.Data)).WithHeader("Content-Type", file.ContentType)
}
