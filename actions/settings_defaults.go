package actions

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/identity"
	"app/models"
	"app/services"
	"app/support/apierr"
)

var (
	errSeriesDefault       = apierr.BadRequest("NUMBER_SERIES_DEFAULT", "The default number series cannot be deleted")
	errBankAccountInactive = apierr.BadRequest("BANK_ACCOUNT_INACTIVE", "An inactive account cannot be the default").On("is_default")
	errBankAccountDefault  = apierr.BadRequest("BANK_ACCOUNT_DEFAULT", "The default account cannot be deleted")
	errBankAccountInUse    = apierr.BadRequest("BANK_ACCOUNT_IN_USE", "The account is used on documents or has payments")
)

func CreateNumberSeries(ctx context.Context, s *models.NumberSeries) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := EnsureDefaultSeries(ctx, s.AccountID); err != nil {
			return err
		}
		if s.IsDefault {
			if err := clearDefaultSeries(ctx, s.AccountID, s.Type); err != nil {
				return err
			}
		}
		return model.Create(ctx, s)
	})
}

func ChangeNumberSeries(ctx context.Context, s models.NumberSeries, format *string, makeDefault bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		s, err := findForUpdate[models.NumberSeries](ctx, s.AccountID, s.ID)
		if err != nil {
			return err
		}
		values := db.Values{}
		if format != nil {
			values["format"] = *format
		}
		if makeDefault {
			if err := clearDefaultSeries(ctx, s.AccountID, s.Type); err != nil {
				return err
			}
			values["is_default"] = true
		}
		if len(values) == 0 {
			return nil
		}
		return model.Update(ctx, &s, values)
	})
}

func DeleteNumberSeries(ctx context.Context, s models.NumberSeries) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		s, err := findForUpdate[models.NumberSeries](ctx, s.AccountID, s.ID)
		if err != nil {
			return err
		}

		if s.IsDefault {
			return errSeriesDefault
		}
		return model.Delete(ctx, &s)
	})
}

func clearDefaultSeries(ctx context.Context, accountID int64, t models.NumberSeriesType) error {
	_, err := model.Query[models.NumberSeries]().WhereEq("account_id", accountID).WhereEq("type", t).Update(ctx, db.Values{"is_default": false})
	return err
}

type BankAccountForm struct {
	Name           string           `json:"name"`
	Number         *string          `json:"number,omitempty"`
	IBAN           *string          `json:"iban,omitempty" transform:"uppercase"`
	SwiftBIC       *string          `json:"swift_bic,omitempty" transform:"uppercase"`
	Currency       string           `json:"currency" transform:"uppercase"`
	IsDefault      bool             `json:"is_default,omitempty"`
	InitialBalance *numeric.Decimal `json:"initial_balance,omitempty"`
}

func (f *BankAccountForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Currency, rule.Required, rule.Func(ValidCurrency)),
		rule.Field(&f.IBAN, rule.Func(ValidIBAN)),
		rule.Field(&f.SwiftBIC, rule.Func(ValidBIC)),
	)
}

func CreateBankAccount(ctx context.Context, accountID int64, form BankAccountForm) (models.BankAccount, error) {
	balance, err := openingBalance(ValueOr(form.InitialBalance, numeric.Decimal{}), form.Currency)
	if err != nil {
		return models.BankAccount{}, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (models.BankAccount, error) {
		existing, err := ActiveBankAccounts(ctx, accountID)
		if err != nil {
			return models.BankAccount{}, err
		}
		a := models.BankAccount{
			AccountID: accountID, Name: form.Name, Number: form.Number, IBAN: form.IBAN, SwiftBIC: form.SwiftBIC,
			Currency: form.Currency, Kind: models.BankAccountKindBank, BalanceVisibility: models.BalanceDoNotRecord, Pairing: true, Active: true,
			InitialBalance: balance, IsDefault: form.IsDefault || len(existing) == 0,
		}
		if a.IsDefault {
			if err := clearDefaultBankAccount(ctx, accountID); err != nil {
				return models.BankAccount{}, err
			}
		}
		err = model.Create(ctx, &a)
		return a, err
	})
}

func ChangeBankAccount(ctx context.Context, a models.BankAccount, form BankAccountForm) error {
	values := db.Values{"name": form.Name, "number": form.Number, "iban": form.IBAN, "swift_bic": form.SwiftBIC, "currency": form.Currency}
	return db.Transaction(ctx, func(ctx context.Context) error {
		a, err := findForUpdate[models.BankAccount](ctx, a.AccountID, a.ID)
		if err != nil {
			return err
		}
		if form.IsDefault && !a.Active {
			return errBankAccountInactive
		}
		if err := RefuseCurrencyChange(ctx, a, form.Currency); err != nil {
			return err
		}
		balance, err := openingBalance(ValueOr(form.InitialBalance, a.InitialBalance), form.Currency)
		if err != nil {
			return err
		}
		values["initial_balance"] = balance
		if form.IsDefault {
			if err := clearDefaultBankAccount(ctx, a.AccountID); err != nil {
				return err
			}
			values["is_default"] = true
		}
		return model.Update(ctx, &a, values)
	})
}

func DeleteBankAccount(ctx context.Context, a models.BankAccount) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		a, err := findForUpdate[models.BankAccount](ctx, a.AccountID, a.ID)
		if err != nil {
			return err
		}

		if a.IsDefault {
			return errBankAccountDefault
		}
		movements, invoices, err := BankAccountUsage(ctx, a.ID)
		if err != nil {
			return err
		}
		if movements > 0 || invoices > 0 {
			return errBankAccountInUse
		}
		if err := model.Delete(ctx, &a); err != nil {
			if apierr.IsForeignKeyViolation(err) {
				return errBankAccountInUse
			}
			return err
		}
		return nil
	})
}

func clearDefaultBankAccount(ctx context.Context, accountID int64) error {
	_, err := model.Query[models.BankAccount]().
		WhereEq("account_id", accountID).WhereEq("kind", models.BankAccountKindBank).Update(ctx, db.Values{"is_default": false})
	return err
}

func MakeDefaultMembership(ctx context.Context, userID, membershipID int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Membership]().WhereEq("user_id", userID).Update(ctx, db.Values{"is_default": false}); err != nil {
			return err
		}
		_, err := model.Query[models.Membership]().WhereEq("id", membershipID).Update(ctx, db.Values{"is_default": true})
		return err
	})
}

func CanSignUp(ctx context.Context, form identity.SignUp) (bool, error) {
	if form.Invitation != "" {
		return InvitationAllows(ctx, form.Invitation, form.Email)
	}
	return services.From(ctx).AllowSignUp, nil
}
