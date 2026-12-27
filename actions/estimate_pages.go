package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"

	"app/languages"
	"app/models"
	"app/support/documents"
)

type PublicEstimate struct {
	Estimate    models.EstimateView `json:"estimate"`
	Attachments []models.FileRef    `json:"attachments"`
}

func EstimateHTML(ctx context.Context, e models.Estimate) ([]byte, error) {
	stored, err := AppearanceOf(ctx, e.AccountID)
	if err != nil {
		return nil, err
	}
	return estimateHTMLWith(ctx, e, stored)
}

func estimateWithCurrentAddress(e models.Estimate, company models.Company) models.Estimate {
	e.Supplier.V.Street = company.Street
	e.Supplier.V.City = company.City
	e.Supplier.V.Zip = company.Zip
	e.Supplier.V.Country = &company.Country
	return e
}

func estimateHTMLWith(ctx context.Context, e models.Estimate, stored models.Appearance) ([]byte, error) {
	company, err := CompanyOf(ctx, e.AccountID)
	if err != nil {
		return nil, err
	}
	look := models.DefaultAppearance(e.AccountID)
	look.LogoFileID, look.SignatureFileID = stored.LogoFileID, stored.SignatureFileID
	e = estimateWithCurrentAddress(e, company)
	return renderDocumentPage(ctx, company, documents.PageInput{
		Invoice: estimateAsInvoice(e, look.Theme), Appearance: look,
		Estimate: &documents.PageEstimate{ExpiresOn: e.ExpiresOn, Quote: e.DocumentType == models.EstimateTypeQuote},
	}, nil)
}

func EstimatePDF(ctx context.Context, e models.Estimate) ([]byte, string, error) {
	source, err := estimatePDFSource(ctx, e)
	if err != nil {
		return nil, "", err
	}
	file, err := source.render(ctx, nil)
	return file.Data, file.Name, err
}

func estimatePDFSource(ctx context.Context, e models.Estimate) (documentSource, error) {
	stored, err := AppearanceOf(ctx, e.AccountID)
	if err != nil {
		return documentSource{}, err
	}
	html, err := estimateHTMLWith(ctx, e, stored)
	if err != nil {
		return documentSource{}, err
	}
	number := ValueOr(e.Number, "")
	if number == "" {
		number = documents.Slug(lang.Get(languages.In(ctx, e.Language.Tag()), "documents.estimate"))
	}
	return documentPDFSource(ctx, html, e.AccountID, number, stored)
}

func EstimateByToken(ctx context.Context, token string) (models.Estimate, error) {
	e, err := model.Query[models.Estimate]().WhereEq("token", token).Scope(models.Issued[models.Estimate]).First(ctx)
	if db.IsNotFound(err) {
		return models.Estimate{}, ErrEstimateNotFound
	}
	return e, err
}

func MarkEstimateViewed(ctx context.Context, e models.Estimate, viewer *models.User) error {
	if e.ViewedAt != nil {
		return nil
	}
	if member, err := isMemberOf(ctx, viewer, e.AccountID); err != nil || member {
		return err
	}
	_, err := db.Table("estimates").WhereEq("account_id", e.AccountID).WhereEq("id", e.ID).WhereNull("viewed_at").
		Update(ctx, db.Values{"viewed_at": date.Now(ctx)})
	return err
}

func PublicEstimateOf(ctx context.Context, e models.Estimate) (PublicEstimate, error) {
	ctx, err := WithAccountLocation(ctx, e.AccountID)
	if err != nil {
		return PublicEstimate{}, err
	}
	attachments, err := AttachmentsOf(ctx, EstimateFiles(e.ID))
	if err != nil {
		return PublicEstimate{}, err
	}
	company, err := CompanyOf(ctx, e.AccountID)
	if err != nil {
		return PublicEstimate{}, err
	}
	v, err := EstimateViewOf(ctx, estimateWithCurrentAddress(e, company))
	if err != nil {
		return PublicEstimate{}, err
	}
	v.PrivateNote = nil
	return PublicEstimate{Estimate: v, Attachments: attachments}, nil
}

func estimateAsInvoice(e models.Estimate, theme models.Theme) models.Invoice {
	return models.Invoice{
		AccountID: e.AccountID, DocumentType: models.DocumentTypeInvoice, Number: e.Number, Status: models.InvoiceOpen,
		IssuedOn: e.IssuedOn, DueOn: e.ExpiresOn, PaymentMethod: models.PaymentMethodBank, HideBankAccount: true,
		Currency: e.Currency, ExchangeRate: e.ExchangeRate, Language: e.Language, IbanVisibility: models.IbanAutomatically,
		OrderNumber: e.OrderNumber, Theme: theme, Note: e.Note, FooterNote: e.FooterNote, RoundTotal: e.RoundTotal,
		VatPriceMode: e.VatPriceMode, Lines: e.Lines, LineSummaries: e.LineSummaries, Supplier: e.Supplier, Client: e.Client,
		Subtotal: e.Subtotal, VatTotal: e.VatTotal, Rounding: e.Rounding, Total: e.Total, VatRows: e.VatRows, TotalLocal: e.TotalLocal,
	}
}
