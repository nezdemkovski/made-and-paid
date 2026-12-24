package actions

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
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

type CashVoucherQuery struct {
	PaymentID *int64 `json:"cash_payment_id,omitempty"`
}

func (filter CashVoucherQuery) payment(ctx context.Context, k paymentKind, accountID, id int64) (*CashVoucher, error) {
	q := db.Table(k.payments+" as p").Join("bank_accounts as b", "b.id", "=", "p.bank_account_id").
		WhereEq("p."+k.documentID, id).
		WhereEq("b.account_id", accountID).WhereEq("b.kind", models.BankAccountKindCash)
	if filter.PaymentID != nil {
		q = q.WhereEq("p.id", *filter.PaymentID)
	}
	row, err := q.SelectRaw("coalesce(p.account_amount, p.amount) as amount, b.currency, p.paid_on as date").
		OrderByDesc("p.paid_on").OrderByDesc("p.id").First[struct {
		Amount   numeric.Decimal `db:"amount"`
		Currency string          `db:"currency"`
		Date     date.Date       `db:"date"`
	}](ctx)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &CashVoucher{Amount: row.Amount, Currency: row.Currency, Date: row.Date}, nil
}

func (v *CashVoucher) complete(ctx context.Context, accountID int64, language models.Language, issuer models.PartySnapshot) (*CashVoucher, error) {
	v.Language, v.Issuer = language, issuer
	v.AmountInWords = documents.AmountInWords(v.Amount, v.Currency, language)
	stamp, err := signatureStamp(ctx, accountID)
	v.Stamp = stamp
	return v, err
}

func (filter CashVoucherQuery) ExpenseCashVoucher(ctx context.Context, e models.Expense) (*CashVoucher, error) {
	v, err := filter.payment(ctx, expensePaymentKind, e.AccountID, e.ID)
	if err != nil || v == nil {
		return nil, err
	}
	dc, err := formContextOf(ctx, e.AccountID)
	if err != nil {
		return nil, err
	}
	issuer, err := supplierOfCompany(ctx, dc.company)
	if err != nil {
		return nil, err
	}
	return v.complete(ctx, e.AccountID, dc.settings.Language, issuer)
}

func (filter CashVoucherQuery) InvoiceCashReceipt(ctx context.Context, i models.Invoice) (*CashVoucher, error) {
	v, err := filter.payment(ctx, invoicePaymentKind, i.AccountID, i.ID)
	if err != nil || v == nil {
		return nil, err
	}
	return v.complete(ctx, i.AccountID, i.Language, i.Supplier.V)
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
