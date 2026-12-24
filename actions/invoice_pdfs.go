package actions

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/view"

	"app/models"
	"app/services"
	"app/support/documents"
)

func InvoiceHTML(ctx context.Context, i models.Invoice) ([]byte, error) {
	look, err := IssuedLookOf(ctx, i)
	if err != nil {
		return nil, err
	}
	return invoiceHTMLWith(ctx, i, look)
}

func invoiceHTMLWith(ctx context.Context, i models.Invoice, look models.Appearance) ([]byte, error) {
	company, err := CompanyOf(ctx, i.AccountID)
	if err != nil {
		return nil, err
	}
	return renderDocumentPage(ctx, company, documents.PageInput{Invoice: i, Appearance: look})
}

func renderDocumentPage(ctx context.Context, company models.Company, in documents.PageInput) ([]byte, error) {
	country := company.Country
	if c := in.Invoice.Supplier.V.Country; c != nil && *c != "" {
		country = *c
	}
	if in.Invoice.DocumentType == models.DocumentTypeCorrection && in.Invoice.CorrectedInvoiceID != nil {
		original, err := Find[models.Invoice](ctx, in.Invoice.AccountID, *in.Invoice.CorrectedInvoiceID)
		if err != nil {
			return nil, err
		}
		in.Corrects = &documents.Corrected{Number: original.Number, IssuedOn: original.IssuedOn}
	}
	in.RegistrationNote, in.LocalCurrency = company.RegistrationNote, CountryCurrency(country)
	page, err := documents.NewInvoicePage(ctx, in)
	if err != nil {
		return nil, err
	}
	if err := withAppearanceImages(ctx, &page, in.Appearance); err != nil {
		return nil, err
	}
	return view.Render(ctx, page.View(), page)
}

func withAppearanceImages(ctx context.Context, page *documents.InvoicePage, look models.Appearance) error {
	logo, err := imageDataURI(ctx, look.LogoFileID)
	if err != nil {
		return err
	}
	signature, err := imageDataURI(ctx, look.SignatureFileID)
	page.Logo, page.Signature = logo, signature
	return err
}

func InvoicePDF(ctx context.Context, i models.Invoice) ([]byte, string, error) {
	look, err := IssuedLookOf(ctx, i)
	if err != nil {
		return nil, "", err
	}
	html, err := invoiceHTMLWith(ctx, i, look)
	if err != nil {
		return nil, "", err
	}
	number := ValueOr(i.Number, "")
	if number == "" {
		number = documents.Slug(documents.TextsFor(ctx, i.Language).Draft)
	}
	data, name, err := documentPDF(ctx, html, i.AccountID, number, look)
	if err != nil {
		return nil, "", err
	}
	file, err := retainRendered(ctx, i, ExportedDocument{Data: data, Name: name, ContentType: "application/pdf"}, html)
	return file.Data, file.Name, err
}

func documentPDF(ctx context.Context, html []byte, accountID int64, number string, look models.Appearance) ([]byte, string, error) {
	account, err := model.Find[models.Account](ctx, accountID)
	if err != nil {
		return nil, "", err
	}
	pdf, err := services.From(ctx).Pdf.Convert(ctx, html)
	if err != nil {
		return nil, "", err
	}
	return pdf, documents.PdfFileName(number, account.Name, look.PdfNameWithSlug), nil
}
