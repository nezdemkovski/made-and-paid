package actions

import (
	"context"
	"errors"

	"github.com/invopop/gobl/currency"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/apierr"
	"app/support/money"
	"app/support/tax/reports"
)

var (
	errPaymentPrecision           = apierr.BadRequest("PAYMENT_PRECISION_INVALID", "Use the number of decimal places supported by this currency.")
	errPaymentCurrency            = apierr.BadRequest("PAYMENT_ACCOUNT_CURRENCY", "The account must be in the document's currency or be its own bank account").On("bank_account_id")
	errPaymentAccountAmount       = apierr.BadRequest("PAYMENT_ACCOUNT_AMOUNT_REQUIRED", "Enter the amount in the account's currency").On("account_amount")
	errPaymentLocalAmountRequired = apierr.BadRequest("PAYMENT_LOCAL_AMOUNT_REQUIRED", "There is no exchange rate for the payment date. Enter the amount in local currency.").On("local_amount")
)

type PaymentAccount struct {
	ID       int64                  `json:"id"`
	Name     string                 `json:"name"`
	Currency string                 `json:"currency"`
	Kind     models.BankAccountKind `json:"kind"`
	Number   *string                `json:"number"`
	IBAN     *string                `json:"iban"`
	Foreign  bool                   `json:"foreign"`
}

func PaymentAccountsOf(ctx context.Context, accountID int64, currency string, own *int64) ([]PaymentAccount, error) {
	return paymentAccounts(ctx, accountID, currency, own, "")
}

func paymentAccounts(ctx context.Context, accountID int64, currency string, own *int64, domesticBankCurrency string) ([]PaymentAccount, error) {
	list, err := model.Query[models.BankAccount]().WhereEq("account_id", accountID).
		WhereGroup(func(q *model.Builder[models.BankAccount]) *model.Builder[models.BankAccount] {
			q = q.WhereEq("active", true).WhereEq("currency", currency)
			if domesticBankCurrency != "" {
				q = q.OrWhereGroup(func(bank *model.Builder[models.BankAccount]) *model.Builder[models.BankAccount] {
					return bank.WhereEq("active", true).WhereEq("kind", models.BankAccountKindBank).WhereEq("currency", domesticBankCurrency)
				})
			}
			if own != nil {
				q = q.OrWhereEq("id", *own)
			}
			return q
		}).
		OrderByDesc("is_default").OrderBy("kind").OrderBy("id").Get(ctx)
	out := make([]PaymentAccount, 0, len(list))
	for _, a := range list {
		out = append(out, PaymentAccount{
			ID: a.ID, Name: a.Name, Currency: a.Currency, Kind: a.Kind, Number: a.Number, IBAN: a.IBAN, Foreign: a.Currency != currency,
		})
	}
	return out, err
}

func expenseOwnBankAccount(ctx context.Context, accountID int64) (*int64, error) {
	list, err := ActiveBankAccounts(ctx, accountID)
	if err != nil || len(list) == 0 {
		return nil, err
	}
	return &list[0].ID, nil
}

type paymentInput struct {
	Currency                   string
	Rate                       numeric.Decimal
	PaidOn                     date.Date
	Amount                     numeric.Decimal
	Own, Bank                  *int64
	Expense                    bool
	AccountAmount, LocalAmount *numeric.Decimal
}

type paymentAmounts struct {
	Document    numeric.Decimal
	Bank, Local *numeric.Decimal
}

func paymentAmountsOf(ctx context.Context, accountID int64, in paymentInput) (paymentAmounts, error) {
	var out paymentAmounts
	if in.Amount.IsZero() {
		return out, errNegativePayment
	}
	if !money.FitsCurrency(in.Amount, in.Currency) {
		return out, errPaymentPrecision.On("amount")
	}
	out.Document = money.WithPrecision(in.Amount, in.Currency)
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return out, err
	}
	if in.LocalAmount != nil && !money.FitsCurrency(*in.LocalAmount, local) {
		return out, errPaymentPrecision.On("local_amount")
	}
	bankCurrency := in.Currency
	if in.Bank != nil {
		account, err := findForUpdate[models.BankAccount](ctx, accountID, *in.Bank)
		if err != nil {
			return out, errPaymentBankAccount
		}
		bankCurrency = account.Currency
		domesticBank := in.Expense && account.Active && account.Kind == models.BankAccountKindBank && bankCurrency == local
		if bankCurrency != in.Currency && !domesticBank && (in.Own == nil || *in.Own != account.ID) {
			return out, errPaymentCurrency
		}
	}
	if in.AccountAmount != nil && !money.FitsCurrency(*in.AccountAmount, bankCurrency) {
		return out, errPaymentPrecision.On("account_amount")
	}
	if bankCurrency != in.Currency {
		if in.AccountAmount == nil || in.AccountAmount.IsZero() {
			return out, errPaymentAccountAmount
		}
		if in.AccountAmount.Sign() != in.Amount.Sign() {
			return out, apierr.BadRequest("PAYMENT_ACCOUNT_AMOUNT_INVALID", "The bank amount must have the same sign as the payment").On("account_amount")
		}
		out.Bank = new(money.WithPrecision(*in.AccountAmount, bankCurrency))
	}
	if in.Currency == local {
		return out, nil
	}
	if bankCurrency == local {
		out.Local = out.Bank
		return out, nil
	}
	if in.LocalAmount != nil {
		if in.LocalAmount.Sign() != in.Amount.Sign() {
			return out, apierr.BadRequest("PAYMENT_LOCAL_AMOUNT_INVALID", "Enter the payment amount in local currency").On("local_amount")
		}
		out.Local = new(money.WithPrecision(*in.LocalAmount, local))
		return out, nil
	}
	in.Amount = out.Document
	out.Local, err = localPaymentAmount(ctx, accountID, local, in)
	return out, err
}

func localPaymentAmount(ctx context.Context, accountID int64, local string, in paymentInput) (*numeric.Decimal, error) {
	amount, err := money.ToAmount(in.Amount)
	if err != nil {
		return nil, err
	}
	day := in.PaidOn
	if today := models.Today(ctx); day.After(today) {
		day = today
	}
	lookup, err := exchangeRateIn(ctx, accountID, local, in.Currency, &day)
	if errors.Is(err, errExchangeRateUnavailable) {
		return nil, errExchangeRateUnavailable.On("local_amount")
	}
	if err != nil {
		return nil, err
	}
	rate := in.Rate
	switch {
	case lookup.Rate != nil:
		rate = *lookup.Rate
	case !lookup.currencyUnlisted && CurrentCapabilities(ctx).DailyExchangeRates:
		return nil, errPaymentLocalAmountRequired
	}
	converted := reports.LocalAmount(reports.Conversion{Amount: amount, Rate: money.MustAmount(rate), Currency: currency.Code(local)})
	return new(money.FromAmount(converted.Amount)), nil
}
