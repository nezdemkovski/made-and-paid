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

func invoiceEmailSource(ctx context.Context, m models.EmailMessage, i models.Invoice) (documentSource, error) {
	if m.OZGRe {
		file, err := ozgReFile(ctx, i, m.To)
		return documentSource{name: file.Name, contentType: file.ContentType, data: file.Data}, err
	}
	key := m.AttachmentFormat
	if key == "" {
		key = mailPDF
	}
	if !emailFormatSupported(CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")), key) {
		return documentSource{}, ErrCountryUnsupported.On("attachment_format")
	}
	if key == mailPDF {
		return invoicePDFSource(ctx, i)
	}
	return invoiceExportSource(ctx, i, key)
}

func invoiceEmailAttachment(ctx context.Context, m models.EmailMessage, i models.Invoice, approved *documentSource) (ExportedDocument, error) {
	archived, err := archivedInvoiceEmail(ctx, m)
	if err != nil {
		return ExportedDocument{}, err
	}
	if archived != nil {
		return *archived, nil
	}
	if approved == nil {
		source, err := invoiceEmailSource(ctx, m, i)
		if err != nil {
			return ExportedDocument{}, err
		}
		approved = &source
	}
	file, err := approved.render(ctx, &i)
	if err != nil {
		return ExportedDocument{}, err
	}
	return file, archiveInvoiceEmail(ctx, m, i, file, *approved)
}
