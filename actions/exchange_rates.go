package actions

import (
	"context"
	"slices"

	"go.laravel.com/db"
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
	Currency string          `json:"currency" transform:"uppercase"`
	Rate     numeric.Decimal `json:"rate"`
}

func (f *ExchangeRateForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Currency, rule.Required, rule.Func(ValidCurrency)),
		rule.Field(&f.Rate, rule.Required, positiveRate{}),
	)
}

type ExchangeRateChange struct {
	Rate numeric.Decimal `json:"rate"`
}

func (f *ExchangeRateChange) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Rate, rule.Required, positiveRate{}))
}

type positiveRate struct{}

func (positiveRate) Validate(_ context.Context, field validation.Field) error {
	if d, ok := field.Value.(numeric.Decimal); ok && d.Sign() <= 0 {
		return field.Fail("The rate must be positive.")
	}
	return nil
}

type ExchangeRates struct {
	Rates     []models.ExchangeRate
	Available []string
}

func ExchangeRatesOf(ctx context.Context, accountID int64) (ExchangeRates, error) {
	rates, err := model.Query[models.ExchangeRate]().Scope(models.InAccount[models.ExchangeRate](accountID)).OrderBy("currency").Get(ctx)
	if err != nil {
		return ExchangeRates{}, err
	}
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return ExchangeRates{}, err
	}
	available := []string{}
	for _, c := range models.Currencies {
		if c != local && !slices.ContainsFunc(rates, func(x models.ExchangeRate) bool { return x.Currency == c }) {
			available = append(available, c)
		}
	}
	return ExchangeRates{Rates: rates, Available: available}, nil
}

func StoreExchangeRate(ctx context.Context, accountID int64, f ExchangeRateForm) (int64, error) {
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return 0, err
	}
	if f.Currency == local {
		return 0, &web.InputError{Fields: validation.Errors{{Field: "currency", Messages: []string{"The local currency cannot have a fixed rate."}}}}
	}
	rate := models.ExchangeRate{AccountID: accountID, Currency: f.Currency, Rate: f.Rate}
	if err := model.Create(ctx, &rate); err != nil {
		if db.IsUniqueViolation(err) {
			return 0, errExchangeRateExists
		}
		return 0, err
	}
	return rate.ID, nil
}

func ChangeExchangeRate(ctx context.Context, accountID, id int64, f ExchangeRateChange) error {
	rate, err := Find[models.ExchangeRate](ctx, accountID, id)
	if err != nil {
		return err
	}
	return model.Update(ctx, &rate, db.Values{"rate": f.Rate})
}

func DeleteExchangeRate(ctx context.Context, accountID, id int64) error {
	rate, err := Find[models.ExchangeRate](ctx, accountID, id)
	if err != nil {
		return err
	}
	return model.Delete(ctx, &rate)
}
