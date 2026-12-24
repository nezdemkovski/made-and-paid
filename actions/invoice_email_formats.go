package actions

import (
	"context"

	"app/models"
	"app/support/tax/countries/de/xinvoice"
	"app/support/tax/country"
)

const mailPDF = country.FormatKey(models.ExportPdf)

func emailFormatSupported(c CountryCapabilities, key country.FormatKey) bool {
	switch key {
	case mailPDF:
		return true
	case xinvoice.FormatXRechnung, xinvoice.FormatZUGFeRD:
		return c.SupportsFormat(key)
	default:
		return false
	}
}

func invoiceEmailAttachment(ctx context.Context, m models.EmailMessage, i models.Invoice) (ExportedDocument, error) {
	key := m.AttachmentFormat
	if key == "" {
		key = mailPDF
	}
	if !emailFormatSupported(CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")), key) {
		return ExportedDocument{}, ErrCountryUnsupported.On("attachment_format")
	}
	archived, err := archivedInvoiceEmail(ctx, m)
	if err != nil {
		return ExportedDocument{}, err
	}
	if archived != nil {
		return *archived, nil
	}
	var file ExportedDocument
	if key == mailPDF {
		file.Data, file.Name, err = InvoicePDF(ctx, i)
		file.ContentType = "application/pdf"
	} else {
		file, err = InvoiceExport(ctx, i, key)
	}
	if err != nil {
		return ExportedDocument{}, err
	}
	return file, archiveInvoiceEmail(ctx, m, i, file)
}
