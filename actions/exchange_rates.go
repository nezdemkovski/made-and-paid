package actions

import (
	"context"
	"slices"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/support/apierr"
)

var errExchangeRateExists = apierr.Conflict("EXCHANGE_RATE_EXISTS", "A fixed rate for this currency already exists").On("currency")

type ExchangeRateForm struct {
	ValidFrom  *date.Date      `json:"valid_from"`
	ValidUntil *date.Date      `json:"valid_until"`
	Currency   string          `json:"currency" transform:"uppercase"`
	Rate       numeric.Decimal `json:"rate"`
}

func (f *ExchangeRateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Currency, rule.Required, rule.Func(ValidCurrency)),
		rule.Field(&f.Rate, rule.Required, positiveRate{}),
	)
}

type ExchangeRateChange struct {
	ValidFrom  validation.Sometimes[*date.Date] `json:"valid_from"`
	ValidUntil validation.Sometimes[*date.Date] `json:"valid_until"`
	Rate       numeric.Decimal                  `json:"rate"`
}

func (f *ExchangeRateChange) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Rate, rule.Required, positiveRate{}))
}

type positiveRate struct{}

func (positiveRate) Validate(_ context.Context, field validation.Field) error {
	if d, ok := field.Value.(numeric.Decimal); ok && d.Sign() <= 0 {
		return field.Fail("validation.rate_positive")
	}
	return nil
}

type ExchangeRates struct {
	Rates     []models.ExchangeRate
	Available []string
}

func ExchangeRatesOf(ctx context.Context, accountID int64) (ExchangeRates, error) {
	rates, err := model.Query[models.ExchangeRate]().Scope(models.InAccount[models.ExchangeRate](accountID)).OrderBy("currency").OrderBy("valid_from").Get(ctx)
	if err != nil {
		return ExchangeRates{}, err
	}
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return ExchangeRates{}, err
	}
	available := []string{}
	for _, c := range models.Currencies {
		if c != local && !slices.ContainsFunc(rates, func(x models.ExchangeRate) bool { return x.Currency == c && x.ValidFrom == nil }) {
			available = append(available, c)
		}
	}
	return ExchangeRates{Rates: rates, Available: available}, nil
}

func validateRatePeriod(from, until *date.Date) error {
	if (from == nil) != (until == nil) || (from != nil && (from.IsZero() || until.IsZero() || until.Before(*from))) {
		return apierr.BadRequest("EXCHANGE_RATE_PERIOD_INVALID", "Enter both dates with the end on or after the start, or leave both blank").On("valid_until")
	}
	return nil
}

func StoreExchangeRate(ctx context.Context, accountID int64, f ExchangeRateForm) (int64, error) {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return 0, err
	}
	if f.Currency == local {
		return 0, &web.InputError{Fields: validation.Errors{{Field: "currency", Messages: []string{lang.Get(ctx, "validation.local_currency_rate")}}}}
	}
	if err := validateRatePeriod(f.ValidFrom, f.ValidUntil); err != nil {
		return 0, err
	}
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		rate := models.ExchangeRate{AccountID: accountID, Currency: f.Currency, Rate: f.Rate, ValidFrom: f.ValidFrom, ValidUntil: f.ValidUntil}
		if err := checkRateWindow(ctx, rate, rate.ValidFrom, rate.ValidUntil); err != nil {
			return 0, err
		}
		err := model.Create(ctx, &rate)
		return rate.ID, err
	})
}

func checkRateWindow(ctx context.Context, rate models.ExchangeRate, from, until *date.Date) error {
	if _, err := model.Query[models.Account]().LockForUpdate().Find(ctx, rate.AccountID); err != nil {
		return err
	}
	q := model.Query[models.ExchangeRate]().WhereEq("account_id", rate.AccountID).WhereEq("currency", rate.Currency).WhereNe("id", rate.ID)
	if from != nil {
		q = q.WhereRaw("(valid_from is null or (valid_from <= ? and valid_until >= ?))", *until, *from)
	}
	found, err := q.Exists(ctx)
	if err != nil || !found {
		return err
	}
	if rate.ID == 0 {
		return errExchangeRateExists
	}
	return apierr.Conflict("EXCHANGE_RATE_EXISTS", "Choose a period that does not overlap another fixed rate.").On("valid_until")
}

func ChangeExchangeRate(ctx context.Context, accountID, id int64, f ExchangeRateChange) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		rate, err := findForUpdate[models.ExchangeRate](ctx, accountID, id)
		if err != nil {
			return err
		}
		from, until := orStored(f.ValidFrom, rate.ValidFrom), orStored(f.ValidUntil, rate.ValidUntil)
		if err := validateRatePeriod(from, until); err != nil {
			return err
		}
		if err := checkRateWindow(ctx, rate, from, until); err != nil {
			return err
		}
		return model.Update(ctx, &rate, db.Values{"rate": f.Rate, "valid_from": from, "valid_until": until})
	})
}

func DeleteExchangeRate(ctx context.Context, accountID, id int64) error {
	rate, err := Find[models.ExchangeRate](ctx, accountID, id)
	if err != nil {
		return err
	}
	return model.Delete(ctx, &rate)
}
