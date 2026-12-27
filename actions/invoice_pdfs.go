package actions

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/view"

	"app/languages"
	"app/models"
	"app/support/documents"
)

func InvoiceHTML(ctx context.Context, i models.Invoice) ([]byte, error) {
	look, err := IssuedLookOf(ctx, i)
	if err != nil {
		return nil, err
	}
	return invoiceHTMLWith(ctx, i, look, nil)
}

func invoiceHTMLWith(ctx context.Context, i models.Invoice, look models.Appearance, source *documentSource) ([]byte, error) {
	company, err := CompanyOf(ctx, i.AccountID)
	if err != nil {
		return nil, err
	}
	return renderDocumentPage(ctx, company, documents.PageInput{Invoice: i, Appearance: look}, source)
}

func renderDocumentPage(ctx context.Context, company models.Company, in documents.PageInput, source *documentSource) ([]byte, error) {
	country := company.Country
	if c := in.Invoice.Supplier.V.Country; c != nil && *c != "" {
		country = *c
	}
	if in.Corrects == nil && in.Invoice.DocumentType == models.DocumentTypeCorrection && in.Invoice.CorrectedInvoiceID != nil {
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
	ctx = languages.In(ctx, in.Invoice.Language.Tag())
	if source != nil {
		html, err := view.Render(ctx, page.View(), page)
		if err != nil {
			return nil, err
		}
		hash := sha256.New()
		if err := json.NewEncoder(hash).Encode([]any{source.fingerprint(), sha256.Sum256(html), in.Appearance.LogoFileID, in.Appearance.SignatureFileID}); err != nil {
			return nil, err
		}
		source.inputs = fmt.Sprintf("%x", hash.Sum(nil))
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
	source, err := invoicePDFSource(ctx, i)
	if err != nil {
		return nil, "", err
	}
	file, err := source.render(ctx, &i)
	return file.Data, file.Name, err
}

func invoicePDFSource(ctx context.Context, i models.Invoice) (documentSource, error) {
	look, err := IssuedLookOf(ctx, i)
	if err != nil {
		return documentSource{}, err
	}
	number := ValueOr(i.Number, "")
	if number == "" {
		number = documents.Slug(lang.Get(languages.In(ctx, i.Language.Tag()), "documents.draft"))
	}
	source, err := documentPDFSource(ctx, nil, i.AccountID, number, look)
	if err != nil {
		return documentSource{}, err
	}
	source.html, err = invoiceHTMLWith(ctx, i, look, &source)
	return source, err
}

func documentPDFSource(ctx context.Context, html []byte, accountID int64, number string, look models.Appearance) (documentSource, error) {
	account, err := model.Find[models.Account](ctx, accountID)
	if err != nil {
		return documentSource{}, err
	}
	return documentSource{name: documents.PdfFileName(number, account.Name, look.PdfNameWithSlug), contentType: "application/pdf", html: html}, nil
}
