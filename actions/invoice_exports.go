package actions

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/services"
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

type documentSource struct {
	name, contentType, inputs string
	data, html                []byte
}

func (s documentSource) render(ctx context.Context, invoice *models.Invoice) (ExportedDocument, error) {
	file := ExportedDocument{Data: s.data, Name: s.name, ContentType: s.contentType}
	source := s.data
	if s.html != nil {
		var err error
		if s.data == nil {
			source = s.html
			file.Data, err = services.From(ctx).Pdf.Convert(ctx, s.html)
		} else {
			source = append(append([]byte(nil), s.data...), s.html...)
			file.Data, err = services.From(ctx).Pdf.ConvertFacturX(ctx, s.html, s.data)
		}
		if err != nil {
			return ExportedDocument{}, err
		}
	}
	if invoice == nil {
		return file, nil
	}
	return retainRendered(ctx, *invoice, file, source)
}

func InvoiceExport(ctx context.Context, i models.Invoice, key country.FormatKey) (ExportedDocument, error) {
	source, err := invoiceExportSource(ctx, i, key)
	if err != nil {
		return ExportedDocument{}, err
	}
	return source.render(ctx, &i)
}

func invoiceExportSource(ctx context.Context, i models.Invoice, key country.FormatKey) (documentSource, error) {
	format, file, err := invoiceDocument(ctx, i, key)
	if err != nil {
		return documentSource{}, err
	}
	source := documentSource{name: format.FileName(numberOr(i.Number, i.ID)), contentType: format.ContentType, data: file.Data}
	if format.EmbedInPDF {
		look, err := IssuedLookOf(ctx, i)
		if err != nil {
			return documentSource{}, err
		}
		source.html, err = invoiceHTMLWith(ctx, i, look, &source)
		return source, err
	}
	return source, err
}

func InvoiceExportFormats(ctx context.Context, i models.Invoice) ([]country.FormatKey, error) {
	formats := []country.FormatKey{}
	for _, key := range CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")).InvoiceFormats {
		ok, err := invoiceExportable(ctx, i, key)
		if err != nil {
			return nil, fmt.Errorf("invoice %d format %s: %v", i.ID, key, err)
		}
		if ok {
			formats = append(formats, key)
		}
	}
	return formats, nil
}

func invoiceExportable(ctx context.Context, i models.Invoice, key country.FormatKey) (bool, error) {
	_, _, err := invoiceDocument(ctx, i, key)
	var refusal *apierr.Error
	if errors.As(err, &refusal) && refusal.Code == documents.ErrDocumentInvalid.Code {
		return false, nil
	}
	return err == nil, err
}

func invoiceDocument(ctx context.Context, i models.Invoice, key country.FormatKey) (country.Format, country.File, error) {
	format, ok := documents.Registry().Format(key)
	if !ok || !CapabilitiesFor(ValueOr(i.Supplier.V.Country, "")).SupportsFormat(key) {
		return country.Format{}, country.File{}, ErrFormatNotFound
	}
	var corrected *models.Invoice
	if i.CorrectedInvoiceID != nil {
		original, err := Find[models.Invoice](ctx, i.AccountID, *i.CorrectedInvoiceID)
		if err != nil {
			return format, country.File{}, err
		}
		corrected = &original
	}
	if err := withCurrentContacts(ctx, &i); err != nil {
		return format, country.File{}, err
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
			return format, country.File{}, err
		}
		calc.Advances = []models.InvoiceAdvance{{
			Number: proforma.Number, PaymentReference: proforma.PaymentReference, Total: i.Total,
		}}
	}
	file, err := documents.Export(ctx, calc, key)
	return format, file, err
}

type EInvoiceBlock struct {
	Context string `json:"context,omitempty"`
}

func InvoiceEInvoiceBlocked(i models.Invoice) *EInvoiceBlock {
	supplier := i.Supplier.V
	code := ValueOr(supplier.Country, "")
	if i.Draft || len(CapabilitiesFor(code).InvoiceFormats) == 0 || !supplierTaxNumberDue(supplier) {
		return nil
	}
	return &EInvoiceBlock{Context: documents.TaxNumberDueContext(code, supplier.VatMode)}
}

func withCurrentContacts(ctx context.Context, i *models.Invoice) error {
	company, err := CompanyOf(ctx, i.AccountID)
	if err != nil {
		return err
	}
	supplier := i.Supplier.V
	completeContact(&supplier, company.FullName, company.Phone, company.Email)
	completeAddress(&supplier, company.Street, company.City, company.Zip)
	i.Supplier = db.NewJSON(supplier)
	if i.ContactID == nil {
		return nil
	}
	contact, err := Find[models.Contact](ctx, i.AccountID, *i.ContactID)
	if errors.Is(err, ErrContactNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	client := i.Client.V
	completeContact(&client, contact.FullName, contact.Phone, contact.Email)
	if strings.EqualFold(ValueOr(client.Country, ""), contact.Country) {
		completeAddress(&client, contact.Street, contact.City, contact.Zip)
	}
	i.Client = db.NewJSON(client)
	return nil
}

func completeContact(p *models.PartySnapshot, fullName, phone, email *string) {
	if blank(p.FullName) {
		p.FullName = fullName
	}
	if blank(p.Phone) {
		p.Phone = phone
	}
	if blank(p.Email) {
		p.Email = email
	}
}

func completeAddress(p *models.PartySnapshot, street, city, zip *string) {
	if !blank(p.Street) || !blank(p.City) || !blank(p.Zip) {
		return
	}
	if blank(street) || blank(city) || blank(zip) {
		return
	}
	p.Street, p.City, p.Zip = street, city, zip
}

func blank(s *string) bool { return ValueOr(s, "") == "" }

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
