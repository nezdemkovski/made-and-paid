package numberseries

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type SeriesFilters struct {
	Type models.NumberSeriesType `json:"type,omitempty"`
}

func (f *SeriesFilters) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Type, rule.In(models.NumberSeriesTypes...)))
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[SeriesFilters]()
	if err != nil {
		return web.Fail(err)
	}
	list, err := actions.NumberSeriesListOf(r, models.CurrentAccountID(r), filters.Type)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(list)
}
