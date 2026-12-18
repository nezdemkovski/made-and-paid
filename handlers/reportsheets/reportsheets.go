package reportsheets

import (
	"bytes"

	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/spreadsheet"
)

type LanguageQuery struct {
	Lang actions.SheetLanguage `json:"lang"`
}

func Show(r *web.Request) *web.Response {
	q, err := r.Query[actions.ReportFilters]()
	if err != nil {
		return web.Fail(err)
	}
	lang, err := r.Query[LanguageQuery]()
	if err != nil {
		return web.Fail(err)
	}
	data, name, err := actions.YearReportSheet(r, models.CurrentAccountID(r), q, lang.Lang)
	if err != nil {
		return web.Fail(err)
	}
	return web.Attachment(name, bytes.NewReader(data)).WithHeader("Content-Type", spreadsheet.XLSXType)
}
