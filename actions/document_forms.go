package actions

import (
	"context"
	"errors"
	"slices"

	"github.com/invopop/gobl/l10n"
	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"go.laravel.com/pagination"

	"app/models"
	"app/support/apierr"
	"app/support/documents"
	"app/support/money"
	"app/support/numbering"
	"app/support/tax/countries/cz/vat"
	"app/support/tax/country"
	"app/support/tax/decimal"
)

var errRateCurrency = apierr.BadRequest("CURRENCY_INVALID", "Unknown currency").On("rate_currency")

var formContextOf = laravel.OnceFor(documentContextOf)
var formFiscalizationDefault = laravel.OnceFor(invoiceFiscalizationDefault)

type DocumentDefaults struct {
	VATCarPeriod     *vat.CarPeriod `json:"vat_car_period,omitempty"`
	VatPayer         bool           `json:"vat_payer"`
	VatMode          models.VatMode `json:"vat_mode"`
	CanReverseCharge bool           `json:"can_reverse_charge"`
	ChargesVat       bool           `json:"charges_vat"`
	UnitName         string         `json:"unit_name"`
	VatRate          models.VatRate `json:"vat_rate"`
	Fiscalization    bool           `json:"fiscalization"`
}

func DocumentDefaultsOf(ctx context.Context, accountID int64) (DocumentDefaults, error) {
	dc, err := formContextOf(ctx, accountID)
	if err != nil {
		return DocumentDefaults{}, err
	}
	d := documentDefaultsFrom(dc.company, dc.settings)
	if CapabilitiesFor(dc.company.Country).Fiscalization != FiscalizationEET {
		return d, nil
	}
	fiscalization, err := formFiscalizationDefault(ctx, accountID)
	if err != nil {
		return DocumentDefaults{}, err
	}
	d.Fiscalization = fiscalization != nil
	return d, nil
}

func documentDefaultsFrom(company models.Company, settings models.DocumentSettings) DocumentDefaults {
	d := DocumentDefaults{VatPayer: company.VatPayer(), VatMode: company.VatMode, CanReverseCharge: company.CanReverseCharge()}
	if settings.UnitName != nil {
		d.UnitName = *settings.UnitName
	}
	if d.VatPayer {
		d.ChargesVat, d.VatRate = true, settings.DefaultVatRate
	}
	return d
}

func EstimateDefaultsOf(ctx context.Context, accountID int64) (DocumentDefaults, error) {
	d, err := DocumentDefaultsOf(ctx, accountID)
	d.ChargesVat = true
	return d, err
}

func canSelfAssessExpense(company models.Company) bool {
	return company.CanReverseCharge() || company.Country == l10n.DE.String()
}

func ExpenseDefaultsOf(ctx context.Context, accountID int64) (DocumentDefaults, error) {
	dc, err := formContextOf(ctx, accountID)
	if err != nil {
		return DocumentDefaults{}, err
	}
	d := documentDefaultsFrom(dc.company, dc.settings)
	d.CanReverseCharge = canSelfAssessExpense(dc.company)
	d.ChargesVat, d.VatRate, d.UnitName = true, dc.settings.DefaultVatRate, ""
	if dc.company.Country == l10n.CZ.String() {
		period := vat.CarLimitPeriod()
		d.VATCarPeriod = &period
	}
	return d, nil
}

func StoredExpenseDefaultsOf(e models.Expense) func(context.Context, int64) (DocumentDefaults, error) {
	return func(ctx context.Context, accountID int64) (DocumentDefaults, error) {
		d, err := ExpenseDefaultsOf(ctx, accountID)
		if !e.Draft {
			d.VatPayer = e.VatPayer
		}
		return d, err
	}
}

func FormVatRatesOf(ctx context.Context, accountID int64) ([]models.VatRate, error) {
	dc, err := formContextOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	return DocumentVatRates(ctx, dc.company.Country), nil
}

func contactDocumentLanguage(ctx context.Context, accountID, contactID int64, fallback models.Language) (models.Language, error) {
	c, err := Find[models.Contact](ctx, accountID, contactID)
	if errors.Is(err, ErrContactNotFound) {
		return fallback, nil
	}
	return ValueOr(c.Language, fallback), err
}

