package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/documents"
)

type CashVoucher struct {
	Language      models.Language      `json:"language"`
	Amount        numeric.Decimal      `json:"amount"`
	Currency      string               `json:"currency"`
	AmountInWords string               `json:"amount_in_words"`
	Date          date.Date            `json:"date"`
	Issuer        models.PartySnapshot `json:"issuer"`
	Stamp         *string              `json:"stamp"`
}

func ExpenseCashVoucher(ctx context.Context, e models.Expense) (CashVoucher, error) {
	on := e.IssuedOn
	if e.PaidOn != nil {
		on = *e.PaidOn
	}
	dc, err := formContextOf(ctx, e.AccountID)
	if err != nil {
		return CashVoucher{}, err
	}
	issuer, err := supplierOfCompany(ctx, dc.company)
	if err != nil {
		return CashVoucher{}, err
	}
	language := dc.settings.Language
	stamp, err := signatureStamp(ctx, e.AccountID)
	return CashVoucher{
		Language: language, Amount: e.Total, Currency: e.Currency, Date: on, Issuer: issuer, Stamp: stamp,
		AmountInWords: documents.AmountInWords(e.Total, e.Currency, language),
	}, err
}

func InvoiceCashReceipt(ctx context.Context, i models.Invoice, payments []InvoicePaymentView) (CashVoucher, error) {
	amount := i.Payable
	if i.PaidAmount.Sign() > 0 {
		amount = i.PaidAmount
	}
	on := i.IssuedOn
	if i.PaidOn != nil {
		on = *i.PaidOn
	}
	for n, p := range payments {
		if n == 0 || p.PaidOn.After(on) {
			on = p.PaidOn
		}
	}
	stamp, err := signatureStamp(ctx, i.AccountID)
	return CashVoucher{
		Language: i.Language, Amount: amount, Currency: i.Currency, Date: on, Issuer: i.Supplier.V, Stamp: stamp,
		AmountInWords: documents.AmountInWords(amount, i.Currency, i.Language),
	}, err
}

func signatureStamp(ctx context.Context, accountID int64) (*string, error) {
	look, err := AppearanceOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	uri, err := imageDataURI(ctx, look.SignatureFileID)
	if err != nil || uri == "" {
		return nil, err
	}
	stamp := string(uri)
	return &stamp, nil
}
