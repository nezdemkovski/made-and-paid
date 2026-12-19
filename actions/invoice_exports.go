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

type ExportedDocument struct {
	Data        []byte
	Name        string
	ContentType string
}

func InvoiceExport(ctx context.Context, i models.Invoice, key country.FormatKey) (ExportedDocument, error) {
	format, ok := documents.Registry().Format(key)
	if !ok || !CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")).SupportsFormat(key) {
		return ExportedDocument{}, ErrFormatNotFound
	}
	var corrected *models.Invoice
	if i.CorrectedInvoiceID != nil {
		original, err := Find[models.Invoice](ctx, i.AccountID, *i.CorrectedInvoiceID)
		if err != nil {
			return ExportedDocument{}, err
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
	calc.ExportUUID = country.DocumentUUID("made-and-paid/invoice/" + i.Token)
	calc.Advances = i.Advances.V
	if i.DocumentType == models.DocumentTypeTaxDocument && i.ProformaID != nil {
		proforma, err := Find[models.Invoice](ctx, i.AccountID, *i.ProformaID)
		if err != nil {
			return ExportedDocument{}, err
		}
		calc.Advances = []models.InvoiceAdvance{{
			Number: proforma.Number, PaymentReference: proforma.PaymentReference, Total: i.Total,
		}}
	}
	file, err := documents.Export(calc, key)
	if err != nil {
		return ExportedDocument{}, err
	}
	return ExportedDocument{Data: file.Data, Name: format.FileName(numberOr(i.Number, i.ID)), ContentType: format.ContentType}, nil
}

func invoiceArchives(ctx context.Context) []models.ExportFormat {
	var archives []models.ExportFormat
	for _, archive := range documents.Registry().Archives(currentCountry(ctx)) {
		archives = append(archives, models.ExportFormat(archive))
	}
	return archives
}

func knownExportFormats() []models.ExportFormat {
	formats := slices.Clone(models.ExportFormats)
	for _, f := range documents.Registry().AllFormats() {
		if f.Archive != "" {
			formats = append(formats, models.ExportFormat(f.Archive))
		}
	}
	return formats
}
