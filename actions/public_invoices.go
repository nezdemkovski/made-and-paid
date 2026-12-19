package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/urls"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/tax/country"
)

const siblingsShown = 5

var ErrSpaydMissing = apierr.NotFound("INVOICE_SPAYD_MISSING", "The invoice has no QR payment")

type PublicInvoiceSibling struct {
	Number        *string              `json:"number"`
	Token         string               `json:"token"`
	Total         numeric.Decimal      `json:"total"`
	Currency      string               `json:"currency"`
	DisplayStatus models.DisplayStatus `json:"display_status"`
	DocumentType  models.DocumentType  `json:"document_type"`
}

type PublicInvoice struct {
	Invoice       models.InvoiceView       `json:"invoice"`
	OtherInvoices []PublicInvoiceSibling   `json:"other_invoices"`
	History       models.WebinvoiceHistory `json:"history"`
	PaymentCode   *string                  `json:"payment_code"`
	Attachments   []models.FileRef         `json:"attachments"`
}

func InvoiceByToken(ctx context.Context, token string) (models.Invoice, error) {
	i, err := model.Query[models.Invoice]().WhereEq("token", token).Scope(models.Issued[models.Invoice]).First(ctx)
	if db.IsNotFound(err) {
		return models.Invoice{}, ErrInvoiceNotFound
	}
	return i, err
}

func MarkInvoiceViewed(ctx context.Context, i models.Invoice, viewer *models.User) error {
	if i.ViewedAt != nil {
		return nil
	}
	if member, err := isMemberOf(ctx, viewer, i.AccountID); err != nil || member {
		return err
	}
	_, err := db.Table("invoices").WhereEq("account_id", i.AccountID).WhereEq("id", i.ID).WhereNull("viewed_at").
		Update(ctx, db.Values{"viewed_at": date.Now(ctx)})
	return err
}

func isMemberOf(ctx context.Context, viewer *models.User, accountID int64) (bool, error) {
	if viewer == nil {
		return false, nil
	}
	return model.Query[models.Membership]().
		WhereEq("user_id", viewer.ID).WhereEq("account_id", accountID).WhereNotNull("accepted_at").Exists(ctx)
}

func PublicInvoiceOf(ctx context.Context, i models.Invoice) (PublicInvoice, error) {
	ctx, err := WithAccountLocation(ctx, i.AccountID)
	if err != nil {
		return PublicInvoice{}, err
	}
	history, siblings, err := invoiceHistory(ctx, i)
	if err != nil {
		return PublicInvoice{}, err
	}
	code, err := InvoicePaymentCodeOf(ctx, i)
	if err != nil {
		return PublicInvoice{}, err
	}
	var paymentCode *string
	if code != nil {
		paymentCode = &code.Text
	}
	attachments, err := AttachmentsOf(ctx, InvoiceFiles(i.ID))
	if err != nil {
		return PublicInvoice{}, err
	}
	invoice, err := InvoiceViewOf(ctx, i)
	if err != nil {
		return PublicInvoice{}, err
	}
	invoice.PrivateNote = nil
	return PublicInvoice{
		Invoice: invoice, OtherInvoices: siblings, History: history, PaymentCode: paymentCode, Attachments: attachments,
	}, nil
}

func InvoiceViewOf(ctx context.Context, i models.Invoice) (models.InvoiceView, error) {
	v := i.View(models.Today(ctx))
	var err error
	v.PublicURL, err = PublicInvoiceURL(ctx, i)
	return v, err
}

func PublicInvoiceURL(ctx context.Context, i models.Invoice) (string, error) {
	return urls.Route(ctx, "public-invoices.show", "token", i.Token)
}

func InvoicePaymentCodeOf(ctx context.Context, i models.Invoice) (*country.EncodedPaymentCode, error) {
	look, err := IssuedLookOf(ctx, i)
	if err != nil {
		return nil, err
	}
	return documents.InvoicePaymentCode(i, documents.QrMessage(i, look.InvoiceQrMessage)), nil
}

func invoiceHistory(ctx context.Context, i models.Invoice) (models.WebinvoiceHistory, []PublicInvoiceSibling, error) {
	look, err := AppearanceOf(ctx, i.AccountID)
	if err != nil {
		return "", nil, err
	}
	mode := look.WebinvoiceHistory
	if i.ContactID != nil {
		if c, err := Find[models.Contact](ctx, i.AccountID, *i.ContactID); err == nil && c.WebinvoiceHistory != nil {
			mode = *c.WebinvoiceHistory
		}
	}
	siblings := []PublicInvoiceSibling{}
	if mode == models.WebinvoiceHistoryNone || i.ContactID == nil {
		return mode, siblings, nil
	}
	query := model.Query[models.Invoice]().WhereEq("account_id", i.AccountID).WhereEq("contact_id", *i.ContactID).
		Scope(models.Issued[models.Invoice]).WhereNe("id", i.ID).WhereNe("status", models.InvoiceCancelled).
		OrderByDesc("issued_on").OrderByDesc("id")
	if mode == models.WebinvoiceHistoryLast5 {
		query = query.Limit(siblingsShown)
	}
	rows, err := query.Get(ctx)
	if err != nil {
		return "", nil, err
	}
	today := models.Today(ctx)
	for _, r := range rows {
		siblings = append(siblings, PublicInvoiceSibling{
			Number: r.Number, Token: r.Token, Total: r.Total, Currency: r.Currency,
			DisplayStatus: r.DisplayStatus(today), DocumentType: r.DocumentType,
		})
	}
	return mode, siblings, nil
}
