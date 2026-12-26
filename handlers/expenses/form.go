package expenses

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

type previewInput struct {
	actions.ExpenseForm
	Isdoc *actions.IsdocTotals `json:"isdoc,omitempty"`
}

type ExpenseFormLookup struct {
	NumberSeriesID *int64    `json:"number_series_id,omitempty"`
	IssuedOn       date.Date `json:"issued_on,omitempty"`
	OriginalNumber string    `json:"original_number,omitempty"`
}

var expenseForm = documentforms.Form{
	Contacts:  []models.ContactType{models.ContactSupplier, models.ContactBoth},
	Series:    []models.NumberSeriesType{models.SeriesExpense},
	Defaults:  actions.ExpenseDefaultsOf,
	Inventory: models.InventoryForExpenses,
	Tags:      true,
}

func form(r *web.Request, component string, props inertia.Props, existing *models.Expense) *web.Response {
	lookup, err := r.Query[ExpenseFormLookup]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	var exceptID int64
	f := expenseForm
	if existing != nil {
		exceptID = existing.ID
		f.Defaults = actions.StoredExpenseDefaultsOf(*existing)
	}
	props["documentTypes"], props["paymentMethods"], props["currencies"] = models.ExpenseDocumentTypes, models.PaymentMethods, actions.CurrencyOptions(r)
	props["vatPriceModes"] = models.VatPriceModes
	props["nextNumber"] = inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.NumberPreview, error) {
		return actions.PreviewNumber(ctx, accountID, models.SeriesExpense, lookup.NumberSeriesID, lookup.IssuedOn)
	}))
	props["hints"] = inertia.Optional(func(ctx context.Context) (actions.ExpenseHints, error) {
		return actions.ExpenseHintsOf(ctx, accountID, lookup.OriginalNumber, exceptID)
	})
	documentforms.Calculation(r, props, "preview", previewInput{ExpenseForm: actions.ExpenseForm{IssuedOn: models.Today(r)}}, func(ctx context.Context, in previewInput) (*actions.ExpensePreview, error) {
		preview, err := actions.ExpensePreviewOf(ctx, accountID, in.ExpenseForm, existing)
		if err != nil {
			return nil, err
		}
		preview.IsdocMismatch = in.Isdoc.Mismatch(in.Currency, preview)
		return preview, nil
	})
	return f.Render(r, component, props)
}
