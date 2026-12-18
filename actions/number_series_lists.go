package actions

import (
	"context"
	"errors"

	"go.laravel.com/model"

	"app/models"
	"app/support/apierr"
	"app/support/numbering"
)

type NumberSeriesView struct {
	models.NumberSeries
	Next   string `json:"next"`
	First  string `json:"first"`
	Second string `json:"second"`
	Last   string `json:"last"`
}

func NumberSeriesListOf(ctx context.Context, accountID int64, t models.NumberSeriesType) ([]NumberSeriesView, error) {
	if err := EnsureDefaultSeries(ctx, accountID); err != nil {
		return nil, err
	}
	query := model.Query[models.NumberSeries]().WhereEq("account_id", accountID).
		WhereEqIf(t != "", "type", t)
	list, err := query.OrderBy("type").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	out := make([]NumberSeriesView, 0, len(list))
	for _, s := range list {
		next, err := NextNumber(ctx, s, today)
		if _, full := errors.AsType[*apierr.Error](err); err != nil && !full {
			return nil, err
		}
		ex := numbering.Examples(s.Format, today)
		out = append(out, NumberSeriesView{NumberSeries: s, Next: next.Number, First: ex[0], Second: ex[1], Last: ex[2]})
	}
	return out, nil
}
