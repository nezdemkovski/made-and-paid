package numberseries

import (
	"context"
	"errors"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/support/apierr"
	"app/support/numbering"
	"app/support/toast"
)

type NewSeries struct {
	Type      models.NumberSeriesType `json:"type"`
	Format    string                  `json:"format"`
	IsDefault bool                    `json:"is_default,omitempty"`
}

func (f *NewSeries) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Type, rule.Required, rule.In(models.NumberSeriesTypes...)),
		rule.Field(&f.Format, rule.Required, rule.Max(60), validFormat{}),
	)
}

type SeriesLookup struct {
	Format   string                  `json:"format,omitempty"`
	Type     models.NumberSeriesType `json:"type,omitempty"`
	SeriesID *int64                  `json:"series_id,omitempty"`
	IssuedOn date.Date               `json:"issued_on,omitempty"`
}

func (f *SeriesLookup) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Type, rule.In(models.NumberSeriesTypes...)))
}

type SeriesChange struct {
	Format    *string `json:"format,omitempty"`
	IsDefault bool    `json:"is_default,omitempty"`
}

func (f *SeriesChange) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Format, rule.Max(60), validFormat{}))
}

type validFormat struct{}

func (validFormat) Validate(_ context.Context, field validation.Field) error {
	var fe *numbering.FormatError
	if format := field.String(); format == "" || !errors.As(numbering.Validate(format), &fe) {
		return nil
	}
	switch fe.Problem {
	case numbering.ProblemToken:
		if fe.UnknownToken != nil {
			return &validation.Failure{Message: "validation.format_token", Replace: map[string]string{"token": *fe.UnknownToken}}
		}
		return field.Fail("validation.format_unclosed")
	case numbering.ProblemLiteral:
		return field.Fail("validation.format_literal")
	case numbering.ProblemSequence:
		return field.Fail("validation.format_sequence")
	}
	return fe
}

func Index(r *web.Request) *web.Response {
	lookup, err := r.Query[SeriesLookup]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	out, err := actions.NumberSeriesListOf(r, accountID, "")
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("NumberSeries/Index", inertia.Props{
		"series": out,
		"types":  models.NumberSeriesTypes,
		"formatPreview": inertia.Optional(func(ctx context.Context) (*numbering.FormatPreview, error) {
			if lookup.Format == "" {
				return nil, nil
			}
			on := lookup.IssuedOn
			if on.IsZero() {
				on = models.Today(ctx)
			}
			preview := numbering.Preview(lookup.Format, on)
			return &preview, nil
		}),
		"nextNumber": inertia.Optional(apierr.Lookup(func(ctx context.Context) (*actions.NumberPreview, error) {
			if lookup.Type == "" {
				return nil, nil
			}
			preview, err := actions.PreviewNumber(ctx, accountID, lookup.Type, lookup.SeriesID, lookup.IssuedOn)
			return &preview, err
		})),
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewSeries]()
	if err != nil {
		return web.Fail(err)
	}

	s := models.NumberSeries{AccountID: models.CurrentAccountID(r), Type: form.Type, Format: form.Format, IsDefault: form.IsDefault}
	if err := actions.CreateNumberSeries(r, &s); err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "createdSettingId", s.ID)
	toast.Flash(r, "NUMBER_SERIES_CREATED")
	return web.RedirectRoute("number-series.index")
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[SeriesChange]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := actions.FromRoute[models.NumberSeries](r, "series")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.ChangeNumberSeries(r, s, form.Format, form.IsDefault); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "NUMBER_SERIES_SAVED")
	return web.RedirectRoute("number-series.index")
}

func Destroy(r *web.Request) *web.Response {
	s, err := actions.FromRoute[models.NumberSeries](r, "series")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteNumberSeries(r, s); err != nil {
		return web.Fail(err)
	}
	toast.Flash(r, "NUMBER_SERIES_DELETED")
	return web.RedirectRoute("number-series.index")
}