type ContactOption struct {
	ID         int64                      `json:"id"`
	Name       string                     `json:"name"`
	Type       models.ContactType         `json:"type"`
	Street     *string                    `json:"street"`
	City       *string                    `json:"city"`
	Zip        *string                    `json:"zip"`
	Country    string                     `json:"country"`
	Identities db.JSON[models.Identities] `json:"identities"`
	VatNo      *string                    `json:"vat_no"`
	Due        *int                       `json:"due"`
	Currency   *string                    `json:"currency"`
	Language   *models.Language           `json:"language"`
}

var contactOptionColumns = []string{
	"id", "name", "type", "street", "city", "zip", "country", "identities", "vat_no", "due", "currency", "language",
}

func ContactOptionsOf(ctx context.Context, accountID int64, types ...models.ContactType) ([]ContactOption, error) {
	return contactOptions(accountID, types).Select(contactOptionColumns...).Get[ContactOption](ctx)
}

const ContactMatchesShown = 20

type ContactSearch struct {
	Term     string
	Selected int64
	Types    []models.ContactType
}

func ContactMatchesOf(ctx context.Context, accountID int64, s ContactSearch) ([]ContactOption, bool, error) {
	page, err := contactOptions(accountID, s.Types).Scope(models.ContactsMatching(s.Term)).
		Select(contactOptionColumns...).SimplePaginate[ContactOption](ctx, pagination.Page{Number: 1, Size: ContactMatchesShown})
	if err != nil {
		return nil, false, err
	}
	list := page.Items()
	if s.Selected != 0 && !slices.ContainsFunc(list, func(c ContactOption) bool { return c.ID == s.Selected }) {
		selected, err := model.Query[models.Contact]().WhereEq("account_id", accountID).WhereEq("id", s.Selected).
			Select(contactOptionColumns...).Get[ContactOption](ctx)
		if err != nil {
			return nil, false, err
		}
		list = append(selected, list...)
	}
	return list, page.HasMorePages(), nil
}

func contactOptions(accountID int64, types []models.ContactType) *model.Builder[models.Contact] {
	q := model.Query[models.Contact]().WhereEq("account_id", accountID).WhereEq("archived", false)
	if len(types) > 0 {
		q = q.WhereIn("type", types)
	}
	return q.OrderByRaw("lower(name)").OrderBy("id")
}

type NumberSeriesOption struct {
	models.NumberSeries
	First string  `json:"first"`
	Next  *string `json:"next"`
}

