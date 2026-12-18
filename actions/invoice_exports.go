package actions

import (
	"context"
	"slices"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/tax/country"
)

var ErrFormatNotFound = apierr.NotFound("FORMAT_NOT_FOUND", "Format not found")

func InvoiceExport(ctx context.Context, i models.Invoice, format models.DocumentFormat) ([]byte, string, error) {
	if !slices.Contains(models.DocumentFormats, format) || (format == models.DocumentFormatIsdoc && !CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")).SupportsLocalFormat(format)) {
		return nil, "", ErrFormatNotFound
	}
	var corrected *models.Invoice
	if i.CorrectedInvoiceID != nil {
		original, err := Find[models.Invoice](ctx, i.AccountID, *i.CorrectedInvoiceID)
		if err != nil {
			return nil, "", err
		}
		corrected = &original
	}
	calc := invoiceCalculation(i, corrected)
	calc.Number = i.Number
	dueOn := i.DueOn
	calc.Details = &documents.Details{
		TaxPointDate: i.TaxableFulfillmentDue, DueOn: &dueOn, Note: i.Note, OrderNumber: i.OrderNumber,
		PaymentMethod: i.PaymentMethod, PaymentReference: i.PaymentReference, BankAccountNumber: i.BankAccountNumber,
		IBAN: i.IBAN, SwiftBIC: i.SwiftBIC, Deposits: i.AdvancesTotal, Paid: i.PaidAmount,
	}
	if format == models.DocumentFormatIsdoc {
		calc.ExportUUID = country.DocumentUUID("made-and-paid/invoice/" + i.Token)
		calc.Advances = i.Advances.V
		if i.DocumentType == models.DocumentTypeTaxDocument && i.ProformaID != nil {
			proforma, err := Find[models.Invoice](ctx, i.AccountID, *i.ProformaID)
			if err != nil {
				return nil, "", err
			}
			calc.Advances = []models.InvoiceAdvance{{
				Number: proforma.Number, PaymentReference: proforma.PaymentReference, Total: i.Total,
			}}
		}
	}
	file, err := documents.Export(calc, format)
	if err != nil {
		return nil, "", err
	}
	return file.Data, format.FileName(numberOr(i.Number, i.ID)), nil
}
