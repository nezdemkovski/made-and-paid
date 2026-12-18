package actions

import (
	"context"
	"fmt"
	"time"

	"github.com/invopop/gobl/cal"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
	"app/support/tax/regimes"
)

func CompanyOf(ctx context.Context, accountID int64) (models.Company, error) {
	c, err := model.Query[models.Company]().WhereEq("account_id", accountID).First(ctx)
	if err != nil {
		return models.Company{}, fmt.Errorf("company of account %d: %w", accountID, err)
	}
	return c, nil
}

func WithAccountLocation(ctx context.Context, accountID int64) (context.Context, error) {
	company, err := model.Query[models.Company]().WhereEq("account_id", accountID).Select("country", "time_zone").First[models.Company](ctx)
	if err != nil {
		return ctx, fmt.Errorf("region of account %d: %w", accountID, err)
	}
	loc, err := time.LoadLocation(company.TimeZone)
	if err != nil {
		return ctx, fmt.Errorf("time zone of account %d: %w", accountID, err)
	}
	ctx = WithAccountCountry(ctx, company.Country)
	return models.WithAccountLocation(ctx, loc), nil
}

func DocumentSettingsOf(ctx context.Context, accountID int64) (models.DocumentSettings, error) {
	row, err := model.Query[models.DocumentSettings]().WhereEq("account_id", accountID).First(ctx)
	if !db.IsNotFound(err) {
		return row, err
	}
	c, err := CompanyOf(ctx, accountID)
	if err != nil {
		return row, err
	}
	currency := regimes.Currency(c.Country)
	rate := defaultVatRate(ctx, c.Country)
	language := models.Language(defaultsFor(c.Country).DocumentLanguage)
	registry := models.RegistryUpdatesDisabled
	if CapabilitiesFor(c.Country).CompanyRegistry {
		registry = models.RegistryUpdatesOn
	}
	row, _, err = model.FirstOrCreate[models.DocumentSettings](ctx, db.Values{"account_id": accountID}, db.Values{
		"registry_updates": registry,
		"due":              14, "payment_method": models.PaymentMethodBank, "language": language,
		"currency": currency, "default_vat_rate": rate, "vat_price_mode": models.VatPriceWithoutVat,
	})
	return row, err
}

func LocalCurrency(ctx context.Context, accountID int64) (string, error) {
	c, err := CompanyOf(ctx, accountID)
	if err != nil {
		return "", err
	}
	return CountryCurrency(c.Country), nil
}

func CountryCurrency(country string) string {
	return regimes.Currency(country)
}

func VatRates(ctx context.Context, country string) []models.VatRate {
	r, err := regimes.Find(country)
	if err != nil {
		return []models.VatRate{}
	}
	out := []models.VatRate{}
	for _, p := range r.VATRates(calendarDay(ctx)) {
		out = append(out, models.NewVatRate(numeric.MustParse(p.StringWithoutSymbol())))
	}
	return out
}

func defaultVatRate(ctx context.Context, country string) models.VatRate {
	if rates := VatRates(ctx, country); len(rates) > 0 {
		return rates[0]
	}
	return models.NewVatRate(numeric.FromInt(0))
}

func calendarDay(ctx context.Context) cal.Date {
	d := models.Today(ctx)
	t, _ := time.Parse(time.DateOnly, d.String())
	return cal.MakeDate(t.Year(), t.Month(), t.Day())
}