func NumberSeriesOptionsOf(ctx context.Context, accountID int64, types ...models.NumberSeriesType) ([]NumberSeriesOption, error) {
	if err := EnsureDefaultSeries(ctx, accountID); err != nil {
		return nil, err
	}
	list, err := model.Query[models.NumberSeries]().WhereEq("account_id", accountID).WhereIn("type", types).
		OrderBy("type").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	today := models.Today(ctx)
	out := make([]NumberSeriesOption, 0, len(list))
	for _, s := range list {
		o := NumberSeriesOption{NumberSeries: s}
		if examples := numbering.Examples(s.Format, today); len(examples) > 0 {
			o.First = examples[0]
		}
		next, err := NextNumber(ctx, s, today)
		switch {
		case err == nil:
			o.Next = &next.Number
		case !errors.Is(err, errSeriesFull):
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
}

type ExchangeRateLookup struct {
	currencyUnlisted bool
	Currency         string           `json:"currency"`
	Rate             *numeric.Decimal `json:"rate"`
	Fixed            bool             `json:"fixed"`
	PublishedOn      *date.Date       `json:"published_on,omitempty"`
}

var (
	ErrExchangeRateNotFound    = apierr.NotFound("EXCHANGE_RATE_NOT_FOUND", "Exchange rate not found")
	errExchangeRateUnavailable = apierr.BadRequest("EXCHANGE_RATE_UNAVAILABLE", "The exchange rate could not be loaded right now. Try again later or enter the amount in local currency.")
)

func ExchangeRateFor(ctx context.Context, accountID int64, currency string, day *date.Date) (ExchangeRateLookup, error) {
	if !KnownCurrency(currency) {
		return ExchangeRateLookup{}, errRateCurrency
	}
	local, err := LocalCurrency(ctx, accountID)
	if err != nil {
		return ExchangeRateLookup{Currency: currency}, err
	}
	return documentQuote(ctx, accountID, local, currency, day)
}

func documentQuote(ctx context.Context, accountID int64, local, currency string, day *date.Date) (ExchangeRateLookup, error) {
	out, err := exchangeRateIn(ctx, accountID, local, currency, day)
	if err == nil && out.Rate == nil && day != nil {
		out.Rate, err = monthlyDocumentRate(ctx, local, currency, *day)
	}
	return out, err
}

func fixedRateOn(ctx context.Context, accountID int64, currency string, day date.Date) (models.ExchangeRate, error) {
	return model.Query[models.ExchangeRate]().WhereEq("account_id", accountID).WhereEq("currency", currency).
		WhereRaw("valid_from is null or ? between valid_from and valid_until", day).First(ctx)
}

func monthlyDocumentRate(ctx context.Context, local, currency string, day date.Date) (*numeric.Decimal, error) {
	provider, ok := country.Capability[country.MonthlyExchangeRates](documents.Registry(), currentCountry(ctx))
	if !ok || day.IsZero() {
		return nil, nil
	}
	rate, err := provider.MonthlyRate(ctx, day, local, currency)
	if errors.Is(err, country.ErrNoExchangeRate) {
		return nil, nil
	}
	if err != nil {
		return nil, errExchangeRateUnavailable
	}
	value := money.FromAmount(rate)
	return &value, nil
}

func exchangeRateIn(ctx context.Context, accountID int64, local, currency string, day *date.Date) (ExchangeRateLookup, error) {
	if !KnownCurrency(currency) {
		return ExchangeRateLookup{}, errRateCurrency
	}
	out := ExchangeRateLookup{Currency: currency}
	if currency == local {
		one := numeric.FromInt(1)
		out.Rate = &one
		return out, nil
	}
	fixed, err := fixedRateOn(ctx, accountID, currency, ValueOr(day, models.Today(ctx)))
	if db.IsNotFound(err) {
		if day == nil || day.IsZero() || day.After(models.Today(ctx)) || !CurrentCapabilities(ctx).DailyExchangeRates {
			return out, nil
		}
		result, err := documents.Registry().ExchangeRateOn(ctx, currentCountry(ctx), currency, *day)
		switch {
		case errors.Is(err, country.ErrNoExchangeRate):
			return out, nil
		case err != nil:
			return out, errExchangeRateUnavailable
		case result.Rate == nil:
			out.currencyUnlisted = true
			return out, nil
		}
		rate := money.FromAmount(*result.Rate)
		out.Rate, out.PublishedOn = &rate, &result.PublishedOn
		return out, nil
	}
	if err != nil {
		return out, err
	}
	out.Rate, out.Fixed = &fixed.Rate, true
	return out, nil
}

func initialDocumentRate(ctx context.Context, accountID int64, local, currency string) (numeric.Decimal, error) {
	rate, err := exchangeRateIn(ctx, accountID, local, currency, nil)
	if errors.Is(err, errExchangeRateUnavailable) {
		return numeric.FromInt(0), nil
	}
	if err != nil || rate.Rate == nil {
		return numeric.FromInt(0), err
	}
	return *rate.Rate, nil
}

func documentRate(ctx context.Context, accountID int64, currency, local string, entered *numeric.Decimal) (numeric.Decimal, error) {
	return resolveDocumentRate(ctx, accountID, currency, local, entered, models.Today(ctx), false, nil)
}

type storedRate struct {
	currency string
	day      date.Date
	rate     numeric.Decimal
}

func (s *storedRate) isMonthlyQuote(currency string, day date.Date) bool {
	return s != nil && s.rate.Sign() > 0 && money.Trim(s.rate).Scale() > decimal.RateScale &&
		s.currency == currency && s.day.Year == day.Year && s.day.Month == day.Month
}

func documentRateOn(ctx context.Context, accountID int64, currency, local string, entered *numeric.Decimal, day date.Date, stored *storedRate) (numeric.Decimal, error) {
	return resolveDocumentRate(ctx, accountID, currency, local, entered, day, true, stored)
}

func resolveDocumentRate(ctx context.Context, accountID int64, currency, local string, entered *numeric.Decimal, day date.Date, monthly bool, stored *storedRate) (numeric.Decimal, error) {
	if currency == local {
		return numeric.FromInt(1).Round(decimal.RateScale), nil
	}
	if entered != nil && entered.Sign() > 0 {
		if money.Trim(*entered).Scale() <= decimal.RateScale {
			return entered.Round(decimal.RateScale), nil
		}
		if stored.isMonthlyQuote(currency, day) && entered.Equal(stored.rate) {
			return stored.rate, nil
		}
		if monthly {
			quote, err := monthlyDocumentRate(ctx, local, currency, day)
			if err != nil {
				return numeric.Decimal{}, err
			}
			if quote != nil && entered.Equal(*quote) {
				return *quote, nil
			}
		}
		return numeric.Decimal{}, apierr.BadRequest("INVALID_EXCHANGE_RATE", "Use at most six decimal places for the exchange rate").On("exchange_rate")
	}
	if entered == nil {
		fixed, err := fixedRateOn(ctx, accountID, currency, day)
		if !db.IsNotFound(err) {
			return fixed.Rate, err
		}
		if stored.isMonthlyQuote(currency, day) {
			return stored.rate, nil
		}
		if monthly {
			quote, err := monthlyDocumentRate(ctx, local, currency, day)
			if err != nil {
				return numeric.Decimal{}, err
			}
			if quote != nil {
				return *quote, nil
			}
		}
	}
	return numeric.Decimal{}, apierr.BadRequest("DOCUMENT_EXCHANGE_RATE_REQUIRED", "Enter an exchange rate for this currency.").On("exchange_rate")
}

type DiscountQuery struct {
	Percent  numeric.Decimal       `json:"discount_percent"`
	Lines    []models.DocumentLine `json:"lines"`
	Currency string                `json:"currency,omitempty" transform:"uppercase"`
	Language models.Language       `json:"language,omitempty"`
}

func DiscountLinesOf(ctx context.Context, accountID int64, q DiscountQuery, chargesVat bool) ([]models.DocumentLine, error) {
	dc, err := formContextOf(ctx, accountID)
	if err != nil {
		return nil, err
	}
	currency, language := q.Currency, q.Language
	if currency == "" {
		currency = dc.settings.Currency
	}
	if language == "" {
		language = dc.settings.Language
	}
	return documents.DiscountLines(ctx, documents.Discount{
		Regime: dc.company.Country, IssuedOn: models.Today(ctx), Currency: currency, Language: language,
		Lines: q.Lines, ChargeVat: chargesVat, Percent: q.Percent,
	})
}

type ExpenseHints struct {
	PreviousNumber     *string `json:"previous_number"`
	SameOriginalNumber *string `json:"same_original_number"`
}

func ExpenseHintsOf(ctx context.Context, accountID int64, originalNumber string, exceptID int64) (ExpenseHints, error) {
	issued := model.Query[models.Expense]().WhereEq("account_id", accountID).WhereEq("draft", false).WhereNe("id", exceptID).Limit(1)
	var hints ExpenseHints
	previous, err := issued.Latest().OrderByDesc("id").Pluck[*string](ctx, "number")
	if err != nil {
		return hints, err
	}
	if len(previous) > 0 {
		hints.PreviousNumber = previous[0]
	}
	if originalNumber != "" {
		same, err := issued.WhereNull("deleted_at").WhereEq("original_number", originalNumber).OrderByDesc("id").Pluck[*string](ctx, "number")
		if err != nil {
			return hints, err
		}
		if len(same) > 0 {
			hints.SameOriginalNumber = same[0]
		}
	}
	return hints, nil
}
