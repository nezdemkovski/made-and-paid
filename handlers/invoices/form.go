package invoices

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/numeric"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/documentforms"
	"app/models"
	"app/support/apierr"
)

type InvoiceFormLookup struct {
	DocumentType   models.DocumentType `json:"document_type,omitempty"`
	NumberSeriesID *int64              `json:"number_series_id,omitempty"`
	IssuedOn       date.Date           `json:"issued_on,omitempty"`
	ContactID      int64               `json:"contact_id,omitempty"`
}

type UnsettledTaxDocument struct {
	ID               int64           `json:"id"`
	ContactID        int64           `json:"contact_id"`
	Number           *string         `json:"number"`
	IssuedOn         date.Date       `json:"issued_on"`
	PaymentReference *string         `json:"payment_reference"`
	Total            numeric.Decimal `json:"total"`
	Currency         string          `json:"currency"`
	VatRows          []models.VatRow `json:"vat_rows"`
}

var invoiceForm = documentforms.Form{
	Contacts:     []models.ContactType{models.ContactCustomer, models.ContactBoth},
	Series:       []models.NumberSeriesType{models.SeriesInvoice, models.SeriesProforma, models.SeriesTaxDocument},
	Defaults:     actions.DocumentDefaultsOf,
	Inventory:    models.InventoryForInvoices,
	BankAccounts: true,
	Tags:         true,
	Discount:     true,
}

func form(r *web.Request, component string, props inertia.Props, existing *models.Invoice) *web.Response {
	lookup, err := r.Query[InvoiceFormLookup]()
	if err != nil {
		return web.Fail(err)
	}
	accountID := models.CurrentAccountID(r)
	props["documentTypes"], props["paymentMethods"], props["currencies"] = models.DocumentTypes, models.PaymentMethods, actions.CurrencyOptions(r)
	props["languages"], props["ibanVisibilities"] = models.Languages, models.IbanVisibilities
	props["vatPriceModes"], props["proformaFollowups"], props["nextSteps"] = models.VatPriceModes, models.ProformaFollowups, actions.InvoiceNextSteps
	props["nextNumber"] = inertia.Optional(apierr.Lookup(func(ctx context.Context) (actions.NumberPreview, error) {
		return actions.PreviewInvoiceNumber(ctx, accountID, lookup.DocumentType, lookup.NumberSeriesID, lookup.IssuedOn)
	}))
	props["unsettledTaxDocuments"] = inertia.Optional(func(ctx context.Context) ([]UnsettledTaxDocument, error) {
		return unsettledTaxDocuments(ctx, accountID, lookup.ContactID)
	})
	documentforms.Calculation(r, props, "preview", actions.InvoiceForm{IssuedOn: models.Today(r)}, func(ctx context.Context, f actions.InvoiceForm) (*actions.InvoicePreview, error) {
		return actions.InvoicePreviewOf(ctx, accountID, f, existing)
	})
	return invoiceForm.Render(r, component, props)
}

func unsettledTaxDocuments(ctx context.Context, accountID, contactID int64) ([]UnsettledTaxDocument, error) {
	out := []UnsettledTaxDocument{}
	if contactID == 0 {
		return out, nil
	}
	docs, err := actions.UnsettledTaxDocuments(ctx, accountID, contactID)
	if err != nil {
		return nil, err
	}
	for _, d := range docs {
		out = append(out, UnsettledTaxDocument{ID: d.ID, ContactID: contactID, Number: d.Number, IssuedOn: d.IssuedOn, PaymentReference: d.PaymentReference, Total: d.Total, Currency: d.Currency, VatRows: d.VatRows.V})
	}
	return out, nil
}
