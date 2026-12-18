package estimates

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/documentforms"
	"app/models"
	"app/support/apierr"
)

type EstimateFormLookup struct {
	NumberSeriesID *int64    `json:"number_series_id,omitempty"`
	IssuedOn       date.Date `json:"issued_on,omitempty"`
}

var estimateForm = documentforms.Form{
	Contacts: []models.ContactType{models.ContactCustomer, models.ContactBoth},
	Series:   []models.NumberSeriesType{models.SeriesEstimate},
	Defaults: actions.EstimateDefaultsOf,
	Tags:     true,
	Discount: true,
}

func form(r *web.Request, component string, props inertia.Props, existing *models.Estimate) *web.Response {
	lookup, err := r.Query[EstimateFormLookup]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	props["documentTypes"], props["currencies"], props["languages"] = models.EstimateDocumentTypes, actions.CurrencyOptions(r), models.Languages
	props["vatPriceModes"] = models.VatPriceModes
	props["nextNumber"] = inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.NumberPreview, error) {
		return actions.PreviewNumber(ctx, accountID, models.SeriesEstimate, lookup.NumberSeriesID, lookup.IssuedOn)
	}))
	documentforms.Calculation(r, props, "preview", actions.EstimateForm{IssuedOn: models.Today(r)}, func(ctx context.Context, f actions.EstimateForm) (*actions.EstimatePreview, error) {
		return actions.EstimatePreviewOf(ctx, accountID, f, existing)
	})
	return estimateForm.Render(r, component, props)
}
